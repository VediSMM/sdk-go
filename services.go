package vedismm

import "context"

// SDK groups all user API operations into native domain services.
type SDK struct {
	Client         *Client
	System         *SystemService
	Auth           *AuthService
	Profile        *ProfileService
	Sessions       *SessionsService
	Audit          *AuditService
	PersonalTokens *PersonalTokensService
	Preferences    *PreferencesService
	Networks       *NetworksService
	Connections    *ConnectionsService
	Accounts       *AccountsService
	Groups         *GroupsService
	Media          *MediaService
	Posts          *PostsService
	Jobs           *JobsService
	Calendar       *CalendarService
	Analytics      *AnalyticsService
	Webhooks       *WebhooksService
}

// New creates an SDK facade and its secure client.
func New(options ...ClientOption) (*SDK, error) {
	client, err := NewClient(options...)
	if err != nil {
		return nil, err
	}
	return NewWithClient(client), nil
}

// NewWithClient creates the service facade around an existing client.
// It panics for a nil client because that is a programmer error.
func NewWithClient(client *Client) *SDK {
	if client == nil {
		panic("vedismm: nil client")
	}
	return &SDK{
		Client:         client,
		System:         &SystemService{client: client},
		Auth:           &AuthService{client: client},
		Profile:        &ProfileService{client: client},
		Sessions:       &SessionsService{client: client},
		Audit:          &AuditService{client: client},
		PersonalTokens: &PersonalTokensService{client: client},
		Preferences:    &PreferencesService{client: client},
		Networks:       &NetworksService{client: client},
		Connections:    &ConnectionsService{client: client},
		Accounts:       &AccountsService{client: client},
		Groups:         &GroupsService{client: client},
		Media:          &MediaService{client: client},
		Posts:          &PostsService{client: client},
		Jobs:           &JobsService{client: client},
		Calendar:       &CalendarService{client: client},
		Analytics:      &AnalyticsService{client: client},
		Webhooks:       &WebhooksService{client: client},
	}
}

// OperationOwnership returns a defensive copy of the service-to-operation mapping.
func OperationOwnership() map[string][]string {
	ownership := map[string][]string{
		"system":         {"getOpenApi", "ping"},
		"auth":           {"forgotPassword", "login", "logout", "logoutAll", "refresh", "register", "resendVerification", "resetPassword", "verifyEmail"},
		"profile":        {"changePassword", "deleteMe", "getMe", "updateMe"},
		"sessions":       {"getSession", "listSessions", "revokeSession"},
		"audit":          {"listAuditEvents"},
		"personalTokens": {"createPersonalToken", "getPersonalToken", "listPersonalTokens", "revokePersonalToken", "rotatePersonalToken", "updatePersonalToken"},
		"preferences":    {"createContentTemplate", "deleteContentTemplate", "getContentTemplate", "getSignatures", "listContentTemplates", "replaceSignatures", "updateContentTemplate"},
		"networks":       {"getNetwork", "listNetworks"},
		"connections":    {"cancelAccountConnection", "confirmAccountConnection", "getAccountConnection", "startAccountConnection"},
		"accounts":       {"disconnectAccount", "getAccount", "listAccounts", "verifyAccount"},
		"groups":         {"createGroup", "deleteGroup", "getGroup", "listGroups", "replaceGroupAccounts", "updateGroup"},
		"media":          {"deleteMedia", "getMedia", "getMediaContent", "getSignedMediaContent", "listMedia", "uploadMedia"},
		"posts":          {"checkPostConstraints", "createPostDraft", "deletePostDraft", "getPost", "listPosts", "schedulePost", "unschedulePost", "updatePostDraft"},
		"jobs":           {"deletePostEverywhere", "getPublicationJob", "listPublicationJobs", "publishPost", "retryPostTargets"},
		"calendar":       {"listCalendarEvents"},
		"analytics":      {"getAnalyticsAudience", "getAnalyticsNetworks", "getAnalyticsSummary", "getAnalyticsTimeseries", "listAnalyticsPosts"},
		"webhooks":       {"createWebhook", "deleteWebhook", "getWebhook", "getWebhookDelivery", "listWebhookDeliveries", "listWebhooks", "retryWebhookDelivery", "rotateWebhookSecret", "testWebhook", "updateWebhook"},
	}
	for service, operations := range ownership {
		ownership[service] = append([]string(nil), operations...)
	}
	return ownership
}

