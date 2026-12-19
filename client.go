package vedismm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const defaultBaseURL = "https://vedismm.ru/api/v1"

var (
	pathParameterPattern = regexp.MustCompile(`\{([^}]+)\}`)
	retryStatuses        = map[int]bool{429: true, 502: true, 503: true, 504: true}
)

type clientConfig struct {
	baseURL          string
	tokenProvider    TokenProvider
	httpClient       *http.Client
	timeout          time.Duration
	maxRetries       int
	retryBaseDelay   time.Duration
	maxResponseBytes int64
	maxErrorBytes    int64
	sleeper          func(context.Context, time.Duration) error
	random           func() float64
}

// ClientOption validates and changes one client setting.
type ClientOption func(*clientConfig) error

// Client is safe for concurrent use when its injected HTTP client and token provider are safe.
type Client struct {
	baseURL          *url.URL
	tokenProvider    TokenProvider
	httpClient       *http.Client
	timeout          time.Duration
	maxRetries       int
	retryBaseDelay   time.Duration
	maxResponseBytes int64
	maxErrorBytes    int64
	sleeper          func(context.Context, time.Duration) error
	random           func() float64
}

// NewClient creates a secure VediSMM user API client.
func NewClient(options ...ClientOption) (*Client, error) {
	configuration := clientConfig{
		baseURL:          defaultBaseURL,
		httpClient:       &http.Client{},
		timeout:          30 * time.Second,
		maxRetries:       2,
		retryBaseDelay:   200 * time.Millisecond,
		maxResponseBytes: 16 * 1024 * 1024,
		maxErrorBytes:    64 * 1024,
		sleeper: func(ctx context.Context, delay time.Duration) error {
			timer := time.NewTimer(delay)
			defer timer.Stop()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-timer.C:
				return nil
			}
		},
		random: rand.Float64,
	}
	for _, option := range options {
		if option == nil {
			return nil, &ConfigurationError{Message: "client option must not be nil"}
		}
		if err := option(&configuration); err != nil {
			return nil, err
		}
	}
	parsed, err := validateBaseURL(configuration.baseURL)
	if err != nil {
		return nil, err
	}
	if configuration.httpClient == nil {
		return nil, &ConfigurationError{Message: "HTTP client must not be nil"}
	}
	if configuration.timeout <= 0 || configuration.retryBaseDelay <= 0 || configuration.maxRetries < 0 || configuration.maxResponseBytes <= 0 || configuration.maxErrorBytes <= 0 {
		return nil, &ConfigurationError{Message: "timeouts, delays, and body limits must be positive; max retries must be non-negative"}
	}

	httpClient := *configuration.httpClient
	httpClient.CheckRedirect = func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }
	return &Client{
		baseURL:          parsed,
		tokenProvider:    configuration.tokenProvider,
		httpClient:       &httpClient,
		timeout:          configuration.timeout,
		maxRetries:       configuration.maxRetries,
		retryBaseDelay:   configuration.retryBaseDelay,
		maxResponseBytes: configuration.maxResponseBytes,
		maxErrorBytes:    configuration.maxErrorBytes,
		sleeper:          configuration.sleeper,
		random:           configuration.random,
	}, nil
}

// WithAccessToken uses a fixed in-memory Bearer token.
func WithAccessToken(token string) ClientOption {
	return func(configuration *clientConfig) error {
		if err := validateToken(token); err != nil {
			return err
		}
		configuration.tokenProvider = func(context.Context) (string, error) { return token, nil }
		return nil
	}
}

// WithTokenProvider resolves a token immediately before each authenticated request.
func WithTokenProvider(provider TokenProvider) ClientOption {
	return func(configuration *clientConfig) error {
		if provider == nil {
			return &ConfigurationError{Message: "token provider must not be nil"}
		}
		configuration.tokenProvider = provider
		return nil
	}
}

func WithBaseURL(value string) ClientOption {
	return func(configuration *clientConfig) error { configuration.baseURL = value; return nil }
}

func WithHTTPClient(value *http.Client) ClientOption {
	return func(configuration *clientConfig) error {
		if value == nil {
			return &ConfigurationError{Message: "HTTP client must not be nil"}
		}
		configuration.httpClient = value
		return nil
	}
}

func WithTimeout(value time.Duration) ClientOption {
	return func(configuration *clientConfig) error { configuration.timeout = value; return nil }
}

func WithMaxRetries(value int) ClientOption {
	return func(configuration *clientConfig) error { configuration.maxRetries = value; return nil }
}

func WithRetryBaseDelay(value time.Duration) ClientOption {
	return func(configuration *clientConfig) error { configuration.retryBaseDelay = value; return nil }
}

