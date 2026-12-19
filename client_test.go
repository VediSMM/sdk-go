package vedismm

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return fn(request)
}

func httpResponse(status int, headers http.Header, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     headers,
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestClientBuildsEncodedAuthenticatedRequestAndMetadata(t *testing.T) {
	var captured *http.Request
	client, err := NewClient(
		WithAccessToken("pat_secret"),
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
			captured = request.Clone(request.Context())
			return httpResponse(200, http.Header{"Request-Id": {"req_123"}, "Etag": {`"v2"`}}, `{"data":{"ok":true}}`), nil
		})}),
	)
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.Call(context.Background(), "getWebhookDelivery", CallOptions{
		Path:    map[string]string{"webhook_id": "hook / 1", "delivery_id": "delivery?2"},
		Query:   url.Values{"include": {"attempts", "response"}, "active": {"true"}},
		Headers: http.Header{"X-Correlation-Id": {"corr_1"}},
		IfMatch: `"v1"`,
	})
	if err != nil {
		t.Fatal(err)
	}
	if captured.URL.String() != "https://vedismm.ru/api/v1/webhooks/hook%20%2F%201/deliveries/delivery%3F2?active=true&include=attempts&include=response" {
		t.Fatalf("URL = %s", captured.URL)
	}
	if got := captured.Header.Get("Authorization"); got != "Bearer pat_secret" {
		t.Fatalf("Authorization = %q", got)
	}
	if got := captured.Header.Get("X-VediSMM-Client"); got != "sdk-go" {
		t.Fatalf("X-VediSMM-Client = %q", got)
	}
	if got := captured.Header.Get("X-API-Token"); got != "pat_secret" {
		t.Fatalf("X-API-Token = %q", got)
	}
	if got := captured.Header.Get("If-Match"); got != `"v1"` {
		t.Fatalf("If-Match = %q", got)
	}
	if response.RequestID != "req_123" || response.ETag != `"v2"` {
		t.Fatalf("metadata = %#v", response)
	}
	if strings.Contains(client.String(), "pat_secret") {
		t.Fatal("client string leaks token")
	}
}

func TestClientRetriesRateLimitWithStableIdempotencyKey(t *testing.T) {
	var mu sync.Mutex
	var requests []*http.Request
	var delays []time.Duration
	client, err := NewClient(
		WithAccessToken("pat_secret"),
		WithMaxRetries(2),
		WithSleeper(func(_ context.Context, delay time.Duration) error {
			delays = append(delays, delay)
			return nil
		}),
		WithRandom(func() float64 { return 0.5 }),
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
			mu.Lock()
			defer mu.Unlock()
			requests = append(requests, request.Clone(request.Context()))
			if len(requests) == 1 {
				return httpResponse(429, http.Header{"Retry-After": {"1"}}, `{"code":"rate_limited","detail":"wait"}`), nil
			}
			return httpResponse(201, nil, `{"data":{"id":7}}`), nil
		})}),
	)
	if err != nil {
		t.Fatal(err)
	}
	key := "123e4567-e89b-42d3-a456-426614174000"
	response, err := client.Call(context.Background(), "createPostDraft", CallOptions{
		Body:           map[string]any{"title": "Example"},
		IdempotencyKey: key,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(requests) != 2 || requests[0].Header.Get("Idempotency-Key") != key || requests[1].Header.Get("Idempotency-Key") != key {
		t.Fatalf("idempotency header was not stable")
	}
	if len(delays) != 1 || delays[0] != time.Second {
		t.Fatalf("delays = %v", delays)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestClientDoesNotRetryUnsafeMutationWithoutIdempotencyKey(t *testing.T) {
	count := 0
	client, err := NewClient(
		WithMaxRetries(2),
		WithSleeper(func(context.Context, time.Duration) error { return nil }),
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
			count++
			return httpResponse(503, nil, `{"code":"unavailable","detail":"later"}`), nil
		})}),
	)
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Call(context.Background(), "createGroup", CallOptions{Body: map[string]any{"name": "Editors"}})
	var apiError *APIError
	if !errors.As(err, &apiError) || apiError.Status != 503 {
		t.Fatalf("error = %#v", err)
	}
	if count != 1 {
		t.Fatalf("unsafe mutation attempted %d times", count)
	}
}