// SystemService exposes the system operation group.
type SystemService struct{ client *Client }

// GetOpenAPI calls the getOpenApi operation.
func (service *SystemService) GetOpenAPI(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "getOpenApi", options)
}

// Ping calls the ping operation.
func (service *SystemService) Ping(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "ping", options)
}

// AuthService exposes the auth operation group.
type AuthService struct{ client *Client }

// ForgotPassword calls the forgotPassword operation.
func (service *AuthService) ForgotPassword(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "forgotPassword", options)
}

// Login calls the login operation.
func (service *AuthService) Login(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "login", options)
}

// Logout calls the logout operation.
func (service *AuthService) Logout(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "logout", options)
}

// LogoutAll calls the logoutAll operation.
func (service *AuthService) LogoutAll(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "logoutAll", options)
}

// Refresh calls the refresh operation.
func (service *AuthService) Refresh(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "refresh", options)
}

// Register calls the register operation.
func (service *AuthService) Register(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "register", options)
}

// ResendVerification calls the resendVerification operation.
func (service *AuthService) ResendVerification(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "resendVerification", options)
}

// ResetPassword calls the resetPassword operation.
func (service *AuthService) ResetPassword(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "resetPassword", options)
}

// VerifyEmail calls the verifyEmail operation.
func (service *AuthService) VerifyEmail(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "verifyEmail", options)
}

// ProfileService exposes the profile operation group.
type ProfileService struct{ client *Client }

// ChangePassword calls the changePassword operation.
func (service *ProfileService) ChangePassword(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "changePassword", options)
}

// DeleteMe calls the deleteMe operation.
func (service *ProfileService) DeleteMe(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "deleteMe", options)
}

// GetMe calls the getMe operation.
func (service *ProfileService) GetMe(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "getMe", options)
}

// UpdateMe calls the updateMe operation.
func (service *ProfileService) UpdateMe(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "updateMe", options)
}

// SessionsService exposes the sessions operation group.
type SessionsService struct{ client *Client }

// GetSession calls the getSession operation.
func (service *SessionsService) GetSession(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "getSession", options)
}

// ListSessions calls the listSessions operation.
func (service *SessionsService) ListSessions(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "listSessions", options)
}

// RevokeSession calls the revokeSession operation.
func (service *SessionsService) RevokeSession(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "revokeSession", options)
}

// AuditService exposes the audit operation group.
type AuditService struct{ client *Client }

// ListAuditEvents calls the listAuditEvents operation.
func (service *AuditService) ListAuditEvents(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "listAuditEvents", options)
}

// PersonalTokensService exposes the personalTokens operation group.
type PersonalTokensService struct{ client *Client }

// CreatePersonalToken calls the createPersonalToken operation.
func (service *PersonalTokensService) CreatePersonalToken(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "createPersonalToken", options)
}

// GetPersonalToken calls the getPersonalToken operation.
func (service *PersonalTokensService) GetPersonalToken(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "getPersonalToken", options)
}

// ListPersonalTokens calls the listPersonalTokens operation.
func (service *PersonalTokensService) ListPersonalTokens(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "listPersonalTokens", options)
}

// RevokePersonalToken calls the revokePersonalToken operation.
func (service *PersonalTokensService) RevokePersonalToken(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "revokePersonalToken", options)
}

// RotatePersonalToken calls the rotatePersonalToken operation.
func (service *PersonalTokensService) RotatePersonalToken(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "rotatePersonalToken", options)
}

// UpdatePersonalToken calls the updatePersonalToken operation.
func (service *PersonalTokensService) UpdatePersonalToken(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "updatePersonalToken", options)
}

// PreferencesService exposes the preferences operation group.
type PreferencesService struct{ client *Client }

// CreateContentTemplate calls the createContentTemplate operation.
func (service *PreferencesService) CreateContentTemplate(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "createContentTemplate", options)
}

// DeleteContentTemplate calls the deleteContentTemplate operation.
func (service *PreferencesService) DeleteContentTemplate(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "deleteContentTemplate", options)
}

// GetContentTemplate calls the getContentTemplate operation.
func (service *PreferencesService) GetContentTemplate(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "getContentTemplate", options)
}

// GetSignatures calls the getSignatures operation.
func (service *PreferencesService) GetSignatures(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "getSignatures", options)
}

