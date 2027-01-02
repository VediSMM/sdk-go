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

Focused tracking methods take functional `CallOption` values. `WithIdempotencyKey` and `WithIfMatch` compose with `WithCallOptions`, which defensively copies existing headers, query values, timeouts, streams, and other transport options before the service adds its canonical path, filter, or body.

## Errors, cancellation, and retries

Use `errors.As` with `*APIError`, `*RateLimitError`, `*PreconditionFailedError`, `*TimeoutError`, `*CancelledError`, `*TransportError`, `*RedirectError`, and `*DecodeError`. API errors preserve status, code, detail, validation errors, request ID, and a capped `RetryAfter` duration after redaction.

One context deadline covers all attempts. The default budget is two additional attempts. `429`, `502`, `503`, `504`, and transient transport failures are retried only for `GET`, `PUT`, `DELETE`, or a call with `IdempotencyKey`. `Retry-After` is capped at 30 seconds. A custom sleeper remains context-aware.

## Pagination

`Pager[T]` is a pull iterator: call `Next(ctx)` until `ok` is false. The fetcher receives only the opaque cursor returned by the previous page. The pager copies cursor values, rejects empty/cyclic cursors, and creates no goroutine.

`TrackingLinks.Iterate` and the three `TrackingAnalytics.Iterate*` methods use the same pager. They retain the initial limit, analytics date range, IDs, network, and call options while replacing only the opaque cursor on later pages.

## Tracking links and analytics

`TrackingLinks` exposes `Create`, `List`, `Iterate`, `Get`, `Disable`, and `Archive`. Creation passes `CreateTrackingLinkInput.DestinationURL` byte-for-byte as JSON and supports `WithIdempotencyKey`. Disable/archive support `WithIfMatch`; both return a new ETag. Destination updates do not exist because links are immutable.

`TrackingAnalytics` exposes `Summary`, `Timeseries`, `Links`, `Posts`, `Sources`, and `Geo`, plus pagers for the three list views. Request networks use the `TrackingNetwork*` constants and unknown request keys fail before I/O. Response networks are plain strings so a newly enabled server network remains decodable. Nullable timestamps, IDs, titles, filters, and cursors use pointers. GeoJSON coordinates and feature collections use JSON slices.

For post create/update bodies, nest `TrackingSettings` in `PostTrackingRequestOptions`. Both booleans are explicit and default to Go's `false`; the SDK never injects tracking options and never rewrites post URLs.

## Optimistic concurrency

Persist `Response.ETag` and pass it through `CallOptions.IfMatch`. On `PreconditionFailedError`, read the resource again and consciously reapply the change to the latest version.

## Media streaming

Use `RawBody` for a single upload attempt or `BodyFactory` when a safe retry can recreate the stream. Provide the exact multipart content type including its boundary. Use `Sink` for downloads; the caller owns and closes it. Configure response limits explicitly for files larger than the safe default.

## Publication jobs

`WaitForJob` polls a caller-provided `JobFetcher` with a finite timeout and context cancellation. It returns `succeeded`/`partially_succeeded`, raises `JobFailedError` for `failed`/`cancelled`, and leaves no background goroutine.

## Webhooks

`VerifyWebhook` accepts the original body bytes, signed timestamp, and `v1=<64 lowercase hex>` signature. It uses HMAC-SHA256 and `hmac.Equal`, enforces a tolerance window, and can atomically claim an event ID through `ReplayStore`. `MemoryReplayStore` is concurrency-safe; distributed deployments should implement the interface with a unique database insert or `SET NX`.


## Calendar readiness, CSV import, and publishing recovery

| Operation | SDK |
| --- | --- |
| Readiness | `sdk.Calendar.GetCalendarReadiness` |
| Preview import | `sdk.Calendar.PreviewCalendarImport` |
| Commit import | `sdk.Calendar.CommitCalendarImport` |
| Recover copy | `sdk.Jobs.RecoverPostTarget` |

Fetch calendar readiness for the next seven days to see affected posts and the recommended reconnect action for each account. Look at the per-target status and recovery information when a post has multiple destinations. Successful and uncertain targets are excluded from the recovery workflow.

For CSV import, upload image files to private media first and supply a filename-to-media-ID map together with the CSV text. Inspect the preview rows and resolve blocking errors. To schedule the reviewed batch, submit the same input plus `preview_hash` and a fresh `Idempotency-Key`. A changed preview must be reviewed again. Save the key to replay the same submission after a network interruption.

