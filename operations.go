// Code generated from contract/sdk-operations.json for conformance. DO NOT EDIT.
// The transport and public service API are native, hand-designed Go code.

package vedismm

// Operation describes one canonical VediSMM user API operation.
type Operation struct {
	Method              string
	Path                string
	Tag                 string
	Authenticated       bool
	Scopes              []string
	RequestContentTypes []string
	ResponseStatuses    []string
	Capabilities        []string
}

var operationCatalog = map[string]Operation{
	"cancelAccountConnection": {
		Method: "delete", Path: "/connection-sessions/{id}", Tag: "Connections", Authenticated: true,
		Scopes: []string{"accounts:write"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"204", "401", "403", "404", "409", "500"}, Capabilities: []string{"authenticated"},
	},
	"changePassword": {
		Method: "put", Path: "/me/password", Tag: "Profile", Authenticated: true,
		Scopes: []string{"profile:write"}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"204", "400", "401", "403", "413", "415", "422", "500"}, Capabilities: []string{"authenticated"},
	},
	"checkPostConstraints": {
		Method: "post", Path: "/posts/constraints", Tag: "Posts", Authenticated: true,
		Scopes: []string{"posts:read"}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"200", "400", "401", "403", "413", "415", "422", "500"}, Capabilities: []string{"authenticated"},
	},
	"confirmAccountConnection": {
		Method: "post", Path: "/connection-sessions/{id}/confirm", Tag: "Connections", Authenticated: true,
		Scopes: []string{"accounts:write"}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"200", "400", "401", "403", "404", "409", "413", "415", "422", "500"}, Capabilities: []string{"authenticated", "idempotency_key"},
	},
	"createContentTemplate": {
		Method: "post", Path: "/me/templates", Tag: "Preferences", Authenticated: true,
		Scopes: []string{"profile:write"}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"201", "400", "401", "403", "409", "413", "415", "422", "500"}, Capabilities: []string{"authenticated"},
	},
	"createGroup": {
		Method: "post", Path: "/groups", Tag: "Groups", Authenticated: true,
		Scopes: []string{"groups:write"}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"201", "400", "401", "403", "413", "415", "422", "500"}, Capabilities: []string{"authenticated"},
	},
	"createPersonalToken": {
		Method: "post", Path: "/personal-tokens", Tag: "Personal tokens", Authenticated: true,
		Scopes: []string{"profile:write"}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"201", "400", "401", "403", "409", "413", "415", "422", "500"}, Capabilities: []string{"authenticated"},
	},
	"createPostDraft": {
		Method: "post", Path: "/posts", Tag: "Posts", Authenticated: true,
		Scopes: []string{"posts:write"}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"201", "400", "401", "403", "409", "413", "415", "422", "500"}, Capabilities: []string{"authenticated", "idempotency_key"},
	},
	"createWebhook": {
		Method: "post", Path: "/webhooks", Tag: "Webhooks", Authenticated: true,
		Scopes: []string{"webhooks:write"}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"201", "400", "401", "403", "409", "413", "415", "422", "500"}, Capabilities: []string{"authenticated", "idempotency_key"},
	},
	"deleteContentTemplate": {
		Method: "delete", Path: "/me/templates/{id}", Tag: "Preferences", Authenticated: true,
		Scopes: []string{"profile:write"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"204", "401", "403", "404", "412", "428", "500"}, Capabilities: []string{"authenticated", "optimistic_concurrency"},
	},
	"deleteGroup": {
		Method: "delete", Path: "/groups/{id}", Tag: "Groups", Authenticated: true,
		Scopes: []string{"groups:write"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"204", "401", "403", "404", "412", "428", "500"}, Capabilities: []string{"authenticated", "optimistic_concurrency"},
	},
	"deleteMe": {
		Method: "delete", Path: "/me", Tag: "Profile", Authenticated: true,
		Scopes: []string{"profile:write"}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"202", "400", "401", "403", "409", "413", "415", "422", "500"}, Capabilities: []string{"async_job", "authenticated", "idempotency_key"},
	},
	"deleteMedia": {
		Method: "delete", Path: "/media/{id}", Tag: "Media", Authenticated: true,
		Scopes: []string{"media:write"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"204", "401", "403", "404", "409", "500"}, Capabilities: []string{"authenticated"},
	},
	"deletePostDraft": {
		Method: "delete", Path: "/posts/{id}", Tag: "Posts", Authenticated: true,
		Scopes: []string{"posts:write"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"204", "401", "403", "404", "409", "412", "428", "500"}, Capabilities: []string{"authenticated", "optimistic_concurrency"},
	},
	"deletePostEverywhere": {
		Method: "post", Path: "/posts/{id}/delete-everywhere", Tag: "Publication jobs", Authenticated: true,
		Scopes: []string{"posts:publish"}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"202", "400", "401", "403", "404", "409", "413", "415", "422", "500"}, Capabilities: []string{"async_job", "authenticated", "idempotency_key"},
	},
	"deleteWebhook": {
		Method: "delete", Path: "/webhooks/{webhook_id}", Tag: "Webhooks", Authenticated: true,
		Scopes: []string{"webhooks:write"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"204", "401", "403", "404", "412", "428", "500"}, Capabilities: []string{"authenticated", "optimistic_concurrency"},
	},
	"disconnectAccount": {
		Method: "delete", Path: "/accounts/{id}", Tag: "Accounts", Authenticated: true,
		Scopes: []string{"accounts:write"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "401", "403", "404", "409", "500"}, Capabilities: []string{"authenticated"},
	},
	"forgotPassword": {
		Method: "post", Path: "/auth/forgot-password", Tag: "Auth", Authenticated: false,
		Scopes: []string{}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"202", "400", "413", "415", "422", "429", "500", "503"}, Capabilities: []string{"async_job"},
	},
	"getAccount": {
		Method: "get", Path: "/accounts/{id}", Tag: "Accounts", Authenticated: true,
		Scopes: []string{"accounts:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "401", "403", "404", "500"}, Capabilities: []string{"authenticated"},
	},
	"getAccountConnection": {
		Method: "get", Path: "/connection-sessions/{id}", Tag: "Connections", Authenticated: true,
		Scopes: []string{"accounts:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "401", "403", "404", "500"}, Capabilities: []string{"authenticated"},
	},
	"getAnalyticsAudience": {
		Method: "get", Path: "/analytics/audience", Tag: "Analytics", Authenticated: true,
		Scopes: []string{"analytics:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "401", "403", "422", "500"}, Capabilities: []string{"authenticated"},
	},
	"getAnalyticsNetworks": {
		Method: "get", Path: "/analytics/networks", Tag: "Analytics", Authenticated: true,
		Scopes: []string{"analytics:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "401", "403", "422", "500"}, Capabilities: []string{"authenticated"},
	},
	"getAnalyticsSummary": {
		Method: "get", Path: "/analytics/summary", Tag: "Analytics", Authenticated: true,
		Scopes: []string{"analytics:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "401", "403", "422", "500"}, Capabilities: []string{"authenticated"},
	},
	"getAnalyticsTimeseries": {
		Method: "get", Path: "/analytics/timeseries", Tag: "Analytics", Authenticated: true,
		Scopes: []string{"analytics:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "401", "403", "422", "500"}, Capabilities: []string{"authenticated"},
	},
	"getContentTemplate": {
		Method: "get", Path: "/me/templates/{id}", Tag: "Preferences", Authenticated: true,
		Scopes: []string{"profile:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "401", "403", "404", "500"}, Capabilities: []string{"authenticated"},
	},
	"getGroup": {
		Method: "get", Path: "/groups/{id}", Tag: "Groups", Authenticated: true,
		Scopes: []string{"groups:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "401", "403", "404", "500"}, Capabilities: []string{"authenticated"},
	},
	"getMe": {
		Method: "get", Path: "/me", Tag: "Profile", Authenticated: true,
		Scopes: []string{"profile:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "401", "403", "500"}, Capabilities: []string{"authenticated"},
	},
	"getMedia": {
		Method: "get", Path: "/media/{id}", Tag: "Media", Authenticated: true,
		Scopes: []string{"media:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "401", "403", "404", "500"}, Capabilities: []string{"authenticated"},
	},
	"getMediaContent": {
		Method: "get", Path: "/media/{id}/content", Tag: "Media", Authenticated: true,
		Scopes: []string{"media:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "401", "403", "404", "500"}, Capabilities: []string{"authenticated", "binary_response"},
	},
	"getNetwork": {
		Method: "get", Path: "/networks/{key}", Tag: "Networks", Authenticated: true,
		Scopes: []string{"networks:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "401", "403", "404", "422", "500"}, Capabilities: []string{"authenticated"},
	},
	"getOpenApi": {
		Method: "get", Path: "/openapi.json", Tag: "System", Authenticated: false,
		Scopes: []string{}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "500"}, Capabilities: []string{},
	},
	"getPersonalToken": {
		Method: "get", Path: "/personal-tokens/{id}", Tag: "Personal tokens", Authenticated: true,
		Scopes: []string{"profile:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "401", "403", "404", "500"}, Capabilities: []string{"authenticated"},
	},
	"getPost": {
		Method: "get", Path: "/posts/{id}", Tag: "Posts", Authenticated: true,
		Scopes: []string{"posts:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "401", "403", "404", "500"}, Capabilities: []string{"authenticated"},
	},
	"getPublicationJob": {
		Method: "get", Path: "/jobs/{job_id}", Tag: "Publication jobs", Authenticated: true,
		Scopes: []string{"jobs:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "401", "403", "404", "500"}, Capabilities: []string{"authenticated"},
	},
	"getSession": {
		Method: "get", Path: "/sessions/{id}", Tag: "Sessions", Authenticated: true,
		Scopes: []string{"profile:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "401", "403", "404", "500"}, Capabilities: []string{"authenticated"},
	},
	"getSignatures": {
		Method: "get", Path: "/me/signatures", Tag: "Preferences", Authenticated: true,
		Scopes: []string{"profile:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "401", "403", "500"}, Capabilities: []string{"authenticated"},
	},
	"getSignedMediaContent": {
		Method: "get", Path: "/media-content", Tag: "Media", Authenticated: false,
		Scopes: []string{}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "404", "422", "500"}, Capabilities: []string{"binary_response"},
	},
	"getWebhook": {
		Method: "get", Path: "/webhooks/{webhook_id}", Tag: "Webhooks", Authenticated: true,
		Scopes: []string{"webhooks:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "401", "403", "404", "500"}, Capabilities: []string{"authenticated"},
	},
	"getWebhookDelivery": {
		Method: "get", Path: "/webhooks/{webhook_id}/deliveries/{delivery_id}", Tag: "Webhooks", Authenticated: true,
		Scopes: []string{"webhooks:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "401", "403", "404", "500"}, Capabilities: []string{"authenticated"},
	},
	"listAccounts": {
		Method: "get", Path: "/accounts", Tag: "Accounts", Authenticated: true,
		Scopes: []string{"accounts:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "400", "401", "403", "422", "500"}, Capabilities: []string{"authenticated", "cursor_pagination"},
	},
	"listAnalyticsPosts": {
		Method: "get", Path: "/analytics/posts", Tag: "Analytics", Authenticated: true,
		Scopes: []string{"analytics:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "400", "401", "403", "422", "500"}, Capabilities: []string{"authenticated", "cursor_pagination"},
	},
	"listAuditEvents": {
		Method: "get", Path: "/audit-events", Tag: "Audit", Authenticated: true,
		Scopes: []string{"profile:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "400", "401", "403", "422", "500"}, Capabilities: []string{"authenticated", "cursor_pagination"},
	},
	"listCalendarEvents": {
		Method: "get", Path: "/calendar", Tag: "Calendar", Authenticated: true,
		Scopes: []string{"calendar:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "400", "401", "403", "422", "500"}, Capabilities: []string{"authenticated", "cursor_pagination"},
	},
	"listContentTemplates": {
		Method: "get", Path: "/me/templates", Tag: "Preferences", Authenticated: true,
		Scopes: []string{"profile:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "400", "401", "403", "422", "500"}, Capabilities: []string{"authenticated", "cursor_pagination"},
	},
	"listGroups": {
		Method: "get", Path: "/groups", Tag: "Groups", Authenticated: true,
		Scopes: []string{"groups:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "400", "401", "403", "422", "500"}, Capabilities: []string{"authenticated", "cursor_pagination"},
	},
	"listMedia": {
		Method: "get", Path: "/media", Tag: "Media", Authenticated: true,
		Scopes: []string{"media:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "400", "401", "403", "422", "500"}, Capabilities: []string{"authenticated", "cursor_pagination"},
	},
	"listNetworks": {
		Method: "get", Path: "/networks", Tag: "Networks", Authenticated: true,
		Scopes: []string{"networks:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "401", "403", "422", "500"}, Capabilities: []string{"authenticated"},
	},
	"listPersonalTokens": {
		Method: "get", Path: "/personal-tokens", Tag: "Personal tokens", Authenticated: true,
		Scopes: []string{"profile:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "401", "403", "500"}, Capabilities: []string{"authenticated"},
	},
	"listPosts": {
		Method: "get", Path: "/posts", Tag: "Posts", Authenticated: true,
		Scopes: []string{"posts:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "400", "401", "403", "422", "500"}, Capabilities: []string{"authenticated", "cursor_pagination"},
	},
	"listPublicationJobs": {
		Method: "get", Path: "/jobs", Tag: "Publication jobs", Authenticated: true,
		Scopes: []string{"jobs:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "400", "401", "403", "422", "500"}, Capabilities: []string{"authenticated", "cursor_pagination"},
	},
	"listSessions": {
		Method: "get", Path: "/sessions", Tag: "Sessions", Authenticated: true,
		Scopes: []string{"profile:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "401", "403", "500"}, Capabilities: []string{"authenticated"},
	},
	"listWebhookDeliveries": {
		Method: "get", Path: "/webhooks/{webhook_id}/deliveries", Tag: "Webhooks", Authenticated: true,
		Scopes: []string{"webhooks:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "400", "401", "403", "404", "422", "500"}, Capabilities: []string{"authenticated", "cursor_pagination"},
	},
	"listWebhooks": {
		Method: "get", Path: "/webhooks", Tag: "Webhooks", Authenticated: true,
		Scopes: []string{"webhooks:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "400", "401", "403", "422", "500"}, Capabilities: []string{"authenticated", "cursor_pagination"},
	},
	"login": {
		Method: "post", Path: "/auth/login", Tag: "Auth", Authenticated: false,
		Scopes: []string{}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"200", "400", "401", "413", "415", "422", "429", "500", "503"}, Capabilities: []string{},
	},
	"logout": {
		Method: "post", Path: "/auth/logout", Tag: "Auth", Authenticated: true,
		Scopes: []string{"profile:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"204", "401", "403", "500"}, Capabilities: []string{"authenticated"},
	},
	"logoutAll": {
		Method: "post", Path: "/auth/logout-all", Tag: "Auth", Authenticated: true,
		Scopes: []string{"profile:read"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"204", "401", "403", "500"}, Capabilities: []string{"authenticated"},
	},
	"ping": {
		Method: "get", Path: "/ping", Tag: "System", Authenticated: false,
		Scopes: []string{}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "500"}, Capabilities: []string{},
	},
	"publishPost": {
		Method: "post", Path: "/posts/{id}/publish", Tag: "Publication jobs", Authenticated: true,
		Scopes: []string{"posts:publish"}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"202", "400", "401", "403", "404", "409", "412", "413", "415", "422", "500"}, Capabilities: []string{"async_job", "authenticated", "idempotency_key"},
	},
	"refresh": {
		Method: "post", Path: "/auth/refresh", Tag: "Auth", Authenticated: false,
		Scopes: []string{}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"200", "400", "401", "413", "415", "422", "429", "500", "503"}, Capabilities: []string{},
	},
	"register": {
		Method: "post", Path: "/auth/register", Tag: "Auth", Authenticated: false,
		Scopes: []string{}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"202", "400", "413", "415", "422", "429", "500", "503"}, Capabilities: []string{"async_job"},
	},
	"replaceGroupAccounts": {
		Method: "put", Path: "/groups/{id}/accounts", Tag: "Groups", Authenticated: true,
		Scopes: []string{"groups:write"}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"200", "400", "401", "403", "404", "412", "413", "415", "422", "428", "500"}, Capabilities: []string{"authenticated", "optimistic_concurrency"},
	},
	"replaceSignatures": {
		Method: "put", Path: "/me/signatures", Tag: "Preferences", Authenticated: true,
		Scopes: []string{"profile:write"}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"200", "400", "401", "403", "413", "415", "422", "500"}, Capabilities: []string{"authenticated"},
	},
	"resendVerification": {
		Method: "post", Path: "/auth/email/resend", Tag: "Auth", Authenticated: false,
		Scopes: []string{}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"202", "400", "413", "415", "422", "429", "500", "503"}, Capabilities: []string{"async_job"},
	},
	"resetPassword": {
		Method: "post", Path: "/auth/reset-password", Tag: "Auth", Authenticated: false,
		Scopes: []string{}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"204", "400", "413", "415", "422", "429", "500", "503"}, Capabilities: []string{},
	},
	"retryPostTargets": {
		Method: "post", Path: "/posts/{id}/retry", Tag: "Publication jobs", Authenticated: true,
		Scopes: []string{"posts:publish"}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"202", "400", "401", "403", "404", "409", "413", "415", "422", "500"}, Capabilities: []string{"async_job", "authenticated", "idempotency_key"},
	},
	"retryWebhookDelivery": {
		Method: "post", Path: "/webhooks/{webhook_id}/deliveries/{delivery_id}/retry", Tag: "Webhooks", Authenticated: true,
		Scopes: []string{"webhooks:write"}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"202", "400", "401", "403", "404", "409", "413", "415", "422", "500"}, Capabilities: []string{"async_job", "authenticated", "idempotency_key"},
	},
	"revokePersonalToken": {
		Method: "delete", Path: "/personal-tokens/{id}", Tag: "Personal tokens", Authenticated: true,
		Scopes: []string{"profile:write"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"204", "401", "403", "404", "500"}, Capabilities: []string{"authenticated"},
	},
	"revokeSession": {
		Method: "delete", Path: "/sessions/{id}", Tag: "Sessions", Authenticated: true,
		Scopes: []string{"profile:write"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"204", "401", "403", "404", "500"}, Capabilities: []string{"authenticated"},
	},
	"rotatePersonalToken": {
		Method: "post", Path: "/personal-tokens/{id}/rotate", Tag: "Personal tokens", Authenticated: true,
		Scopes: []string{"profile:write"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "401", "403", "404", "409", "500"}, Capabilities: []string{"authenticated"},
	},
	"rotateWebhookSecret": {
		Method: "post", Path: "/webhooks/{webhook_id}/rotate-secret", Tag: "Webhooks", Authenticated: true,
		Scopes: []string{"webhooks:write"}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"200", "400", "401", "403", "404", "409", "413", "415", "422", "500"}, Capabilities: []string{"authenticated", "idempotency_key"},
	},
	"schedulePost": {
		Method: "post", Path: "/posts/{id}/schedule", Tag: "Posts", Authenticated: true,
		Scopes: []string{"posts:publish"}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"200", "400", "401", "403", "404", "409", "412", "413", "415", "422", "428", "500"}, Capabilities: []string{"authenticated", "optimistic_concurrency"},
	},
	"startAccountConnection": {
		Method: "post", Path: "/connection-sessions", Tag: "Connections", Authenticated: true,
		Scopes: []string{"accounts:write"}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"200", "201", "400", "401", "403", "409", "413", "415", "422", "500", "502"}, Capabilities: []string{"authenticated", "idempotency_key"},
	},
	"testWebhook": {
		Method: "post", Path: "/webhooks/{webhook_id}/test", Tag: "Webhooks", Authenticated: true,
		Scopes: []string{"webhooks:write"}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"202", "400", "401", "403", "404", "409", "413", "415", "422", "500"}, Capabilities: []string{"async_job", "authenticated", "idempotency_key"},
	},
	"unschedulePost": {
		Method: "post", Path: "/posts/{id}/unschedule", Tag: "Posts", Authenticated: true,
		Scopes: []string{"posts:publish"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "401", "403", "404", "409", "412", "428", "500"}, Capabilities: []string{"authenticated", "optimistic_concurrency"},
	},
	"updateContentTemplate": {
		Method: "patch", Path: "/me/templates/{id}", Tag: "Preferences", Authenticated: true,
		Scopes: []string{"profile:write"}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"200", "400", "401", "403", "404", "412", "413", "415", "422", "428", "500"}, Capabilities: []string{"authenticated", "optimistic_concurrency"},
	},
	"updateGroup": {
		Method: "patch", Path: "/groups/{id}", Tag: "Groups", Authenticated: true,
		Scopes: []string{"groups:write"}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"200", "400", "401", "403", "404", "412", "413", "415", "422", "428", "500"}, Capabilities: []string{"authenticated", "optimistic_concurrency"},
	},
	"updateMe": {
		Method: "patch", Path: "/me", Tag: "Profile", Authenticated: true,
		Scopes: []string{"profile:write"}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"200", "400", "401", "403", "413", "415", "422", "500"}, Capabilities: []string{"authenticated"},
	},
	"updatePersonalToken": {
		Method: "patch", Path: "/personal-tokens/{id}", Tag: "Personal tokens", Authenticated: true,
		Scopes: []string{"profile:write"}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"200", "400", "401", "403", "404", "409", "413", "415", "422", "500"}, Capabilities: []string{"authenticated"},
	},
	"updatePostDraft": {
		Method: "patch", Path: "/posts/{id}", Tag: "Posts", Authenticated: true,
		Scopes: []string{"posts:write"}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"200", "400", "401", "403", "404", "409", "412", "413", "415", "422", "428", "500"}, Capabilities: []string{"authenticated", "optimistic_concurrency"},
	},
	"updateWebhook": {
		Method: "patch", Path: "/webhooks/{webhook_id}", Tag: "Webhooks", Authenticated: true,
		Scopes: []string{"webhooks:write"}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"200", "400", "401", "403", "404", "409", "412", "413", "415", "422", "428", "500"}, Capabilities: []string{"authenticated", "optimistic_concurrency"},
	},
	"uploadMedia": {
		Method: "post", Path: "/media", Tag: "Media", Authenticated: true,
		Scopes: []string{"media:write"}, RequestContentTypes: []string{"multipart/form-data"},
		ResponseStatuses: []string{"201", "401", "403", "409", "413", "415", "422", "429", "500", "503"}, Capabilities: []string{"authenticated", "multipart_upload"},
	},
	"verifyAccount": {
		Method: "post", Path: "/accounts/{id}/verify", Tag: "Accounts", Authenticated: true,
		Scopes: []string{"accounts:write"}, RequestContentTypes: []string{},
		ResponseStatuses: []string{"200", "401", "403", "404", "422", "500", "502"}, Capabilities: []string{"authenticated"},
	},
	"verifyEmail": {
		Method: "post", Path: "/auth/email/verify", Tag: "Auth", Authenticated: false,
		Scopes: []string{}, RequestContentTypes: []string{"application/json"},
		ResponseStatuses: []string{"204", "400", "413", "415", "422", "429", "500", "503"}, Capabilities: []string{},
	},
}

// Operations returns a defensive copy of exactly the public user API v1 surface.
func Operations() map[string]Operation {
	result := make(map[string]Operation, len(operationCatalog))
	for operationID, operation := range operationCatalog {
		operation.Scopes = append([]string(nil), operation.Scopes...)
		operation.RequestContentTypes = append([]string(nil), operation.RequestContentTypes...)
		operation.ResponseStatuses = append([]string(nil), operation.ResponseStatuses...)
		operation.Capabilities = append([]string(nil), operation.Capabilities...)
		result[operationID] = operation
	}
	return result
}
