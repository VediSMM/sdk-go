package vedismm

import (
	"context"
	"net/url"
	"strconv"
)

// SDK groups all user API operations into native domain services.
type SDK struct {
	Client             *Client
	System             *SystemService
	Auth               *AuthService
	Profile            *ProfileService
	Sessions           *SessionsService
	Agency             *AgencyService
	Audit              *AuditService
	PersonalTokens     *PersonalTokensService
	Preferences        *PreferencesService
	Networks           *NetworksService
	Connections        *ConnectionsService
	Accounts           *AccountsService
	Groups             *GroupsService
	Media              *MediaService
	Posts              *PostsService
	Jobs               *JobsService
	Calendar           *CalendarService
	Projects           *ProjectsService
	PluginPublications *PluginPublicationsService
	Analytics          *AnalyticsService
	Mobile             *MobileService
	TrackingLinks      *TrackingLinksService
	TrackingAnalytics  *TrackingAnalyticsService
	Webhooks           *WebhooksService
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
		Client:             client,
		System:             &SystemService{client: client},
		Auth:               &AuthService{client: client},
		Profile:            &ProfileService{client: client},
		Sessions:           &SessionsService{client: client},
		Agency:             &AgencyService{client: client},
		Audit:              &AuditService{client: client},
		PersonalTokens:     &PersonalTokensService{client: client},
		Preferences:        &PreferencesService{client: client},
		Networks:           &NetworksService{client: client},
		Connections:        &ConnectionsService{client: client},
		Accounts:           &AccountsService{client: client},
		Groups:             &GroupsService{client: client},
		Media:              &MediaService{client: client},
		Posts:              &PostsService{client: client},
		Jobs:               &JobsService{client: client},
		Calendar:           &CalendarService{client: client},
		Projects:           &ProjectsService{client: client},
		PluginPublications: &PluginPublicationsService{client: client},
		Analytics:          &AnalyticsService{client: client},
		Mobile:             &MobileService{client: client},
		TrackingLinks:      &TrackingLinksService{client: client},
		TrackingAnalytics:  &TrackingAnalyticsService{client: client},
		Webhooks:           &WebhooksService{client: client},
	}
}

// OperationOwnership returns a defensive copy of the service-to-operation mapping.
func OperationOwnership() map[string][]string {
	ownership := map[string][]string{
		"system":             {"getOpenApi", "ping"},
		"auth":               {"forgotPassword", "login", "logout", "logoutAll", "refresh", "register", "resendVerification", "resetPassword", "verifyEmail"},
		"profile":            {"changePassword", "deleteMe", "getMe", "updateMe"},
		"sessions":           {"getSession", "listSessions", "revokeSession"},
		"agency":             {"listAgencyClients", "inviteAgencyClient", "revokeAgencyClient"},
		"audit":              {"listAuditEvents"},
		"personalTokens":     {"createPersonalToken", "getPersonalToken", "listPersonalTokens", "revokePersonalToken", "rotatePersonalToken", "updatePersonalToken"},
		"preferences":        {"createContentTemplate", "deleteContentTemplate", "getContentTemplate", "getSignatures", "listContentTemplates", "replaceSignatures", "updateContentTemplate"},
		"networks":           {"getNetwork", "listNetworks"},
		"connections":        {"cancelAccountConnection", "confirmAccountConnection", "getAccountConnection", "startAccountConnection"},
		"accounts":           {"checkCommentAttachmentCapabilities", "disconnectAccount", "getAccount", "listAccounts", "verifyAccount"},
		"groups":             {"createGroup", "deleteGroup", "getGroup", "listGroups", "replaceGroupAccounts", "updateGroup"},
		"media":              {"deleteMedia", "getMedia", "getMediaContent", "getSignedMediaContent", "listMedia", "uploadMedia"},
		"posts":              {"checkPostConstraints", "createPostDraft", "deletePostDraft", "getPost", "listPosts", "schedulePost", "unschedulePost", "updatePostDraft"},
		"jobs":               {"deletePostEverywhere", "getPublicationJob", "listPublicationJobs", "publishPost", "recoverPostTarget", "retryPostTargets"},
		"calendar":           {"listCalendarEvents", "commitCalendarImport", "updateRssSource", "previewRssSource", "pauseRssSource", "listRssSources", "getRssSource", "deleteRssSource", "createRssSource", "getCalendarReadiness", "previewCalendarImport"},
		"projects":           {"archiveProject", "attachProjectAsset", "createProject", "getProject", "listProjects", "updateProject"},
		"pluginPublications": {"createPluginPublicationDraft", "preflightPluginPublication", "publishPluginPublication", "schedulePluginPublication"},
		"analytics":          {"getAnalyticsAudience", "getAnalyticsAudienceReport", "getAnalyticsNetworks", "getAnalyticsSummary", "getAnalyticsTimeseries", "listAnalyticsPosts", "listAnalyticsVkPosts"},
		"mobile":             {"getMobileActivity", "getMobileAudience", "getMobileThread", "listMobileComments", "respondMobileThread"},
		"trackingLinks":      {"archiveTrackingLink", "createTrackingLink", "disableTrackingLink", "getTrackingLink", "listTrackingLinks"},
		"trackingAnalytics":  {"getTrackingAnalyticsGeo", "getTrackingAnalyticsSummary", "getTrackingAnalyticsTimeseries", "listTrackingAnalyticsLinks", "listTrackingAnalyticsPosts", "listTrackingAnalyticsSources"},
		"webhooks":           {"createWebhook", "deleteWebhook", "getWebhook", "getWebhookDelivery", "listWebhookDeliveries", "listWebhooks", "retryWebhookDelivery", "rotateWebhookSecret", "testWebhook", "updateWebhook"},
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

// AgencyService manages client links and invitations for the authenticated agency.
type AgencyService struct{ client *Client }

// ListAgencyClients calls the canonical listAgencyClients operation.
func (service *AgencyService) ListAgencyClients(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "listAgencyClients", options)
}

// InviteAgencyClient calls the canonical inviteAgencyClient operation.
func (service *AgencyService) InviteAgencyClient(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "inviteAgencyClient", options)
}

