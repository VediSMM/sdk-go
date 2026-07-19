package vedismm

import (
	"crypto/rand"
	"fmt"
	"io"
)

// NewIdempotencyKey returns a cryptographically random UUID v4.
func NewIdempotencyKey() (string, error) { return newIdempotencyKey(rand.Reader) }

func newIdempotencyKey(source io.Reader) (string, error) {
	if source == nil {
		return "", &ConfigurationError{Message: "idempotency random source must not be nil"}
	}
	bytes := make([]byte, 16)
	if _, err := io.ReadFull(source, bytes); err != nil {
		return "", &TransportError{Message: "unable to generate idempotency key", Cause: err}
	}
	bytes[6] = (bytes[6] & 0x0f) | 0x40
	bytes[8] = (bytes[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		bytes[0:4], bytes[4:6], bytes[6:8], bytes[8:10], bytes[10:16]), nil
}
