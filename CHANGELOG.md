# Changelog

## [0.9.1] - 2026-12-23

- Sync OpenAPI 1.17.1 and document VK community key verification, scoped drafts and workspace rate limits.

## [0.9.0] - 2026-12-20

- Add GetAnalyticsAudienceReport for per-network and per-account audience totals, changes and history (analytics:read, OpenAPI 1.17.0).

## [0.8.1] - 2026-12-19

- The SDK identifies itself in authenticated requests. The operations manifest now matches OpenAPI 1.15.0.

## [0.8.0] - 2026-12-17

- Support the opt-in VK community message button via `vk_message_button` in OpenAPI 1.13.0.

## [0.7.0] - 2026-12-16

- Support optional linked VK community stories, comment controls and carousel photo crops.
- Sync all 117 OpenAPI 1.12.0 operations including VK analytics and four mobile endpoints.

## [0.6.0] - 2026-12-15

- Added `VKPhotoLayout` for VK community posts with 2–10 photos. Choose `grid` or `carousel` and omit the field on PATCH to keep the saved layout.
- Synchronized all 112 user operations with OpenAPI 1.9.0.

## [0.5.0] - 2026-12-07

- Added agency client listing, invitation delivery and revocation.
- Adopted the canonical OpenAPI 1.8.0 contract with 112 operations.

All notable changes to this project are documented here. The project follows Semantic Versioning.

## [0.4.0] - 2026-12-06

- Sync the SDK operation catalog with VediSMM API contract 1.6.0.
- Document posting JPEG and PNG photo attachments to the first comment on a VK wall post.

## 0.3.0 — 2026-12-03

- Synchronized the public API operation catalog, including projects and agent publication operations.
- Added calendar readiness, CSV validation and commit, and recovery of individual skipped publication targets.

## [0.2.0] - 2026-08-15

- Added typed immutable tracking-link create/list/get/disable/archive services and cursor iteration; destination update remains intentionally absent.
- Added all six tracking-analytics endpoints, typed nullable aggregates, strict request networks, open response networks, and local GeoJSON list models.
- Added composable functional call options for idempotency and conditional mutations without dropping existing transport options.
- Added canonical post `TrackingSettings` without client-side URL rewriting or injected defaults.
- Synchronized the generated catalog with API contract 1.1.0: 94 operations, including generic ETag and service-unavailable capabilities.

## [0.1.1] - 2026-07-20

- Authenticated calls now send the same in-memory credential through both `Authorization: Bearer` and the API's `X-API-Token` proxy fallback.
- `X-API-Token` is reserved and cannot be replaced through custom request headers.

## [0.1.0] - 2026-07-19

- Initial native Go SDK for VediSMM user API v1.
- Complete 83-operation service surface for contract `1.0.0`.
- Context-aware secure transport, typed errors, bounded retries, pagination, jobs, streaming, idempotency, and webhook verification.
- English/Russian documentation, compiled example, artifact inspection, and Go 1.22–1.25 CI.
