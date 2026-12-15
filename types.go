package vedismm

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"time"
)

// CallOptions customizes one API call. Path and query values are encoded by the SDK.
type CallOptions struct {
	Path           map[string]string
	Query          url.Values
	Body           any
	RawBody        io.Reader
	BodyFactory    func() (io.ReadCloser, error)
	ContentType    string
	Headers        http.Header
	IdempotencyKey string
	IfMatch        string
	Timeout        time.Duration
	Sink           io.Writer
}

// CallOption customizes one focused service call.
type CallOption func(*CallOptions) error

// WithCallOptions starts a focused service call from a defensive copy of value.
func WithCallOptions(value CallOptions) CallOption {
	return func(options *CallOptions) error {
		*options = cloneCallOptions(value)
		return nil
	}
}

// WithIdempotencyKey attaches a stable key to an idempotent mutation.
func WithIdempotencyKey(value string) CallOption {
	return func(options *CallOptions) error {
		options.IdempotencyKey = value
		return nil
	}
}

// WithIfMatch attaches a strong entity tag to a conditional mutation.
func WithIfMatch(value string) CallOption {
	return func(options *CallOptions) error {
		options.IfMatch = value
		return nil
	}
}

// Result contains typed JSON plus transport metadata.
type Result[T any] struct {
	Data       T
	StatusCode int
	Headers    http.Header
	RequestID  string
	ETag       string
}

// Response contains transport metadata and decoded JSON, []byte, or nil data.
type Response struct {
	StatusCode int
	Headers    http.Header
	Data       any
	RequestID  string
	ETag       string
}

// TokenProvider returns the credential for the current request.
type TokenProvider func(context.Context) (string, error)

// VKPhotoLayout selects how VK displays 2–10 photos in a regular community post.
// Set vk_photo_layout at the top level. Omit it from a patch to keep the saved layout.
type VKPhotoLayout string

const (
	// VKPhotoLayoutCarousel is the default for new posts.
	VKPhotoLayoutCarousel VKPhotoLayout = "carousel"
	// VKPhotoLayoutGrid displays the photos in a grid.
	VKPhotoLayoutGrid VKPhotoLayout = "grid"
)

// TrackingSettings configures server-side per-target link processing for posts.
type TrackingSettings struct {
	ShortenLinks bool `json:"shorten_links"`
	AddSource    bool `json:"add_source"`
}

// PostTrackingRequestOptions nests tracking settings under a post request's options field.
type PostTrackingRequestOptions struct {
	Tracking TrackingSettings `json:"tracking"`
}

// CreateTrackingLinkInput requests one immutable destination URL.
type CreateTrackingLinkInput struct {
	DestinationURL string `json:"destination_url"`
}

// TrackingLink is one immutable short-link resource.
type TrackingLink struct {
	ID             int64   `json:"id"`
	Code           string  `json:"code"`
	ShortURL       string  `json:"short_url"`
	DestinationURL string  `json:"destination_url"`
	Version        int64   `json:"version"`
	DisabledAt     *string `json:"disabled_at"`
	ArchivedAt     *string `json:"archived_at"`
	CreatedAt      *string `json:"created_at"`
	UpdatedAt      *string `json:"updated_at"`
}

// TrackingLinkResponse is the canonical single-link envelope.
type TrackingLinkResponse struct {
	Data TrackingLink `json:"data"`
}

// CursorMeta describes an opaque server-cursor page.
type CursorMeta struct {
	NextCursor *string `json:"next_cursor"`
	HasMore    bool    `json:"has_more"`
	Limit      int     `json:"limit"`
}

// TrackingLinkListResponse is the canonical tracking-link page envelope.
type TrackingLinkListResponse struct {
	Data []TrackingLink `json:"data"`
	Meta CursorMeta     `json:"meta"`
}

// TrackingLinkListFilter selects a server-cursor page of active links.
type TrackingLinkListFilter struct {
	Cursor *string
	Limit  *int
}

// TrackingNetwork is a canonical request network key.
type TrackingNetwork string

const (
	TrackingNetworkVK        TrackingNetwork = "vk"
	TrackingNetworkOK        TrackingNetwork = "ok"
	TrackingNetworkTelegram  TrackingNetwork = "telegram"
	TrackingNetworkInstagram TrackingNetwork = "instagram"
	TrackingNetworkFacebook  TrackingNetwork = "facebook"
	TrackingNetworkX         TrackingNetwork = "x"
	TrackingNetworkTumblr    TrackingNetwork = "tumblr"
	TrackingNetworkDzen      TrackingNetwork = "dzen"
	TrackingNetworkPinterest TrackingNetwork = "pinterest"
	TrackingNetworkLinkedIn  TrackingNetwork = "linkedin"
	TrackingNetworkMastodon  TrackingNetwork = "mastodon"
	TrackingNetworkBluesky   TrackingNetwork = "bluesky"
	TrackingNetworkDiscord   TrackingNetwork = "discord"
	TrackingNetworkThreads   TrackingNetwork = "threads"
	TrackingNetworkReddit    TrackingNetwork = "reddit"
	TrackingNetworkMax       TrackingNetwork = "max"
	TrackingNetworkYouTube   TrackingNetwork = "youtube"
	TrackingNetworkRutube    TrackingNetwork = "rutube"
	TrackingNetworkTikTok    TrackingNetwork = "tiktok"
)

// TrackingAnalyticsFilter selects an inclusive UTC-day analytics range.
type TrackingAnalyticsFilter struct {
	From    string
	To      string
	LinkID  *int64
	PostID  *int64
	Network *TrackingNetwork
}