// RevokeAgencyClient calls the canonical revokeAgencyClient operation.
func (service *AgencyService) RevokeAgencyClient(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "revokeAgencyClient", options)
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

// CheckCommentAttachmentCapabilities calls the provider capability operation.
func (service *AccountsService) CheckCommentAttachmentCapabilities(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "checkCommentAttachmentCapabilities", options)
}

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

// GetAnalyticsAudienceReport calls the getAnalyticsAudienceReport operation.
func (service *AnalyticsService) GetAnalyticsAudienceReport(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "getAnalyticsAudienceReport", options)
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

// ListAnalyticsVkPosts calls the listAnalyticsVkPosts operation.
func (service *AnalyticsService) ListAnalyticsVkPosts(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "listAnalyticsVkPosts", options)
}

// MobileService exposes mobile activity and comments.
type MobileService struct{ client *Client }

// GetMobileActivity calls the getMobileActivity operation.
func (service *MobileService) GetMobileActivity(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "getMobileActivity", options)
}

// GetMobileAudience calls the getMobileAudience operation.
func (service *MobileService) GetMobileAudience(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "getMobileAudience", options)
}

// GetMobileThread calls the getMobileThread operation.
func (service *MobileService) GetMobileThread(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "getMobileThread", options)
}

// ListMobileComments calls the listMobileComments operation.
func (service *MobileService) ListMobileComments(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "listMobileComments", options)
}

// RespondMobileThread calls the respondMobileThread operation.
func (service *MobileService) RespondMobileThread(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "respondMobileThread", options)
}

// TrackingLinksService exposes immutable tracking-link lifecycle operations.
type TrackingLinksService struct{ client *Client }

// Create creates one immutable tracking link. The destination string is passed unchanged.
func (service *TrackingLinksService) Create(ctx context.Context, input CreateTrackingLinkInput, functionalOptions ...CallOption) (*Result[TrackingLinkResponse], error) {
	options, err := applyCallOptions(functionalOptions)
	if err != nil {
		return nil, err
	}
	if err := requireLifecycleHeader(options, "Idempotency-Key"); err != nil {
		return nil, err
	}
	options.Body = input
	return callTyped[TrackingLinkResponse](service.client, ctx, "createTrackingLink", options)
}

