# Go SDK API reference

The facade exposes exactly the 126 user API v1 operations below. Administrative operations are intentionally absent.

Existing generic service methods have the signature `(context.Context, vedismm.CallOptions) (*vedismm.Response, error)`. The focused tracking signatures use typed filters/results and variadic `vedismm.CallOption` values.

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

## `Agency`

- `ListAgencyClients` — `listAgencyClients`
- `InviteAgencyClient` — `inviteAgencyClient`
- `RevokeAgencyClient` — `revokeAgencyClient`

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

- `CheckCommentAttachmentCapabilities` — `checkCommentAttachmentCapabilities`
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

- `RecoverPostTarget` — `recoverPostTarget`
- `DeletePostEverywhere` — `deletePostEverywhere`
- `GetPublicationJob` — `getPublicationJob`
- `ListPublicationJobs` — `listPublicationJobs`
- `PublishPost` — `publishPost`
- `RetryPostTargets` — `retryPostTargets`

## `Calendar`

- `CommitCalendarImport` — `commitCalendarImport`
- `UpdateRssSource` — `updateRssSource`
- `PreviewRssSource` — `previewRssSource`
- `PauseRssSource` — `pauseRssSource`
- `ListRssSources` — `listRssSources`
- `GetRssSource` — `getRssSource`
- `DeleteRssSource` — `deleteRssSource`
- `CreateRssSource` — `createRssSource`
- `GetCalendarReadiness` — `getCalendarReadiness`
- `PreviewCalendarImport` — `previewCalendarImport`
- `ListCalendarEvents` — `listCalendarEvents`

## `Analytics`

- `GetAnalyticsAudience` — `getAnalyticsAudience`
- `GetAnalyticsAudienceReport` — `getAnalyticsAudienceReport`
- `GetAnalyticsNetworks` — `getAnalyticsNetworks`
- `GetAnalyticsSummary` — `getAnalyticsSummary`
- `GetAnalyticsTimeseries` — `getAnalyticsTimeseries`
- `ListAnalyticsPosts` — `listAnalyticsPosts`
- `ListAnalyticsVkPosts` — `listAnalyticsVkPosts`

## `Mobile`

- `GetMobileActivity` — `getMobileActivity`
- `GetMobileAudience` — `getMobileAudience`
- `GetMobileThread` — `getMobileThread`
- `ListMobileComments` — `listMobileComments`
- `RespondMobileThread` — `respondMobileThread`

## `TrackingLinks`

- `Create` — `createTrackingLink`
- `List` / `Iterate` — `listTrackingLinks`
- `Get` — `getTrackingLink`
- `Disable` — `disableTrackingLink`
- `Archive` — `archiveTrackingLink`

No update method is exposed: destination URLs are immutable.

## `TrackingAnalytics`

- `Summary` — `getTrackingAnalyticsSummary`
- `Timeseries` — `getTrackingAnalyticsTimeseries`
- `Links` / `IterateLinks` — `listTrackingAnalyticsLinks`
- `Posts` / `IteratePosts` — `listTrackingAnalyticsPosts`
- `Sources` / `IterateSources` — `listTrackingAnalyticsSources`
- `Geo` — `getTrackingAnalyticsGeo`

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

## `Projects`

- `ArchiveProject` — `archiveProject`
- `AttachProjectAsset` — `attachProjectAsset`
- `CreateProject` — `createProject`
- `GetProject` — `getProject`
- `ListProjects` — `listProjects`
- `UpdateProject` — `updateProject`

## `PluginPublications`

- `CreatePluginPublicationDraft` — `createPluginPublicationDraft`
- `PreflightPluginPublication` — `preflightPluginPublication`
- `PublishPluginPublication` — `publishPluginPublication`
- `SchedulePluginPublication` — `schedulePluginPublication`
