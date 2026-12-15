# VediSMM Go SDK

Official standard-library-first Go client for all 112 operations of the VediSMM user API v1. The module deliberately contains no administrative API.

[Русская версия](README.ru.md) · [API documentation](https://vedismm.ru/docs/api) · [Security policy](SECURITY.md)

## Requirements

- Go 1.22–1.25

## Install

```bash
go get github.com/VediSMM/sdk-go@v0.6.0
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

The facade exposes `System`, `Auth`, `Profile`, `Sessions`, `Audit`, `PersonalTokens`, `Preferences`, `Networks`, `Connections`, `Accounts`, `Groups`, `Media`, `Posts`, `Jobs`, `Calendar`, `Projects`, `PluginPublications`, `Agency`, `Analytics`, `TrackingLinks`, `TrackingAnalytics`, and `Webhooks` services.

Tracking links have a focused typed surface. Destinations remain strings and are sent unchanged; validation, shortening, and attribution belong to the API:

```go
created, err := sdk.TrackingLinks.Create(
	context.Background(),
	vedismm.CreateTrackingLinkInput{DestinationURL: "https://example.com/article?a=1#part"},
	vedismm.WithIdempotencyKey("create-link-1"),
)
if err != nil {
	panic(err)
}
_, err = sdk.TrackingLinks.Disable(
	context.Background(), created.Data.Data.ID, vedismm.WithIfMatch(created.ETag),
)
```

There is intentionally no destination-update method. Create a new link when the destination changes. `TrackingAnalytics` provides summary, timeseries, link, post, source, and GeoJSON views with strict request network constants and open response network strings.

## Safety defaults

- Credentials stay in memory and are omitted from `String()` and sanitized errors.
- The SDK clones an injected `http.Client` and always rejects redirects.
- Retries are finite and allowed only for safe methods or calls with a stable idempotency key.
- Request deadlines and cancellation use `context.Context`; helpers start no goroutines.
- Response and error bodies are bounded; large uploads/downloads use readers, body factories, and sinks.
- Problem Details, rate limits, precondition failures, timeouts, cancellation, transport, and decoding remain distinguishable through `errors.As`.
- Webhook signatures use HMAC-SHA256 over the original bytes and optional atomic replay protection.

See the [English guide](docs/en/guide.md) and [API reference](docs/en/api-reference.md).

## VK photo layout

For a regular VK community post with 2–10 photos and no other media, set the top-level `vk_photo_layout` field to `vedismm.VKPhotoLayoutGrid` for a grid or `vedismm.VKPhotoLayoutCarousel` for a carousel. New posts default to `carousel`. Omit the field on PATCH to preserve the saved layout. [Check a draft without publishing](docs/en/guide.md#vk-photo-layout).

## Photos in a VK first comment

Upload JPEG or PNG images with the media upload operation. Pass up to ten media IDs in `first_comment_media_ids` in the JSON body for creating or updating a draft. Use `media_ids` for the post body. Select at least one VK wall destination with native photo upload available and optionally set `first_comment`. VK may process photos during upload. Other eligible destinations receive the text comment. For an update, an empty list clears the images and omission preserves them.

To retain original bytes and metadata in VediSMM storage, set the text multipart field `preserve_original` to `true`.

Write the text field with `multipart.Writer.WriteField` before closing the request body.

## Agency clients

The agency service exposes `listAgencyClients`, `inviteAgencyClient` and `revokeAgencyClient` using `agency:read` / `agency:write`. Clients confirm invitations in the web dashboard.
