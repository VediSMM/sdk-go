package vedismm

import (
	"fmt"
	"time"
)

// ConfigurationError reports invalid client or call configuration before I/O.
type ConfigurationError struct{ Message string }

func (e *ConfigurationError) Error() string { return e.Message }

// TransportError reports a network or HTTP transport failure.
type TransportError struct {
	Message string
	Cause   error
}

func (e *TransportError) Error() string { return e.Message }
func (e *TransportError) Unwrap() error { return e.Cause }

// TimeoutError is distinct from cancellation and other transport failures.
type TimeoutError struct {
	Message string
	Cause   error
}

func (e *TimeoutError) Error() string { return e.Message }
func (e *TimeoutError) Unwrap() error { return e.Cause }

// CancelledError reports caller-initiated context cancellation.
type CancelledError struct {
	Message string
	Cause   error
}

func (e *CancelledError) Error() string { return e.Message }
func (e *CancelledError) Unwrap() error { return e.Cause }

// DecodeError reports an invalid or over-limit successful response.
type DecodeError struct {
	Message   string
	RequestID string
	Cause     error
}

func (e *DecodeError) Error() string { return e.Message }
func (e *DecodeError) Unwrap() error { return e.Cause }

// RedirectError reports a rejected redirect. Authenticated redirects are never followed.
type RedirectError struct {
	Status    int
	RequestID string
}

func (e *RedirectError) Error() string {
	return fmt.Sprintf("VediSMM API redirect rejected (%d)", e.Status)
}

// APIError represents application/problem+json and other unsuccessful statuses.
type APIError struct {
	Status           int
	Code             string
	Detail           string
	ValidationErrors any
	RequestID        string
	RetryAfter       time.Duration
}

func (e *APIError) Error() string {
	return fmt.Sprintf("VediSMM API error %d (%s): %s", e.Status, e.Code, e.Detail)
}

// RateLimitError identifies HTTP 429.
type RateLimitError struct{ *APIError }

// PreconditionFailedError identifies HTTP 412 optimistic-concurrency failures.
type PreconditionFailedError struct{ *APIError }

// JobFailedError reports a terminal failed or cancelled publication job.
type JobFailedError struct{ Job map[string]any }

func (e *JobFailedError) Error() string {
	return fmt.Sprintf("VediSMM publication job %v ended with status %v", e.Job["id"], e.Job["status"])
}
