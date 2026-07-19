package vedismm

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"time"
)

// CallOptions customizes one API call. Path and query values are encoded by the SDK.
type CallOptions struct {
	Path           map[string]string
	Query          url.Values
	Body           any
	RawBody        io.Reader
	BodyFactory    func() (io.ReadCloser, error)
	ContentType    string
	Headers        http.Header
	IdempotencyKey string
	IfMatch        string
	Timeout        time.Duration
	Sink           io.Writer
}

// Response contains transport metadata and decoded JSON, []byte, or nil data.
type Response struct {
	StatusCode int
	Headers    http.Header
	Data       any
	RequestID  string
	ETag       string
}

// TokenProvider returns the credential for the current request.
type TokenProvider func(context.Context) (string, error)