// TrackingAnalyticsListFilter adds server-controlled cursor pagination.
type TrackingAnalyticsListFilter struct {
	TrackingAnalyticsFilter
	Cursor *string
	Limit  *int
}

// TrackingAnalyticsResponseFilter is returned by the server. Network remains open for compatibility.
type TrackingAnalyticsResponseFilter struct {
	From    string  `json:"from"`
	To      string  `json:"to"`
	LinkID  *int64  `json:"link_id"`
	PostID  *int64  `json:"post_id"`
	Network *string `json:"network"`
}

// TrackingAnalyticsResourceMeta describes the filter echoed by non-page analytics endpoints.
type TrackingAnalyticsResourceMeta struct {
	Filter TrackingAnalyticsResponseFilter `json:"filter"`
}

// TrackingAnalyticsPageMeta describes the echoed filter and server cursor.
type TrackingAnalyticsPageMeta struct {
	Filter     TrackingAnalyticsResponseFilter `json:"filter"`
	NextCursor *string                         `json:"next_cursor"`
	HasMore    bool                            `json:"has_more"`
	Limit      int                             `json:"limit"`
}

// TrackingAnalyticsMetrics contains privacy-safe click aggregates.
type TrackingAnalyticsMetrics struct {
	HumanClicks      int64 `json:"human_clicks"`
	UniqueVisitors   int64 `json:"unique_visitors"`
	UnknownBotClicks int64 `json:"unknown_bot_clicks"`
	KnownBotClicks   int64 `json:"known_bot_clicks"`
}

type TrackingAnalyticsSummary = TrackingAnalyticsMetrics

type TrackingAnalyticsTimeseriesRow struct {
	Date string `json:"date"`
	TrackingAnalyticsMetrics
}

type TrackingAnalyticsLinkRow struct {
	LinkID       int64  `json:"link_id"`
	Code         string `json:"code"`
	PostID       *int64 `json:"post_id"`
	PostTargetID *int64 `json:"post_target_id"`
	Network      string `json:"network"`
	TrackingAnalyticsMetrics
}

type TrackingAnalyticsPostRow struct {
	PostID       int64   `json:"post_id"`
	PostTargetID *int64  `json:"post_target_id"`
	Title        *string `json:"title"`
	Network      string  `json:"network"`
	TrackingAnalyticsMetrics
}

// TrackingSourceType is one canonical coarse attribution source.
type TrackingSourceType string

const (
	TrackingSourceReferer     TrackingSourceType = "referer"
	TrackingSourceUTMSource   TrackingSourceType = "utm_source"
	TrackingSourceUTMMedium   TrackingSourceType = "utm_medium"
	TrackingSourceUTMCampaign TrackingSourceType = "utm_campaign"
	TrackingSourceUTMTerm     TrackingSourceType = "utm_term"
	TrackingSourceUTMContent  TrackingSourceType = "utm_content"
)

type TrackingAnalyticsSourceRow struct {
	SourceType TrackingSourceType `json:"source_type"`
	Value      string             `json:"value"`
	TrackingAnalyticsMetrics
}

type TrackingGeoCountry struct {
	CountryCode string `json:"country_code"`
	HumanClicks int64  `json:"human_clicks"`
}

type TrackingGeoFeatureProperties struct {
	CountryCode string `json:"country_code"`
	RegionName  string `json:"region_name"`
	CityName    string `json:"city_name"`
	HumanClicks int64  `json:"human_clicks"`
}

// TrackingGeoPoint uses a JSON list in [longitude, latitude] order.
type TrackingGeoPoint struct {
	Type        string    `json:"type"`
	Coordinates []float64 `json:"coordinates"`
}

type TrackingGeoFeature struct {
	Type       string                       `json:"type"`
	Geometry   TrackingGeoPoint             `json:"geometry"`
	Properties TrackingGeoFeatureProperties `json:"properties"`
}

type TrackingGeoFeatureCollection struct {
	Type     string               `json:"type"`
	Features []TrackingGeoFeature `json:"features"`
}

type TrackingAnalyticsGeo struct {
	Countries []TrackingGeoCountry         `json:"countries"`
	Cities    TrackingGeoFeatureCollection `json:"cities"`
}

type TrackingAnalyticsSummaryResponse struct {
	Data TrackingAnalyticsSummary      `json:"data"`
	Meta TrackingAnalyticsResourceMeta `json:"meta"`
}

type TrackingAnalyticsTimeseriesResponse struct {
	Data []TrackingAnalyticsTimeseriesRow `json:"data"`
	Meta TrackingAnalyticsResourceMeta    `json:"meta"`
}

type TrackingAnalyticsLinkListResponse struct {
	Data []TrackingAnalyticsLinkRow `json:"data"`
	Meta TrackingAnalyticsPageMeta  `json:"meta"`
}

type TrackingAnalyticsPostListResponse struct {
	Data []TrackingAnalyticsPostRow `json:"data"`
	Meta TrackingAnalyticsPageMeta  `json:"meta"`
}

type TrackingAnalyticsSourceListResponse struct {
	Data []TrackingAnalyticsSourceRow `json:"data"`
	Meta TrackingAnalyticsPageMeta    `json:"meta"`
}

type TrackingAnalyticsGeoResponse struct {
	Data TrackingAnalyticsGeo          `json:"data"`
	Meta TrackingAnalyticsResourceMeta `json:"meta"`
}