// ListContentTemplates calls the listContentTemplates operation.
func (service *PreferencesService) ListContentTemplates(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "listContentTemplates", options)
}

// ReplaceSignatures calls the replaceSignatures operation.
func (service *PreferencesService) ReplaceSignatures(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "replaceSignatures", options)
}

// UpdateContentTemplate calls the updateContentTemplate operation.
func (service *PreferencesService) UpdateContentTemplate(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "updateContentTemplate", options)
}

// NetworksService exposes the networks operation group.
type NetworksService struct{ client *Client }

// GetNetwork calls the getNetwork operation.
func (service *NetworksService) GetNetwork(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "getNetwork", options)
}

// ListNetworks calls the listNetworks operation.
func (service *NetworksService) ListNetworks(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "listNetworks", options)
}

// ConnectionsService exposes the connections operation group.
type ConnectionsService struct{ client *Client }

// CancelAccountConnection calls the cancelAccountConnection operation.
func (service *ConnectionsService) CancelAccountConnection(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "cancelAccountConnection", options)
}

// ConfirmAccountConnection calls the confirmAccountConnection operation.
func (service *ConnectionsService) ConfirmAccountConnection(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "confirmAccountConnection", options)
}

// GetAccountConnection calls the getAccountConnection operation.
func (service *ConnectionsService) GetAccountConnection(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "getAccountConnection", options)
}

// StartAccountConnection calls the startAccountConnection operation.
func (service *ConnectionsService) StartAccountConnection(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "startAccountConnection", options)
}

// AccountsService exposes the accounts operation group.
type AccountsService struct{ client *Client }

// DisconnectAccount calls the disconnectAccount operation.
func (service *AccountsService) DisconnectAccount(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "disconnectAccount", options)
}

// GetAccount calls the getAccount operation.
func (service *AccountsService) GetAccount(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "getAccount", options)
}

// ListAccounts calls the listAccounts operation.
func (service *AccountsService) ListAccounts(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "listAccounts", options)
}

// VerifyAccount calls the verifyAccount operation.
func (service *AccountsService) VerifyAccount(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "verifyAccount", options)
}

// GroupsService exposes the groups operation group.
type GroupsService struct{ client *Client }

// CreateGroup calls the createGroup operation.
func (service *GroupsService) CreateGroup(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "createGroup", options)
}

// DeleteGroup calls the deleteGroup operation.
func (service *GroupsService) DeleteGroup(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "deleteGroup", options)
}

// GetGroup calls the getGroup operation.
func (service *GroupsService) GetGroup(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "getGroup", options)
}

// ListGroups calls the listGroups operation.
func (service *GroupsService) ListGroups(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "listGroups", options)
}

// ReplaceGroupAccounts calls the replaceGroupAccounts operation.
func (service *GroupsService) ReplaceGroupAccounts(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "replaceGroupAccounts", options)
}

// UpdateGroup calls the updateGroup operation.
func (service *GroupsService) UpdateGroup(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "updateGroup", options)
}

// MediaService exposes the media operation group.
type MediaService struct{ client *Client }

// DeleteMedia calls the deleteMedia operation.
func (service *MediaService) DeleteMedia(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "deleteMedia", options)
}

// GetMedia calls the getMedia operation.
func (service *MediaService) GetMedia(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "getMedia", options)
}

// GetMediaContent calls the getMediaContent operation.
func (service *MediaService) GetMediaContent(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "getMediaContent", options)
}

// GetSignedMediaContent calls the getSignedMediaContent operation.
func (service *MediaService) GetSignedMediaContent(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "getSignedMediaContent", options)
}

// ListMedia calls the listMedia operation.
func (service *MediaService) ListMedia(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "listMedia", options)
}

// UploadMedia calls the uploadMedia operation.
func (service *MediaService) UploadMedia(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "uploadMedia", options)
}

// PostsService exposes the posts operation group.
type PostsService struct{ client *Client }

// CheckPostConstraints calls the checkPostConstraints operation.
func (service *PostsService) CheckPostConstraints(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "checkPostConstraints", options)
}

// CreatePostDraft calls the createPostDraft operation.
func (service *PostsService) CreatePostDraft(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "createPostDraft", options)
}

