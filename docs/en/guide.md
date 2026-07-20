# VediSMM Go SDK guide

## Client lifecycle and authentication

Create one `Client`/`SDK` and reuse it. The SDK clones an injected `http.Client`, preserves its transport, jar and timeout, but replaces `CheckRedirect` with `http.ErrUseLastResponse`. This prevents a Bearer credential from crossing origins.

The default base URL is `https://vedismm.ru/api/v1`. Custom URLs require HTTPS; HTTP is accepted only for loopback hosts. Use `WithTokenProvider` for rotating credentials. Providers receive the request context and must not log or persist tokens.

Authenticated calls send the same in-memory credential through both
`Authorization: Bearer` and VediSMM's `X-API-Token` proxy fallback. The API
gives `Authorization` priority. Both headers are SDK-managed and must never be
logged.

## Calling operations

Named service methods take `context.Context` first and `CallOptions` second:

- `Path` replaces `{parameters}` through `url.PathEscape` and rejects missing/unused values;
- `Query` is `url.Values`, preserving repeated keys;
- `Body` is JSON encoded and replayable;
- `RawBody` is a one-shot `io.Reader` and is never retried;
- `BodyFactory` creates a fresh `io.ReadCloser` for each safe retry;
- `ContentType`, `Headers`, `IdempotencyKey`, and `IfMatch` control protocol metadata;
- `Sink` streams a response into a caller-owned writer.

The generic `Client.Call` remains available for infrastructure code, but application code should prefer domain services.

## Errors, cancellation, and retries

Use `errors.As` with `*APIError`, `*RateLimitError`, `*PreconditionFailedError`, `*TimeoutError`, `*CancelledError`, `*TransportError`, `*RedirectError`, and `*DecodeError`. API errors preserve status, code, detail, validation errors, request ID, and a capped `RetryAfter` duration after redaction.

One context deadline covers all attempts. The default budget is two additional attempts. `429`, `502`, `503`, `504`, and transient transport failures are retried only for `GET`, `PUT`, `DELETE`, or a call with `IdempotencyKey`. `Retry-After` is capped at 30 seconds. A custom sleeper remains context-aware.

## Pagination

`Pager[T]` is a pull iterator: call `Next(ctx)` until `ok` is false. The fetcher receives only the opaque cursor returned by the previous page. The pager copies cursor values, rejects empty/cyclic cursors, and creates no goroutine.

## Optimistic concurrency

Persist `Response.ETag` and pass it through `CallOptions.IfMatch`. On `PreconditionFailedError`, read the resource again and consciously reapply the change to the latest version.

## Media streaming

Use `RawBody` for a single upload attempt or `BodyFactory` when a safe retry can recreate the stream. Provide the exact multipart content type including its boundary. Use `Sink` for downloads; the caller owns and closes it. Configure response limits explicitly for files larger than the safe default.

## Publication jobs

`WaitForJob` polls a caller-provided `JobFetcher` with a finite timeout and context cancellation. It returns `succeeded`/`partially_succeeded`, raises `JobFailedError` for `failed`/`cancelled`, and leaves no background goroutine.

## Webhooks

`VerifyWebhook` accepts the original body bytes, signed timestamp, and `v1=<64 lowercase hex>` signature. It uses HMAC-SHA256 and `hmac.Equal`, enforces a tolerance window, and can atomically claim an event ID through `ReplayStore`. `MemoryReplayStore` is concurrency-safe; distributed deployments should implement the interface with a unique database insert or `SET NX`.