// List returns one server-cursor page of non-archived tracking links.
func (service *TrackingLinksService) List(ctx context.Context, filter TrackingLinkListFilter, functionalOptions ...CallOption) (*Result[TrackingLinkListResponse], error) {
	options, err := applyCallOptions(functionalOptions)
	if err != nil {
		return nil, err
	}
	if err := rejectReservedQuery(options.Query, "cursor", "limit"); err != nil {
		return nil, err
	}
	options.Query = mergeTrackingLinkListFilter(options.Query, filter, filter.Cursor)
	return callTyped[TrackingLinkListResponse](service.client, ctx, "listTrackingLinks", options)
}

// Iterate lazily follows opaque server cursors without starting goroutines.
func (service *TrackingLinksService) Iterate(filter TrackingLinkListFilter, functionalOptions ...CallOption) *Pager[TrackingLink] {
	options, optionsErr := applyCallOptions(functionalOptions)
	if optionsErr == nil {
		optionsErr = rejectReservedQuery(options.Query, "cursor", "limit")
	}
	return NewPager(func(ctx context.Context, cursor *string) (Page[TrackingLink], error) {
		if optionsErr != nil {
			return Page[TrackingLink]{}, optionsErr
		}
		pageOptions := cloneCallOptions(options)
		pageOptions.Query = mergeTrackingLinkListFilter(pageOptions.Query, filter, cursor)
		result, err := callTyped[TrackingLinkListResponse](service.client, ctx, "listTrackingLinks", pageOptions)
		if err != nil {
			return Page[TrackingLink]{}, err
		}
		return Page[TrackingLink]{Data: result.Data.Data, NextCursor: result.Data.Meta.NextCursor}, nil
	}, filter.Cursor)
}

// Get returns one tenant-scoped tracking link, including archived links.
func (service *TrackingLinksService) Get(ctx context.Context, id int64, functionalOptions ...CallOption) (*Result[TrackingLinkResponse], error) {
	options, err := applyCallOptions(functionalOptions)
	if err != nil {
		return nil, err
	}
	options.Path = mergePath(options.Path, "id", strconv.FormatInt(id, 10))
	return callTyped[TrackingLinkResponse](service.client, ctx, "getTrackingLink", options)
}

// Disable performs the one-way disable transition.
func (service *TrackingLinksService) Disable(ctx context.Context, id int64, functionalOptions ...CallOption) (*Result[TrackingLinkResponse], error) {
	options, err := applyCallOptions(functionalOptions)
	if err != nil {
		return nil, err
	}
	if err := requireLifecycleHeader(options, "If-Match"); err != nil {
		return nil, err
	}
	options.Path = mergePath(options.Path, "id", strconv.FormatInt(id, 10))
	return callTyped[TrackingLinkResponse](service.client, ctx, "disableTrackingLink", options)
}

// Archive hides a link from lists while leaving its existing redirect active.
func (service *TrackingLinksService) Archive(ctx context.Context, id int64, functionalOptions ...CallOption) (*Result[TrackingLinkResponse], error) {
	options, err := applyCallOptions(functionalOptions)
	if err != nil {
		return nil, err
	}
	if err := requireLifecycleHeader(options, "If-Match"); err != nil {
		return nil, err
	}
	options.Path = mergePath(options.Path, "id", strconv.FormatInt(id, 10))
	return callTyped[TrackingLinkResponse](service.client, ctx, "archiveTrackingLink", options)
}

// TrackingAnalyticsService exposes privacy-safe aggregate analytics.
type TrackingAnalyticsService struct{ client *Client }

// Summary returns aggregate click counters for the selected range.
func (service *TrackingAnalyticsService) Summary(ctx context.Context, filter TrackingAnalyticsFilter, functionalOptions ...CallOption) (*Result[TrackingAnalyticsSummaryResponse], error) {
	return callTrackingAnalytics[TrackingAnalyticsSummaryResponse](service, ctx, "getTrackingAnalyticsSummary", filter, functionalOptions)
}