func TestClientMapsProblemsRedactsSecretsAndRejectsRedirects(t *testing.T) {
	secret := "pat_do_not_leak"
	responses := []*http.Response{
		httpResponse(412, http.Header{"Request-Id": {"req_problem"}}, `{"code":"precondition_failed","detail":"token=pat_do_not_leak","errors":{"authorization":"Bearer pat_do_not_leak"}}`),
		httpResponse(307, http.Header{"Location": {"https://evil.example/steal"}}, ""),
	}
	client, err := NewClient(
		WithAccessToken(secret),
		WithMaxRetries(0),
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
			response := responses[0]
			responses = responses[1:]
			return response, nil
		})}),
	)
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Call(context.Background(), "updateMe", CallOptions{Body: map[string]any{}})
	var precondition *PreconditionFailedError
	if !errors.As(err, &precondition) {
		t.Fatalf("error = %#v", err)
	}
	if precondition.RequestID != "req_problem" || strings.Contains(fmt.Sprintf("%v %#v", err, precondition.ValidationErrors), secret) {
		t.Fatalf("problem leaked secret or lost request ID: %v", err)
	}
	_, err = client.Call(context.Background(), "getMe", CallOptions{})
	var redirect *RedirectError
	if !errors.As(err, &redirect) || redirect.Status != 307 {
		t.Fatalf("redirect error = %#v", err)
	}
}

func TestClientDistinguishesDecodeTimeoutCancellationAndTransportErrors(t *testing.T) {
	invalid, _ := NewClient(WithHTTPClient(&http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		return httpResponse(200, nil, "{broken"), nil
	})}))
	_, err := invalid.Call(context.Background(), "ping", CallOptions{})
	var decode *DecodeError
	if !errors.As(err, &decode) {
		t.Fatalf("decode error = %#v", err)
	}

	timed, _ := NewClient(
		WithMaxRetries(0),
		WithTimeout(5*time.Millisecond),
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
			<-request.Context().Done()
			return nil, request.Context().Err()
		})}),
	)
	_, err = timed.Call(context.Background(), "ping", CallOptions{})
	var timeout *TimeoutError
	if !errors.As(err, &timeout) {
		t.Fatalf("timeout error = %#v", err)
	}

	cancelledContext, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = timed.Call(cancelledContext, "ping", CallOptions{})
	var cancelled *CancelledError
	if !errors.As(err, &cancelled) {
		t.Fatalf("cancelled error = %#v", err)
	}

	leaky, _ := NewClient(
		WithAccessToken("pat_hidden"),
		WithMaxRetries(0),
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
			return nil, fmt.Errorf("failed %s", request.Header.Get("Authorization"))
		})}),
	)
	_, err = leaky.Call(context.Background(), "getMe", CallOptions{})
	var transport *TransportError
	if !errors.As(err, &transport) || strings.Contains(err.Error(), "pat_hidden") {
		t.Fatalf("transport error = %#v", err)
	}
}

func TestClientSupportsBinaryResponseAndValidatesPath(t *testing.T) {
	client, _ := NewClient(WithHTTPClient(&http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		return httpResponse(200, http.Header{"Content-Type": {"application/octet-stream"}}, "\x00\x01payload"), nil
	})}))
	response, err := client.Call(context.Background(), "getSignedMediaContent", CallOptions{Query: url.Values{"token": {"signed"}}})
	if err != nil {
		t.Fatal(err)
	}
	data, ok := response.Data.([]byte)
	if !ok || string(data) != "\x00\x01payload" {
		t.Fatalf("binary data = %#v", response.Data)
	}
	_, err = client.Call(context.Background(), "getPost", CallOptions{})
	var configuration *ConfigurationError
	if !errors.As(err, &configuration) {
		t.Fatalf("path validation error = %#v", err)
	}
}