func WithResponseLimits(successBytes, errorBytes int64) ClientOption {
	return func(configuration *clientConfig) error {
		configuration.maxResponseBytes = successBytes
		configuration.maxErrorBytes = errorBytes
		return nil
	}
}

func WithSleeper(value func(context.Context, time.Duration) error) ClientOption {
	return func(configuration *clientConfig) error {
		if value == nil {
			return &ConfigurationError{Message: "sleeper must not be nil"}
		}
		configuration.sleeper = value
		return nil
	}
}

func WithRandom(value func() float64) ClientOption {
	return func(configuration *clientConfig) error {
		if value == nil {
			return &ConfigurationError{Message: "random callback must not be nil"}
		}
		configuration.random = value
		return nil
	}
}

// Call executes one canonical operation.
func (client *Client) Call(parent context.Context, operationID string, options CallOptions) (*Response, error) {
	return client.call(parent, operationID, options, nil)
}

func (client *Client) call(parent context.Context, operationID string, options CallOptions, responseTarget any) (*Response, error) {
	operation, ok := operationCatalog[operationID]
	if !ok {
		return nil, &ConfigurationError{Message: "unknown VediSMM operation: " + operationID}
	}
	if parent == nil {
		return nil, &ConfigurationError{Message: "context must not be nil"}
	}
	if err := parent.Err(); err != nil {
		return nil, contextError(err)
	}
	timeout := options.Timeout
	if timeout == 0 {
		timeout = client.timeout
	}
	if timeout <= 0 {
		return nil, &ConfigurationError{Message: "call timeout must be positive"}
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()

	token := ""
	if operation.Authenticated && client.tokenProvider != nil {
		resolved, err := client.tokenProvider(ctx)
		if err != nil {
			return nil, &TransportError{Message: "VediSMM token provider failed: " + redactText(err.Error(), nil), Cause: err}
		}
		if err := validateToken(resolved); err != nil {
			return nil, err
		}
		token = resolved
	}
	secrets := []string{}
	if token != "" {
		secrets = append(secrets, token)
	}

	requestURL, err := client.buildURL(operation, options)
	if err != nil {
		return nil, err
	}
	headers, err := prepareHeaders(options, token)
	if err != nil {
		return nil, err
	}
	body, replayable, err := prepareBody(options)
	if err != nil {
		return nil, err
	}
	canRetry := operation.Method == "get" || operation.Method == "put" || operation.Method == "delete" || options.IdempotencyKey != ""

	for attempt := 0; ; attempt++ {
		reader, err := body.reader(attempt)
		if err != nil {
			return nil, &TransportError{Message: "VediSMM request body failed: " + redactText(err.Error(), secrets), Cause: err}
		}
		request, err := http.NewRequestWithContext(ctx, strings.ToUpper(operation.Method), requestURL, reader)
		if err != nil {
			if reader != nil {
				_ = reader.Close()
			}
			return nil, &ConfigurationError{Message: "unable to create HTTP request"}
		}
		request.Header = headers.Clone()

		httpResponse, err := client.httpClient.Do(request)
		if err != nil {
			classified := classifyTransportError(ctx, err, secrets)
			if canRetry && replayable && attempt < client.maxRetries && ctx.Err() == nil {
				if sleepErr := client.sleep(ctx, attempt, 0); sleepErr != nil {
					return nil, contextError(sleepErr)
				}
				continue
			}
			return nil, classified
		}

		if httpResponse.StatusCode >= 300 && httpResponse.StatusCode < 400 {
			_ = httpResponse.Body.Close()
			return nil, &RedirectError{Status: httpResponse.StatusCode, RequestID: httpResponse.Header.Get("Request-Id")}
		}
		if retryStatuses[httpResponse.StatusCode] && canRetry && replayable && attempt < client.maxRetries {
			delay := parseRetryAfter(httpResponse.Header.Get("Retry-After"), time.Now())
			_, _ = io.Copy(io.Discard, io.LimitReader(httpResponse.Body, client.maxErrorBytes))
			_ = httpResponse.Body.Close()
			if sleepErr := client.sleep(ctx, attempt, delay); sleepErr != nil {
				return nil, contextError(sleepErr)
			}
			continue
		}

		return client.decodeResponse(httpResponse, options, secrets, responseTarget)
	}
}

func (client *Client) String() string { return "VediSMM Client(" + client.baseURL.String() + ")" }

type preparedBody struct {
	jsonBytes []byte
	raw       io.Reader
	factory   func() (io.ReadCloser, error)
}

func (body preparedBody) reader(attempt int) (io.ReadCloser, error) {
	if body.jsonBytes != nil {
		return io.NopCloser(bytes.NewReader(body.jsonBytes)), nil
	}
	if body.factory != nil {
		return body.factory()
	}
	if body.raw != nil && attempt == 0 {
		return io.NopCloser(body.raw), nil
	}
	return nil, nil
}

func prepareBody(options CallOptions) (preparedBody, bool, error) {
	set := 0
	if options.Body != nil {
		set++
	}
	if options.RawBody != nil {
		set++
	}
	if options.BodyFactory != nil {
		set++
	}
	if set > 1 {
		return preparedBody{}, false, &ConfigurationError{Message: "Body, RawBody, and BodyFactory are mutually exclusive"}
	}
	if options.Body != nil {
		encoded, err := json.Marshal(options.Body)
		if err != nil {
			return preparedBody{}, false, &ConfigurationError{Message: "request body is not valid JSON data"}
		}
		return preparedBody{jsonBytes: encoded}, true, nil
	}
	if options.BodyFactory != nil {
		return preparedBody{factory: options.BodyFactory}, true, nil
	}
	if options.RawBody != nil {
		return preparedBody{raw: options.RawBody}, false, nil
	}
	return preparedBody{}, true, nil
}

func prepareHeaders(options CallOptions, token string) (http.Header, error) {
	headers := make(http.Header)
	headers.Set("Accept", "application/json, application/problem+json")
	for name, values := range options.Headers {
		if !validHeaderName(name) || strings.EqualFold(name, "Authorization") || strings.EqualFold(name, "X-API-Token") || strings.EqualFold(name, "Host") || strings.EqualFold(name, "Content-Length") {
			return nil, &ConfigurationError{Message: "invalid or reserved request header: " + name}
		}
		for _, value := range values {
			if strings.ContainsAny(value, "\r\n\x00") {
				return nil, &ConfigurationError{Message: "invalid request header value"}
			}
			headers.Add(name, value)
		}
	}
	if token != "" {
		headers.Set("Authorization", "Bearer "+token)
		headers.Set("X-API-Token", token)
		if headers.Get("X-VediSMM-Client") == "" {
			headers.Set("X-VediSMM-Client", "sdk-go")
		}
	}
	if options.IdempotencyKey != "" {
		if err := validateHeaderValue("idempotency key", options.IdempotencyKey); err != nil {
			return nil, err
		}
		headers.Set("Idempotency-Key", options.IdempotencyKey)
	}
	if options.IfMatch != "" {
		if err := validateHeaderValue("If-Match", options.IfMatch); err != nil {
			return nil, err
		}
		headers.Set("If-Match", options.IfMatch)
	}
	if options.Body != nil {
		headers.Set("Content-Type", "application/json")
	} else if options.ContentType != "" {
		if strings.ContainsAny(options.ContentType, "\r\n\x00") {
			return nil, &ConfigurationError{Message: "invalid content type"}
		}
		headers.Set("Content-Type", options.ContentType)
	}
	return headers, nil
}

func (client *Client) buildURL(operation Operation, options CallOptions) (string, error) {
	used := make(map[string]bool)
	var pathError error
	path := pathParameterPattern.ReplaceAllStringFunc(operation.Path, func(match string) string {
		name := match[1 : len(match)-1]
		value, ok := options.Path[name]
		if !ok || value == "" {
			pathError = &ConfigurationError{Message: "missing path parameter: " + name}
			return match
		}
		used[name] = true
		return url.PathEscape(value)
	})
	if pathError != nil {
		return "", pathError
	}
	for name := range options.Path {
		if !used[name] {
			return "", &ConfigurationError{Message: "unused path parameter: " + name}
		}
	}
	result := client.baseURL.String() + path
	if len(options.Query) > 0 {
		result += "?" + options.Query.Encode()
	}
	return result, nil
}

func (client *Client) decodeResponse(response *http.Response, options CallOptions, secrets []string, responseTarget any) (*Response, error) {
	defer response.Body.Close()
	requestID := response.Header.Get("Request-Id")
	metadata := &Response{StatusCode: response.StatusCode, Headers: response.Header.Clone(), RequestID: requestID, ETag: response.Header.Get("Etag")}

	limit := client.maxResponseBytes
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		limit = client.maxErrorBytes
	}
	if options.Sink != nil && response.StatusCode >= 200 && response.StatusCode < 300 {
		written, err := io.Copy(options.Sink, io.LimitReader(response.Body, limit+1))
		if err != nil {
			return nil, &TransportError{Message: "VediSMM response stream failed: " + redactText(err.Error(), secrets), Cause: err}
		}
		if written > limit {
			return nil, &DecodeError{Message: fmt.Sprintf("response exceeds configured limit of %d bytes", limit), RequestID: requestID}
		}
		return metadata, nil
	}

	contents, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return nil, &TransportError{Message: "VediSMM response read failed: " + redactText(err.Error(), secrets), Cause: err}
	}
	if int64(len(contents)) > limit {
		if response.StatusCode >= 200 && response.StatusCode < 300 {
			return nil, &DecodeError{Message: fmt.Sprintf("response exceeds configured limit of %d bytes", limit), RequestID: requestID}
		}
		contents = contents[:limit]
	}
	if response.StatusCode >= 200 && response.StatusCode < 300 {
		if len(contents) == 0 {
			return metadata, nil
		}
		if strings.Contains(strings.ToLower(response.Header.Get("Content-Type")), "json") || contents[0] == '{' || contents[0] == '[' {
			decoder := json.NewDecoder(bytes.NewReader(contents))
			target := any(&metadata.Data)
			if responseTarget != nil {
				target = responseTarget
			} else {
				decoder.UseNumber()
			}
			if err := decoder.Decode(target); err != nil {
				return nil, &DecodeError{Message: "VediSMM API returned invalid JSON", RequestID: requestID, Cause: err}
			}
			return metadata, nil
		}
		metadata.Data = contents
		return metadata, nil
	}

	var problem map[string]any
	_ = json.Unmarshal(contents, &problem)
	code, _ := problem["code"].(string)
	if code == "" {
		code = fmt.Sprintf("http_%d", response.StatusCode)
	}
	detail, _ := problem["detail"].(string)
	if detail == "" {
		detail = string(contents)
	}
	if detail == "" {
		detail = fmt.Sprintf("HTTP %d", response.StatusCode)
	}
	if value, ok := problem["request_id"].(string); ok && value != "" {
		requestID = value
	}
	apiError := &APIError{
		Status:           response.StatusCode,
		Code:             redactText(code, secrets),
		Detail:           redactText(detail, secrets),
		ValidationErrors: redactValue(problem["errors"], secrets, 0),
		RequestID:        requestID,
		RetryAfter:       parseRetryAfter(response.Header.Get("Retry-After"), time.Now()),
	}
	if response.StatusCode == 429 {
		return nil, &RateLimitError{APIError: apiError}
	}
	if response.StatusCode == 412 {
		return nil, &PreconditionFailedError{APIError: apiError}
	}
	return nil, apiError
}