// Timeseries returns ordered UTC-day aggregate rows.
func (service *TrackingAnalyticsService) Timeseries(ctx context.Context, filter TrackingAnalyticsFilter, functionalOptions ...CallOption) (*Result[TrackingAnalyticsTimeseriesResponse], error) {
	return callTrackingAnalytics[TrackingAnalyticsTimeseriesResponse](service, ctx, "getTrackingAnalyticsTimeseries", filter, functionalOptions)
}

// Links returns one filter-bound page grouped by link identity.
func (service *TrackingAnalyticsService) Links(ctx context.Context, filter TrackingAnalyticsListFilter, functionalOptions ...CallOption) (*Result[TrackingAnalyticsLinkListResponse], error) {
	return callTrackingAnalyticsPage[TrackingAnalyticsLinkListResponse](service, ctx, "listTrackingAnalyticsLinks", filter, functionalOptions)
}

// Posts returns one filter-bound page grouped by post target.
func (service *TrackingAnalyticsService) Posts(ctx context.Context, filter TrackingAnalyticsListFilter, functionalOptions ...CallOption) (*Result[TrackingAnalyticsPostListResponse], error) {
	return callTrackingAnalyticsPage[TrackingAnalyticsPostListResponse](service, ctx, "listTrackingAnalyticsPosts", filter, functionalOptions)
}

// Sources returns one filter-bound page of coarse attribution sources.
func (service *TrackingAnalyticsService) Sources(ctx context.Context, filter TrackingAnalyticsListFilter, functionalOptions ...CallOption) (*Result[TrackingAnalyticsSourceListResponse], error) {
	return callTrackingAnalyticsPage[TrackingAnalyticsSourceListResponse](service, ctx, "listTrackingAnalyticsSources", filter, functionalOptions)
}

// Geo returns coarse countries and privacy-thresholded GeoJSON city features.
func (service *TrackingAnalyticsService) Geo(ctx context.Context, filter TrackingAnalyticsFilter, functionalOptions ...CallOption) (*Result[TrackingAnalyticsGeoResponse], error) {
	return callTrackingAnalytics[TrackingAnalyticsGeoResponse](service, ctx, "getTrackingAnalyticsGeo", filter, functionalOptions)
}

// IterateLinks lazily follows link analytics cursors.
func (service *TrackingAnalyticsService) IterateLinks(filter TrackingAnalyticsListFilter, functionalOptions ...CallOption) *Pager[TrackingAnalyticsLinkRow] {
	return trackingAnalyticsPager(service, "listTrackingAnalyticsLinks", filter, functionalOptions, func(response TrackingAnalyticsLinkListResponse) ([]TrackingAnalyticsLinkRow, *string) {
		return response.Data, response.Meta.NextCursor
	})
}

// IteratePosts lazily follows post analytics cursors.
func (service *TrackingAnalyticsService) IteratePosts(filter TrackingAnalyticsListFilter, functionalOptions ...CallOption) *Pager[TrackingAnalyticsPostRow] {
	return trackingAnalyticsPager(service, "listTrackingAnalyticsPosts", filter, functionalOptions, func(response TrackingAnalyticsPostListResponse) ([]TrackingAnalyticsPostRow, *string) {
		return response.Data, response.Meta.NextCursor
	})
}

// IterateSources lazily follows source analytics cursors.
func (service *TrackingAnalyticsService) IterateSources(filter TrackingAnalyticsListFilter, functionalOptions ...CallOption) *Pager[TrackingAnalyticsSourceRow] {
	return trackingAnalyticsPager(service, "listTrackingAnalyticsSources", filter, functionalOptions, func(response TrackingAnalyticsSourceListResponse) ([]TrackingAnalyticsSourceRow, *string) {
		return response.Data, response.Meta.NextCursor
	})
}

func callTrackingAnalytics[T any](service *TrackingAnalyticsService, ctx context.Context, operationID string, filter TrackingAnalyticsFilter, functionalOptions []CallOption) (*Result[T], error) {
	if err := validateTrackingNetwork(filter.Network); err != nil {
		return nil, err
	}
	options, err := applyCallOptions(functionalOptions)
	if err != nil {
		return nil, err
	}
	if err := rejectReservedQuery(options.Query, "from", "to", "link_id", "post_id", "network"); err != nil {
		return nil, err
	}
	options.Query = mergeTrackingFilter(options.Query, filter)
	return callTyped[T](service.client, ctx, operationID, options)
}