Use the account connection workflow for authorized reconnection. Once repaired, submit the exact skipped `target_id` to the recovery operation. Include the optional post `version` to detect a stale selection. To recover at a later time, provide a future RFC 3339 `scheduled_at`. Check the returned publication job before treating delivery as complete. See the [REST documentation](https://vedismm.ru/docs/api).

## VK photo layout

The optional string `vk_photo_layout` applies only to regular VK community posts containing 2–10 photos and no other media. Personal profiles, stories and other networks keep their own display rules. New posts default to `carousel`. Use `grid` for a grid.

Send the field alongside `media_ids` in the JSON body for `POST /posts`, `PATCH /posts/{id}`, `POST /posts/constraints` or `POST /plugin-publications/drafts`. Omit it on PATCH to keep the previous choice. To switch back explicitly, use `vedismm.VKPhotoLayoutCarousel`.

Replace the sample account and photo IDs with your own to check constraints without creating a post.

```go
body := map[string]any{
	"account_ids": []int{42},
	"media_ids": []int{101, 102},
	"vk_photo_layout": vedismm.VKPhotoLayoutGrid,
}
result, err := sdk.Posts.CheckPostConstraints(ctx, vedismm.CallOptions{Body: body})
```

In the API response, read `data.options.vk_photo_layout` for a post and `data.vk_photo_layout` for a plugin preflight. The preflight request uses the saved layout.

## Share a VK community post to stories

Send `{"account_ids":[42],"content":"News","vk_story":true}` to `POST /posts/constraints` before creating a draft. Replace 42 with a connected VK community account ID. The same optional top-level boolean works for creating or updating a post and for plugin drafts. It defaults to false. On PATCH, omit it to preserve the choice or send false to clear it. Review `options.vk_story` on a post and `vk_story` in preflight before confirming.

After each successful community wall post, a separate story links to that post. It uses the first photo or MP4 attachment, or a text card if there is no media. This includes scheduled posts. Check the story separately if it fails. Do not republish the wall post. Personal pages and standalone stories are excluded.

Use `comments_disabled_for` with `["vk","ok"]` to close comments on selected networks. Omit the first comment there. For a VK carousel, `vk_photo_crops` takes one rectangle per selected photo, for example `[{"media_id":31,"x":0,"y":0,"width":10000,"height":8000}]`. Coordinates start at the top left, in ten-thousandths of each original dimension. Send [] on PATCH to reset either list.

[All 126 operations, parameters, permissions and responses](https://vedismm.ru/docs/api) include VK post analytics and mobile activity, comments, thread details and replies.

## VK community message button

Send `"vk_message_button": true` at the top level of a constraint check or draft request. Connect a community via VK ID, enable its messages and attach 1–10 photos without video. The button opens the chat of the publishing community. Check `options.vk_message_button` in the post response and `vk_message_button` at preflight. Omit the field on PATCH to keep the choice or send `false` to disable it. Obtain fresh approval after changes.

## Audience report

Use `GetAnalyticsAudienceReport` under analytics with `analytics:read`. Example request `GET /api/v1/analytics/audience-report?days=30&limit=20&page=1`. Optionally filter by `network` and `account_id`. Read today's UTC totals from `data.overview` and `groups`, latest account readings from `rows` and 7, 30 or 90 days of history including both boundaries from `series`. While `has_more` is true, increment `page` for more accounts. Never sum page summaries. `null` means unavailable. Changes over 1, 7 and 30 days compare objects measured on both dates.

Use `/analytics/audience-report` for integrations. The `/mobile/audience` endpoint requires a mobile app session.

<!-- vedismm:begin -->
## Read-only analytics for one VK community

Use an owner session with `CreatePersonalToken`. Pass `vk_account_id` from `ListAccounts` and only `analytics:read` in `scopes`. The token permits `getAnalyticsAudienceReport` and `listAnalyticsVkPosts` for that connection only. Omit `account_id` and `group_id`. Use a separate publishing token. [REST examples](https://vedismm.ru/docs/api#vk-analytics-token)

## Agency client sites

Ask the owner to enable ChatGPT and API under agency access. In the agency client list choose Site token. Use it as the server-side Bearer token for this site only. Isolate configuration per client. Check destinations and start with a draft. Reset stored destination, project and post IDs when switching clients. Stop queued retries after revocation and obtain a new token after renewed consent. Never send credentials to chat or browser code.

## Connecting VK and limiting access to one community

For `StartAccountConnection` use `accounts:write`, a new `Idempotency-Key` and `{"network":"vk","mode":"manual","credentials":{"access_token":"<community key>","community":"club123"}}`. VediSMM verifies ownership and wall permission. Omit `community` to infer the owner from the key. Use VK ID for video.

To restrict an integration, pass the VediSMM connection ID from `ListAccounts` as `vk_account_id` in `CreatePersonalToken`. With this token send `{"account_ids":[42],"content":"Draft"}` to `CreatePostDraft`. Replace 42 with your connection ID. For HTTP 403 `community_token_restricted`, check the destination and use only files uploaded with this token. [Verify without publishing](https://vedismm.ru/docs/api#vk-community-token)

All integrations in a workspace share 120 requests per minute and 3000 per hour. On HTTP 429, wait for `Retry-After`.

## Threads

When Threads is available, use OAuth. Read `token_expires_at` and `recommended_action` from `ListAccounts`. For `reconnect`, ask the owner to sign in again. Check the job and the individual target for publication confirmation. A container ID alone cannot confirm success. If the outcome is unknown, check the profile before retrying.

## RSS and Atom

Use an owner token with `posts:read` to call `POST /api/v1/rss/preview`. Include the source ID and current version for edits. Show examples, mode, schedule and targets. After approval send the same settings and single-use `preview_token` within 15 minutes to `POST /api/v1/rss/sources` or `PUT /api/v1/rss/sources/{id}`. Existing entries are skipped. Writes require `posts:write`, `posts:publish` and a fresh Idempotency-Key per action. Reuse the key only to retry the same request after transport failure. To pause, send JSON containing `version` to `POST /api/v1/rss/sources/{id}/pause`. On conflict read the source again and confirm changes.
<!-- vedismm:end -->
