# Go SDK API reference

The facade exposes exactly the 83 user API v1 operations below. Administrative operations are intentionally absent.

Every method has the signature `(context.Context, vedismm.CallOptions) (*vedismm.Response, error)`.

## `System`

- `GetOpenAPI` — `getOpenApi`
- `Ping` — `ping`

## `Auth`

- `ForgotPassword` — `forgotPassword`
- `Login` — `login`
- `Logout` — `logout`
- `LogoutAll` — `logoutAll`
- `Refresh` — `refresh`
- `Register` — `register`
- `ResendVerification` — `resendVerification`
- `ResetPassword` — `resetPassword`
- `VerifyEmail` — `verifyEmail`

## `Profile`

- `ChangePassword` — `changePassword`
- `DeleteMe` — `deleteMe`
- `GetMe` — `getMe`
- `UpdateMe` — `updateMe`

## `Sessions`

- `GetSession` — `getSession`
- `ListSessions` — `listSessions`
- `RevokeSession` — `revokeSession`

## `Audit`

- `ListAuditEvents` — `listAuditEvents`

## `PersonalTokens`

- `CreatePersonalToken` — `createPersonalToken`
- `GetPersonalToken` — `getPersonalToken`
- `ListPersonalTokens` — `listPersonalTokens`
- `RevokePersonalToken` — `revokePersonalToken`
- `RotatePersonalToken` — `rotatePersonalToken`
- `UpdatePersonalToken` — `updatePersonalToken`

## `Preferences`

- `CreateContentTemplate` — `createContentTemplate`
- `DeleteContentTemplate` — `deleteContentTemplate`
- `GetContentTemplate` — `getContentTemplate`
- `GetSignatures` — `getSignatures`
- `ListContentTemplates` — `listContentTemplates`
- `ReplaceSignatures` — `replaceSignatures`
- `UpdateContentTemplate` — `updateContentTemplate`

## `Networks`

- `GetNetwork` — `getNetwork`
- `ListNetworks` — `listNetworks`

## `Connections`

- `CancelAccountConnection` — `cancelAccountConnection`
- `ConfirmAccountConnection` — `confirmAccountConnection`
- `GetAccountConnection` — `getAccountConnection`
- `StartAccountConnection` — `startAccountConnection`

## `Accounts`

- `DisconnectAccount` — `disconnectAccount`
- `GetAccount` — `getAccount`
- `ListAccounts` — `listAccounts`
- `VerifyAccount` — `verifyAccount`

## `Groups`

- `CreateGroup` — `createGroup`
- `DeleteGroup` — `deleteGroup`
- `GetGroup` — `getGroup`
- `ListGroups` — `listGroups`
- `ReplaceGroupAccounts` — `replaceGroupAccounts`
- `UpdateGroup` — `updateGroup`

## `Media`

- `DeleteMedia` — `deleteMedia`
- `GetMedia` — `getMedia`
- `GetMediaContent` — `getMediaContent`
- `GetSignedMediaContent` — `getSignedMediaContent`
- `ListMedia` — `listMedia`
- `UploadMedia` — `uploadMedia`

## `Posts`

- `CheckPostConstraints` — `checkPostConstraints`
- `CreatePostDraft` — `createPostDraft`
- `DeletePostDraft` — `deletePostDraft`
- `GetPost` — `getPost`
- `ListPosts` — `listPosts`
- `SchedulePost` — `schedulePost`
- `UnschedulePost` — `unschedulePost`
- `UpdatePostDraft` — `updatePostDraft`

## `Jobs`

- `DeletePostEverywhere` — `deletePostEverywhere`
- `GetPublicationJob` — `getPublicationJob`
- `ListPublicationJobs` — `listPublicationJobs`
- `PublishPost` — `publishPost`
- `RetryPostTargets` — `retryPostTargets`

## `Calendar`

- `ListCalendarEvents` — `listCalendarEvents`

## `Analytics`

- `GetAnalyticsAudience` — `getAnalyticsAudience`
- `GetAnalyticsNetworks` — `getAnalyticsNetworks`
- `GetAnalyticsSummary` — `getAnalyticsSummary`
- `GetAnalyticsTimeseries` — `getAnalyticsTimeseries`
- `ListAnalyticsPosts` — `listAnalyticsPosts`

## `Webhooks`

- `CreateWebhook` — `createWebhook`
- `DeleteWebhook` — `deleteWebhook`
- `GetWebhook` — `getWebhook`
- `GetWebhookDelivery` — `getWebhookDelivery`
- `ListWebhookDeliveries` — `listWebhookDeliveries`
- `ListWebhooks` — `listWebhooks`
- `RetryWebhookDelivery` — `retryWebhookDelivery`
- `RotateWebhookSecret` — `rotateWebhookSecret`
- `TestWebhook` — `testWebhook`
- `UpdateWebhook` — `updateWebhook`