func callTrackingAnalyticsPage[T any](service *TrackingAnalyticsService, ctx context.Context, operationID string, filter TrackingAnalyticsListFilter, functionalOptions []CallOption) (*Result[T], error) {
	if err := validateTrackingNetwork(filter.Network); err != nil {
		return nil, err
	}
	options, err := applyCallOptions(functionalOptions)
	if err != nil {
		return nil, err
	}
	if err := rejectReservedQuery(options.Query, "from", "to", "link_id", "post_id", "network", "cursor", "limit"); err != nil {
		return nil, err
	}
	options.Query = mergeTrackingAnalyticsListFilter(options.Query, filter, filter.Cursor)
	return callTyped[T](service.client, ctx, operationID, options)
}

func trackingAnalyticsPager[T any, R any](service *TrackingAnalyticsService, operationID string, filter TrackingAnalyticsListFilter, functionalOptions []CallOption, unpack func(R) ([]T, *string)) *Pager[T] {
	options, optionsErr := applyCallOptions(functionalOptions)
	if optionsErr == nil {
		optionsErr = validateTrackingNetwork(filter.Network)
	}
	if optionsErr == nil {
		optionsErr = rejectReservedQuery(options.Query, "from", "to", "link_id", "post_id", "network", "cursor", "limit")
	}
	return NewPager(func(ctx context.Context, cursor *string) (Page[T], error) {
		if optionsErr != nil {
			return Page[T]{}, optionsErr
		}
		pageOptions := cloneCallOptions(options)
		pageOptions.Query = mergeTrackingAnalyticsListFilter(pageOptions.Query, filter, cursor)
		result, err := callTyped[R](service.client, ctx, operationID, pageOptions)
		if err != nil {
			return Page[T]{}, err
		}
		data, next := unpack(result.Data)
		return Page[T]{Data: data, NextCursor: next}, nil
	}, filter.Cursor)
}

func mergePath(path map[string]string, name string, value string) map[string]string {
	result := make(map[string]string, len(path)+1)
	for key, item := range path {
		result[key] = item
	}
	result[name] = value
	return result
}

func mergeTrackingFilter(query url.Values, filter TrackingAnalyticsFilter) url.Values {
	result := cloneURLValues(query)
	result.Set("from", filter.From)
	result.Set("to", filter.To)
	if filter.LinkID != nil {
		result.Set("link_id", strconv.FormatInt(*filter.LinkID, 10))
	}
	if filter.PostID != nil {
		result.Set("post_id", strconv.FormatInt(*filter.PostID, 10))
	}
	if filter.Network != nil {
		result.Set("network", string(*filter.Network))
	}
	return result
}

func mergeTrackingLinkListFilter(query url.Values, filter TrackingLinkListFilter, cursor *string) url.Values {
	result := cloneURLValues(query)
	if cursor != nil {
		result.Set("cursor", *cursor)
	} else {
		result.Del("cursor")
	}
	if filter.Limit != nil {
		result.Set("limit", strconv.Itoa(*filter.Limit))
	}
	return result
}

func mergeTrackingAnalyticsListFilter(query url.Values, filter TrackingAnalyticsListFilter, cursor *string) url.Values {
	result := mergeTrackingFilter(query, filter.TrackingAnalyticsFilter)
	if cursor != nil {
		result.Set("cursor", *cursor)
	} else {
		result.Del("cursor")
	}
	if filter.Limit != nil {
		result.Set("limit", strconv.Itoa(*filter.Limit))
	}
	return result
}

func validateTrackingNetwork(network *TrackingNetwork) error {
	if network == nil {
		return nil
	}
	switch *network {
	case TrackingNetworkVK, TrackingNetworkOK, TrackingNetworkTelegram, TrackingNetworkInstagram,
		TrackingNetworkFacebook, TrackingNetworkX, TrackingNetworkTumblr, TrackingNetworkDzen,
		TrackingNetworkPinterest, TrackingNetworkLinkedIn, TrackingNetworkMastodon,
		TrackingNetworkBluesky, TrackingNetworkDiscord, TrackingNetworkThreads,
		TrackingNetworkReddit, TrackingNetworkMax, TrackingNetworkYouTube,
		TrackingNetworkRutube, TrackingNetworkTikTok:
		return nil
	default:
		return &ConfigurationError{Message: "unknown tracking network: " + string(*network)}
	}
}

