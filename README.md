# VediSMM Go SDK

Official standard-library-first Go client for all 83 operations of the VediSMM user API v1. The module deliberately contains no administrative API.

[Русская версия](README.ru.md) · [API documentation](https://vedismm.ru/docs/api) · [Security policy](SECURITY.md)

## Requirements

- Go 1.22–1.25

## Install

```bash
go get github.com/VediSMM/sdk-go@v0.1.1
```

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"os"

	vedismm "github.com/VediSMM/sdk-go"
)

func main() {
	sdk, err := vedismm.New(vedismm.WithAccessToken(os.Getenv("VEDISMM_TOKEN")))
	if err != nil {
		panic(err)
	}
	response, err := sdk.Profile.GetMe(context.Background(), vedismm.CallOptions{})
	if err != nil {
		panic(err)
	}
	fmt.Printf("%v\n", response.Data)
}
```

The facade exposes `System`, `Auth`, `Profile`, `Sessions`, `Audit`, `PersonalTokens`, `Preferences`, `Networks`, `Connections`, `Accounts`, `Groups`, `Media`, `Posts`, `Jobs`, `Calendar`, `Analytics`, and `Webhooks` services.

## Safety defaults

- Credentials stay in memory and are omitted from `String()` and sanitized errors.
- The SDK clones an injected `http.Client` and always rejects redirects.
- Retries are finite and allowed only for safe methods or calls with a stable idempotency key.
- Request deadlines and cancellation use `context.Context`; helpers start no goroutines.
- Response and error bodies are bounded; large uploads/downloads use readers, body factories, and sinks.
- Problem Details, rate limits, precondition failures, timeouts, cancellation, transport, and decoding remain distinguishable through `errors.As`.
- Webhook signatures use HMAC-SHA256 over the original bytes and optional atomic replay protection.

See the [English guide](docs/en/guide.md) and [API reference](docs/en/api-reference.md).
