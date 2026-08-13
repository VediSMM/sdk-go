package vedismm_test

import (
	"io"
	"net/http"
	"net/url"
	"time"

	vedismm "github.com/VediSMM/sdk-go"
)

// Keep the original exported CallOptions struct shape compatible with positional literals.
var _ = vedismm.CallOptions{
	map[string]string(nil),
	url.Values(nil),
	any(nil),
	io.Reader(nil),
	(func() (io.ReadCloser, error))(nil),
	"",
	http.Header(nil),
	"",
	"",
	time.Duration(0),
	io.Writer(nil),
}