func rejectReservedQuery(query url.Values, names ...string) error {
	for _, name := range names {
		if _, exists := query[name]; exists {
			return &ConfigurationError{Message: "focused service call options must not set reserved query parameter: " + name}
		}
	}
	return nil
}

func requireLifecycleHeader(options CallOptions, name string) error {
	headers, err := prepareHeaders(options, "")
	if err != nil {
		return err
	}
	value := headers.Get(name)
	if value == "" {
		return &ConfigurationError{Message: name + " is required for this tracking-link operation"}
	}
	if name == "Idempotency-Key" {
		return validateIdempotencyKey(value)
	}
	return validateHeaderValue(name, value)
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

// CommitCalendarImport calls the commitCalendarImport operation.
func (service *CalendarService) CommitCalendarImport(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "commitCalendarImport", options)
}

// GetCalendarReadiness calls the getCalendarReadiness operation.
func (service *CalendarService) GetCalendarReadiness(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "getCalendarReadiness", options)
}

// PreviewCalendarImport calls the previewCalendarImport operation.
func (service *CalendarService) PreviewCalendarImport(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "previewCalendarImport", options)
}

// RecoverPostTarget calls the recoverPostTarget operation.
func (service *JobsService) RecoverPostTarget(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "recoverPostTarget", options)
}

// ProjectsService exposes the projects operation group.
type ProjectsService struct{ client *Client }

// ArchiveProject calls the archiveProject operation.
func (service *ProjectsService) ArchiveProject(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "archiveProject", options)
}

// AttachProjectAsset calls the attachProjectAsset operation.
func (service *ProjectsService) AttachProjectAsset(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "attachProjectAsset", options)
}

// CreateProject calls the createProject operation.
func (service *ProjectsService) CreateProject(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "createProject", options)
}

// GetProject calls the getProject operation.
func (service *ProjectsService) GetProject(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "getProject", options)
}

// ListProjects calls the listProjects operation.
func (service *ProjectsService) ListProjects(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "listProjects", options)
}

// UpdateProject calls the updateProject operation.
func (service *ProjectsService) UpdateProject(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "updateProject", options)
}

// PluginPublicationsService exposes the plugin publications operation group.
type PluginPublicationsService struct{ client *Client }

// CreatePluginPublicationDraft calls the createPluginPublicationDraft operation.
func (service *PluginPublicationsService) CreatePluginPublicationDraft(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "createPluginPublicationDraft", options)
}

// PreflightPluginPublication calls the preflightPluginPublication operation.
func (service *PluginPublicationsService) PreflightPluginPublication(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "preflightPluginPublication", options)
}

// PublishPluginPublication calls the publishPluginPublication operation.
func (service *PluginPublicationsService) PublishPluginPublication(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "publishPluginPublication", options)
}

// SchedulePluginPublication calls the schedulePluginPublication operation.
func (service *PluginPublicationsService) SchedulePluginPublication(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "schedulePluginPublication", options)
}

// CreateRssSource calls the createRssSource operation.
func (service *CalendarService) CreateRssSource(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "createRssSource", options)
}

// DeleteRssSource calls the deleteRssSource operation.
func (service *CalendarService) DeleteRssSource(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "deleteRssSource", options)
}

// GetRssSource calls the getRssSource operation.
func (service *CalendarService) GetRssSource(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "getRssSource", options)
}

// ListRssSources calls the listRssSources operation.
func (service *CalendarService) ListRssSources(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "listRssSources", options)
}

// PauseRssSource calls the pauseRssSource operation.
func (service *CalendarService) PauseRssSource(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "pauseRssSource", options)
}

// PreviewRssSource calls the previewRssSource operation.
func (service *CalendarService) PreviewRssSource(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "previewRssSource", options)
}

// UpdateRssSource calls the updateRssSource operation.
func (service *CalendarService) UpdateRssSource(ctx context.Context, options CallOptions) (*Response, error) {
	return service.client.Call(ctx, "updateRssSource", options)
}