func cloneCallOptions(value CallOptions) CallOptions {
	result := value
	if value.Path != nil {
		result.Path = make(map[string]string, len(value.Path))
		for name, item := range value.Path {
			result.Path[name] = item
		}
	}
	if value.Query != nil {
		result.Query = cloneURLValues(value.Query)
	}
	if value.Headers != nil {
		result.Headers = value.Headers.Clone()
	}
	return result
}

func cloneURLValues(value url.Values) url.Values {
	result := make(url.Values, len(value))
	for name, items := range value {
		result[name] = append([]string(nil), items...)
	}
	return result
}

func applyCallOptions(options []CallOption) (CallOptions, error) {
	result := CallOptions{}
	for _, option := range options {
		if option == nil {
			return CallOptions{}, &ConfigurationError{Message: "call option must not be nil"}
		}
		if err := option(&result); err != nil {
			return CallOptions{}, err
		}
	}
	return result, nil
}

func callTyped[T any](client *Client, ctx context.Context, operationID string, options CallOptions) (*Result[T], error) {
	var data T
	response, err := client.call(ctx, operationID, options, &data)
	if err != nil {
		return nil, err
	}
	return &Result[T]{
		Data:       data,
		StatusCode: response.StatusCode,
		Headers:    response.Headers,
		RequestID:  response.RequestID,
		ETag:       response.ETag,
	}, nil
}

