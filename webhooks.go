package vedismm

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ReplayStore atomically claims an event ID until an expiry time.
type ReplayStore interface {
	Claim(context.Context, string, time.Time) (bool, error)
}

// MemoryReplayStore is concurrency-safe and intended for tests or single-process applications.
type MemoryReplayStore struct {
	mu     sync.Mutex
	claims map[string]time.Time
	now    func() time.Time
}

// NewMemoryReplayStore creates a replay store with an injectable clock.
func NewMemoryReplayStore(now func() time.Time) *MemoryReplayStore {
	if now == nil {
		now = time.Now
	}
	return &MemoryReplayStore{claims: make(map[string]time.Time), now: now}
}

// Claim atomically accepts a new event and rejects a duplicate.
func (store *MemoryReplayStore) Claim(ctx context.Context, eventID string, expiresAt time.Time) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	now := store.now()
	for id, expiry := range store.claims {
		if expiry.Before(now) {
			delete(store.claims, id)
		}
	}
	if _, exists := store.claims[eventID]; exists {
		return false, nil
	}
	store.claims[eventID] = expiresAt
	return true, nil
}

// WebhookVerificationOptions contains the original webhook bytes and signed headers.
type WebhookVerificationOptions struct {
	Secret      string
	Timestamp   string
	Signature   string
	Body        []byte
	Tolerance   time.Duration
	Now         time.Time
	EventID     string
	ReplayStore ReplayStore
}

// VerifyWebhook validates timestamp, HMAC-SHA256, and optional replay protection.
func VerifyWebhook(ctx context.Context, options WebhookVerificationOptions) (bool, error) {
	if ctx == nil {
		return false, &ConfigurationError{Message: "context must not be nil"}
	}
	if err := ctx.Err(); err != nil {
		return false, contextError(err)
	}
	if options.Secret == "" {
		return false, &ConfigurationError{Message: "webhook secret must not be empty"}
	}
	tolerance := options.Tolerance
	if tolerance == 0 {
		tolerance = 5 * time.Minute
	}
	if tolerance < 0 {
		return false, &ConfigurationError{Message: "webhook tolerance must not be negative"}
	}
	if len(options.Timestamp) < 10 || strings.Trim(options.Timestamp, "0123456789") != "" {
		return false, nil
	}
	timestamp, err := strconv.ParseInt(options.Timestamp, 10, 64)
	if err != nil {
		return false, nil
	}
	if !strings.HasPrefix(options.Signature, "v1=") || len(options.Signature) != 67 {
		return false, nil
	}
	provided, err := hex.DecodeString(strings.TrimPrefix(options.Signature, "v1="))
	if err != nil || len(provided) != sha256.Size {
		return false, nil
	}
	now := options.Now
	if now.IsZero() {
		now = time.Now()
	}
	eventTime := time.Unix(timestamp, 0)
	if absoluteDuration(now.Sub(eventTime)) > tolerance {
		return false, nil
	}

	digest := hmac.New(sha256.New, []byte(options.Secret))
	_, _ = digest.Write([]byte(options.Timestamp))
	_, _ = digest.Write([]byte("."))
	_, _ = digest.Write(options.Body)
	if !hmac.Equal(digest.Sum(nil), provided) {
		return false, nil
	}
	if options.EventID != "" || options.ReplayStore != nil {
		if options.EventID == "" || options.ReplayStore == nil {
			return false, &ConfigurationError{Message: "event ID and replay store must be provided together"}
		}
		claimed, err := options.ReplayStore.Claim(ctx, options.EventID, now.Add(tolerance))
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return false, contextError(err)
			}
			return false, &TransportError{Message: "webhook replay store failed: " + redactText(err.Error(), nil), Cause: err}
		}
		return claimed, nil
	}
	return true, nil
}

func absoluteDuration(value time.Duration) time.Duration {
	if value < 0 {
		return -value
	}
	return value
}
