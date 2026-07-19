package vedismm

import (
	"context"
	"fmt"
	"time"
)

// WaitOptions controls finite publication-job polling.
type WaitOptions struct {
	Timeout      time.Duration
	PollInterval time.Duration
	Sleeper      func(context.Context, time.Duration) error
	Now          func() time.Time
}

// JobFetcher reads the current public job representation.
type JobFetcher func(context.Context) (map[string]any, error)

// WaitForJob polls without background goroutines until success, terminal failure, cancellation, or timeout.
func WaitForJob(parent context.Context, fetch JobFetcher, options WaitOptions) (map[string]any, error) {
	if parent == nil {
		return nil, &ConfigurationError{Message: "context must not be nil"}
	}
	if fetch == nil {
		return nil, &ConfigurationError{Message: "job fetcher must not be nil"}
	}
	if err := parent.Err(); err != nil {
		return nil, contextError(err)
	}
	timeout := options.Timeout
	if timeout == 0 {
		timeout = 2 * time.Minute
	}
	interval := options.PollInterval
	if interval == 0 {
		interval = time.Second
	}
	if timeout <= 0 || interval <= 0 {
		return nil, &ConfigurationError{Message: "job timeout and poll interval must be positive"}
	}
	now := options.Now
	if now == nil {
		now = time.Now
	}
	sleeper := options.Sleeper
	if sleeper == nil {
		sleeper = func(ctx context.Context, delay time.Duration) error {
			timer := time.NewTimer(delay)
			defer timer.Stop()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-timer.C:
				return nil
			}
		}
	}
	deadline := now().Add(timeout)

	for {
		if err := parent.Err(); err != nil {
			return nil, contextError(err)
		}
		job, err := fetch(parent)
		if err != nil {
			return nil, err
		}
		id, idOK := job["id"].(string)
		status, statusOK := job["status"].(string)
		if !idOK || id == "" || !statusOK || status == "" {
			return nil, &DecodeError{Message: "VediSMM API returned an invalid publication job"}
		}
		switch status {
		case "succeeded", "partially_succeeded":
			return job, nil
		case "failed", "cancelled":
			return nil, &JobFailedError{Job: job}
		}
		remaining := deadline.Sub(now())
		if remaining <= 0 {
			return nil, &TimeoutError{Message: fmt.Sprintf("VediSMM publication job %s did not finish in time", id)}
		}
		if err := sleeper(parent, min(interval, remaining)); err != nil {
			if parent.Err() != nil {
				return nil, contextError(parent.Err())
			}
			return nil, &TransportError{Message: "VediSMM job wait sleep failed: " + redactText(err.Error(), nil), Cause: err}
		}
	}
}