func (client *Client) sleep(ctx context.Context, attempt int, retryAfter time.Duration) error {
	delay := retryAfter
	if delay == 0 {
		random := client.random()
		if math.IsNaN(random) || math.IsInf(random, 0) || random < 0 || random > 1 {
			return &ConfigurationError{Message: "random callback must return a number from 0 through 1"}
		}
		base := client.retryBaseDelay * time.Duration(1<<min(attempt, 20))
		if base > 30*time.Second {
			base = 30 * time.Second
		}
		delay = time.Duration(float64(base) * (0.5 + 0.5*random))
	}
	return client.sleeper(ctx, delay)
}

func validateBaseURL(raw string) (*url.URL, error) {
	parsed, err := url.Parse(raw)
	if err != nil || !parsed.IsAbs() || parsed.Hostname() == "" {
		return nil, &ConfigurationError{Message: "base URL must be an absolute HTTP(S) URL"}
	}
	host := strings.ToLower(parsed.Hostname())
	local := host == "localhost" || host == "127.0.0.1" || host == "::1"
	if parsed.Scheme != "https" && !(parsed.Scheme == "http" && local) {
		return nil, &ConfigurationError{Message: "base URL must use HTTPS (HTTP is allowed only for localhost)"}
	}
	if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, &ConfigurationError{Message: "base URL must not contain credentials, query, or fragment"}
	}
	parsed.Path = strings.TrimRight(parsed.Path, "/")
	return parsed, nil
}