// DeletePostDraft calls the deletePostDraft operation.
func (service *PostsService) DeletePostDraft(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "deletePostDraft", options)
}

// GetPost calls the getPost operation.
func (service *PostsService) GetPost(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "getPost", options)
}

// ListPosts calls the listPosts operation.
func (service *PostsService) ListPosts(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "listPosts", options)
}

// SchedulePost calls the schedulePost operation.
func (service *PostsService) SchedulePost(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "schedulePost", options)
}

// UnschedulePost calls the unschedulePost operation.
func (service *PostsService) UnschedulePost(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "unschedulePost", options)
}

// UpdatePostDraft calls the updatePostDraft operation.
func (service *PostsService) UpdatePostDraft(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "updatePostDraft", options)
}

// JobsService exposes the jobs operation group.
type JobsService struct{ client *Client }

// DeletePostEverywhere calls the deletePostEverywhere operation.
func (service *JobsService) DeletePostEverywhere(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "deletePostEverywhere", options)
}

// GetPublicationJob calls the getPublicationJob operation.
func (service *JobsService) GetPublicationJob(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "getPublicationJob", options)
}

// ListPublicationJobs calls the listPublicationJobs operation.
func (service *JobsService) ListPublicationJobs(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "listPublicationJobs", options)
}

// PublishPost calls the publishPost operation.
func (service *JobsService) PublishPost(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "publishPost", options)
}

// RetryPostTargets calls the retryPostTargets operation.
func (service *JobsService) RetryPostTargets(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "retryPostTargets", options)
}

// CalendarService exposes the calendar operation group.
type CalendarService struct{ client *Client }

// ListCalendarEvents calls the listCalendarEvents operation.
func (service *CalendarService) ListCalendarEvents(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "listCalendarEvents", options)
}

// AnalyticsService exposes the analytics operation group.
type AnalyticsService struct{ client *Client }

// GetAnalyticsAudience calls the getAnalyticsAudience operation.
func (service *AnalyticsService) GetAnalyticsAudience(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "getAnalyticsAudience", options)
}

// GetAnalyticsNetworks calls the getAnalyticsNetworks operation.
func (service *AnalyticsService) GetAnalyticsNetworks(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "getAnalyticsNetworks", options)
}

// GetAnalyticsSummary calls the getAnalyticsSummary operation.
func (service *AnalyticsService) GetAnalyticsSummary(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "getAnalyticsSummary", options)
}

// GetAnalyticsTimeseries calls the getAnalyticsTimeseries operation.
func (service *AnalyticsService) GetAnalyticsTimeseries(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "getAnalyticsTimeseries", options)
}

// ListAnalyticsPosts calls the listAnalyticsPosts operation.
func (service *AnalyticsService) ListAnalyticsPosts(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "listAnalyticsPosts", options)
}

// WebhooksService exposes the webhooks operation group.
type WebhooksService struct{ client *Client }

// CreateWebhook calls the createWebhook operation.
func (service *WebhooksService) CreateWebhook(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "createWebhook", options)
}

// DeleteWebhook calls the deleteWebhook operation.
func (service *WebhooksService) DeleteWebhook(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "deleteWebhook", options)
}

// GetWebhook calls the getWebhook operation.
func (service *WebhooksService) GetWebhook(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "getWebhook", options)
}

// GetWebhookDelivery calls the getWebhookDelivery operation.
func (service *WebhooksService) GetWebhookDelivery(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "getWebhookDelivery", options)
}

// ListWebhookDeliveries calls the listWebhookDeliveries operation.
func (service *WebhooksService) ListWebhookDeliveries(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "listWebhookDeliveries", options)
}

// ListWebhooks calls the listWebhooks operation.
func (service *WebhooksService) ListWebhooks(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "listWebhooks", options)
}

// RetryWebhookDelivery calls the retryWebhookDelivery operation.
func (service *WebhooksService) RetryWebhookDelivery(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "retryWebhookDelivery", options)
}

// RotateWebhookSecret calls the rotateWebhookSecret operation.
func (service *WebhooksService) RotateWebhookSecret(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "rotateWebhookSecret", options)
}

// TestWebhook calls the testWebhook operation.
func (service *WebhooksService) TestWebhook(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "testWebhook", options)
}

// UpdateWebhook calls the updateWebhook operation.
func (service *WebhooksService) UpdateWebhook(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "updateWebhook", options)
}