func validateToken(token string) error {
	if token == "" {
		return &ConfigurationError{Message: "access token must not be empty"}
	}
	for _, character := range token {
		if character <= 0x20 || character >= 0x7f {
			return &ConfigurationError{Message: "access token contains whitespace, control, or non-ASCII characters"}
		}
	}
	return nil
}

func validateHeaderValue(name, value string) error {
	if value == "" || strings.ContainsAny(value, "\r\n\x00\t ") {
		return &ConfigurationError{Message: name + " must be non-empty and contain no whitespace or control characters"}
	}
	return nil
}

func validateIdempotencyKey(value string) error {
	if len(value) < 8 || len(value) > 200 {
		return &ConfigurationError{Message: "idempotency key must contain 8 through 200 printable ASCII characters without spaces"}
	}
	for index := 0; index < len(value); index++ {
		if value[index] < '!' || value[index] > '~' {
			return &ConfigurationError{Message: "idempotency key must contain 8 through 200 printable ASCII characters without spaces"}
		}
	}
	return nil
}

func validHeaderName(name string) bool {
	if name == "" {
		return false
	}
	for _, character := range name {
		if !(character >= 'a' && character <= 'z') && !(character >= 'A' && character <= 'Z') && !(character >= '0' && character <= '9') && !strings.ContainsRune("!#$%&'*+-.^_`|~", character) {
			return false
		}
	}
	return true
}

func classifyTransportError(ctx context.Context, err error, secrets []string) error {
	if ctx.Err() != nil {
		return contextError(ctx.Err())
	}
	var networkError net.Error
	if errors.As(err, &networkError) && networkError.Timeout() {
		return &TimeoutError{Message: "VediSMM API request timed out", Cause: err}
	}
	return &TransportError{Message: "VediSMM API transport failed: " + redactText(err.Error(), secrets), Cause: err}
}

func contextError(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return &TimeoutError{Message: "VediSMM API request timed out", Cause: err}
	}
	return &CancelledError{Message: "VediSMM API request was cancelled", Cause: err}
}

func parseRetryAfter(value string, now time.Time) time.Duration {
	if seconds, err := strconv.Atoi(value); err == nil && seconds >= 0 {
		return min(time.Duration(seconds)*time.Second, 30*time.Second)
	}
	if date, err := http.ParseTime(value); err == nil {
		return min(max(date.Sub(now), 0), 30*time.Second)
	}
	return 0
}

func redactText(value string, secrets []string) string {
	for _, secret := range secrets {
		if secret != "" {
			value = strings.ReplaceAll(value, secret, "[REDACTED]")
		}
	}
	bearer := regexp.MustCompile(`(?i)Bearer\s+[A-Za-z0-9._~+/=-]+`)
	value = bearer.ReplaceAllString(value, "Bearer [REDACTED]")
	if len(value) > 4096 {
		value = value[:4096]
	}
	return value
}

func redactValue(value any, secrets []string, depth int) any {
	if depth > 8 {
		return "[TRUNCATED]"
	}
	switch typed := value.(type) {
	case string:
		return redactText(typed, secrets)
	case []any:
		limit := min(len(typed), 100)
		result := make([]any, limit)
		for index := 0; index < limit; index++ {
			result[index] = redactValue(typed[index], secrets, depth+1)
		}
		return result
	case map[string]any:
		result := make(map[string]any)
		count := 0
		for key, item := range typed {
			if count >= 100 {
				break
			}
			if strings.Contains(strings.ToLower(key), "token") || strings.Contains(strings.ToLower(key), "secret") || strings.Contains(strings.ToLower(key), "password") || strings.Contains(strings.ToLower(key), "authorization") {
				result[key] = "[REDACTED]"
			} else {
				result[key] = redactValue(item, secrets, depth+1)
			}
			count++
		}
		return result
	default:
		return value
	}
}
