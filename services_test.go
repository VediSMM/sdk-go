package vedismm

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
)

func TestEveryCanonicalOperationHasOneExportedServiceMethod(t *testing.T) {
	raw, err := os.ReadFile("contract/sdk-operations.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest contractManifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatal(err)
	}
	expected := make([]string, 0, len(manifest.Operations))
	for _, operation := range manifest.Operations {
		expected = append(expected, operation.OperationID)
	}

	sdk, err := New()
	if err != nil {
		t.Fatal(err)
	}
	services := map[string]any{
		"system": sdk.System, "auth": sdk.Auth, "profile": sdk.Profile, "sessions": sdk.Sessions,
		"agency": sdk.Agency, "audit": sdk.Audit, "personalTokens": sdk.PersonalTokens, "preferences": sdk.Preferences,
		"networks": sdk.Networks, "connections": sdk.Connections, "accounts": sdk.Accounts,
		"groups": sdk.Groups, "media": sdk.Media, "posts": sdk.Posts, "jobs": sdk.Jobs,
		"calendar": sdk.Calendar, "projects": sdk.Projects, "pluginPublications": sdk.PluginPublications, "analytics": sdk.Analytics, "mobile": sdk.Mobile, "webhooks": sdk.Webhooks,
		"trackingLinks": sdk.TrackingLinks, "trackingAnalytics": sdk.TrackingAnalytics,
	}
	actual := make([]string, 0, 118)
	seen := make(map[string]string)
	for service, operations := range OperationOwnership() {
		value, ok := services[service]
		if !ok {
			t.Fatalf("missing service object %s", service)
		}
		serviceType := reflect.TypeOf(value)
		for _, operation := range operations {
			if owner, duplicate := seen[operation]; duplicate {
				t.Fatalf("operation %s owned by both %s and %s", operation, owner, service)
			}
			seen[operation] = service
			method := exportedOperationMethod(operation)
			if _, ok := serviceType.MethodByName(method); !ok {
				t.Fatalf("%s service has no %s method for %s", service, method, operation)
			}
			actual = append(actual, operation)
		}
	}
	sort.Strings(expected)
	sort.Strings(actual)
	if len(actual) != 118 || strings.Join(actual, "\n") != strings.Join(expected, "\n") {
		t.Fatalf("service coverage differs from canonical 118 operations")
	}
}

func TestNamedServiceMethodDelegatesToClient(t *testing.T) {
	var path string
	client, err := NewClient(WithAccessToken("pat_service"), WithHTTPClient(&http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		path = request.URL.Path
		return httpResponse(200, nil, `{"data":{"id":42}}`), nil
	})}))
	if err != nil {
		t.Fatal(err)
	}
	sdk := NewWithClient(client)
	response, err := sdk.Posts.GetPost(context.Background(), CallOptions{Path: map[string]string{"id": "42"}})
	if err != nil {
		t.Fatal(err)
	}
	if path != "/api/v1/posts/42" || response.StatusCode != 200 {
		t.Fatalf("path=%q response=%#v", path, response)
	}
}

func TestTrackingServicesSendCanonicalRequests(t *testing.T) {
	type recordedRequest struct {
		method         string
		path           string
		query          string
		body           string
		idempotencyKey string
		ifMatch        string
	}
	requests := make([]recordedRequest, 0, 3)
	client, err := NewClient(WithAccessToken("pat_tracking"), WithHTTPClient(&http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		var body map[string]any
		if request.Body != nil {
			if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
				t.Fatalf("decode request body: %v", err)
			}
		}
		encodedBody, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("encode recorded body: %v", err)
		}
		requests = append(requests, recordedRequest{
			method:         request.Method,
			path:           request.URL.Path,
			query:          request.URL.RawQuery,
			body:           string(encodedBody),
			idempotencyKey: request.Header.Get("Idempotency-Key"),
			ifMatch:        request.Header.Get("If-Match"),
		})
		return httpResponse(200, nil, `{"data":{}}`), nil
	})}))
	if err != nil {
		t.Fatal(err)
	}
	sdk := NewWithClient(client)
	ctx := context.Background()

	if _, err := sdk.TrackingLinks.Create(ctx, CreateTrackingLinkInput{DestinationURL: "https://example.com/raw?a=1#fragment"}, WithIdempotencyKey("create-1")); err != nil {
		t.Fatal(err)
	}
	if _, err := sdk.TrackingLinks.Disable(ctx, 42, WithIfMatch(`"3"`)); err != nil {
		t.Fatal(err)
	}
	if _, err := sdk.TrackingAnalytics.Geo(ctx, TrackingAnalyticsFilter{From: "2026-08-01", To: "2026-08-13"}); err != nil {
		t.Fatal(err)
	}

	want := []recordedRequest{
		{method: "POST", path: "/api/v1/tracking-links", body: `{"destination_url":"https://example.com/raw?a=1#fragment"}`, idempotencyKey: "create-1"},
		{method: "POST", path: "/api/v1/tracking-links/42/disable", body: "null", ifMatch: `"3"`},
		{method: "GET", path: "/api/v1/tracking-analytics/geo", query: "from=2026-08-01&to=2026-08-13", body: "null"},
	}
	if !reflect.DeepEqual(requests, want) {
		t.Fatalf("requests = %#v, want %#v", requests, want)
	}
}

func TestTrackingLinkLifecycleTypedResponsesAndPager(t *testing.T) {
	type recordedRequest struct {
		method  string
		path    string
		query   string
		headers http.Header
	}
	requests := make([]recordedRequest, 0, 7)
	listPage := 0
	client, err := NewClient(WithAccessToken("pat_tracking"), WithHTTPClient(&http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		requests = append(requests, recordedRequest{request.Method, request.URL.Path, request.URL.RawQuery, request.Header.Clone()})
		headers := http.Header{"Content-Type": {"application/json"}, "Etag": {`"7"`}}
		switch request.URL.Path {
		case "/api/v1/tracking-links":
			if request.Method == http.MethodPost {
				return httpResponse(201, headers, `{"data":{"id":42,"code":"AbCdEf123","short_url":"https://go.vedismm.ru/AbCdEf123","destination_url":"https://example.com/raw","version":7,"disabled_at":null,"archived_at":null,"created_at":"2026-08-13T00:00:00Z","updated_at":null}}`), nil
			}
			listPage++
			if listPage == 1 {
				return httpResponse(200, headers, `{"data":[{"id":42,"code":"AbCdEf123","short_url":"https://go.vedismm.ru/AbCdEf123","destination_url":"https://example.com/raw","version":7,"disabled_at":null,"archived_at":null,"created_at":null,"updated_at":null}],"meta":{"next_cursor":"opaque+cursor","has_more":true,"limit":1}}`), nil
			}
			return httpResponse(200, headers, `{"data":[{"id":43,"code":"ZyXwVu987","short_url":"https://go.vedismm.ru/ZyXwVu987","destination_url":"https://second.example/path","version":1,"disabled_at":null,"archived_at":null,"created_at":null,"updated_at":null}],"meta":{"next_cursor":null,"has_more":false,"limit":1}}`), nil
		default:
			return httpResponse(200, headers, `{"data":{"id":42,"code":"AbCdEf123","short_url":"https://go.vedismm.ru/AbCdEf123","destination_url":"https://example.com/raw","version":7,"disabled_at":null,"archived_at":null,"created_at":null,"updated_at":null}}`), nil
		}
	})}))
	if err != nil {
		t.Fatal(err)
	}
	sdk := NewWithClient(client)
	ctx := context.Background()
	base := CallOptions{Headers: http.Header{"X-Trace": {"kept"}}, Query: url.Values{"extension": {"kept"}}}

	created, err := sdk.TrackingLinks.Create(ctx, CreateTrackingLinkInput{DestinationURL: "https://example.com/raw"}, WithCallOptions(base), WithIdempotencyKey("create-2"))
	if err != nil {
		t.Fatal(err)
	}
	if created.StatusCode != 201 || created.ETag != `"7"` || created.Data.Data.DestinationURL != "https://example.com/raw" || created.Data.Data.CreatedAt == nil {
		t.Fatalf("created = %#v", created)
	}
	listed, err := sdk.TrackingLinks.List(ctx, TrackingLinkListFilter{Cursor: pointer("initial"), Limit: pointer(1)}, WithCallOptions(CallOptions{Headers: base.Headers}))
	if err != nil || len(listed.Data.Data) != 1 || listed.Data.Meta.NextCursor == nil {
		t.Fatalf("listed = %#v, error = %v", listed, err)
	}
	if _, err := sdk.TrackingLinks.Get(ctx, 42, WithCallOptions(CallOptions{Headers: base.Headers})); err != nil {
		t.Fatal(err)
	}
	if _, err := sdk.TrackingLinks.Disable(ctx, 42, WithCallOptions(CallOptions{Headers: base.Headers}), WithIfMatch(`"7"`)); err != nil {
		t.Fatal(err)
	}
	archiveHeaders := base.Headers.Clone()
	archiveHeaders["if-match"] = []string{`"8"`}
	if _, err := sdk.TrackingLinks.Archive(ctx, 42, WithCallOptions(CallOptions{Headers: archiveHeaders})); err != nil {
		t.Fatal(err)
	}

	listPage = 0
	pager := sdk.TrackingLinks.Iterate(TrackingLinkListFilter{Limit: pointer(1)}, WithCallOptions(CallOptions{Headers: base.Headers}))
	var ids []int64
	for {
		link, ok, err := pager.Next(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			break
		}
		ids = append(ids, link.ID)
	}
	if !reflect.DeepEqual(ids, []int64{42, 43}) {
		t.Fatalf("pager ids = %v", ids)
	}

	wantRoutes := []string{
		"POST /api/v1/tracking-links?extension=kept",
		"GET /api/v1/tracking-links?cursor=initial&limit=1",
		"GET /api/v1/tracking-links/42?",
		"POST /api/v1/tracking-links/42/disable?",
		"POST /api/v1/tracking-links/42/archive?",
		"GET /api/v1/tracking-links?limit=1",
		"GET /api/v1/tracking-links?cursor=opaque%2Bcursor&limit=1",
	}
	gotRoutes := make([]string, len(requests))
	for index, request := range requests {
		gotRoutes[index] = request.method + " " + request.path + "?" + request.query
		if request.headers.Get("X-Trace") != "kept" {
			t.Fatalf("request %d lost functional call options: %#v", index, request.headers)
		}
	}
	if !reflect.DeepEqual(gotRoutes, wantRoutes) {
		t.Fatalf("routes = %#v, want %#v", gotRoutes, wantRoutes)
	}
	if requests[0].headers.Get("Idempotency-Key") != "create-2" || requests[3].headers.Get("If-Match") != `"7"` || requests[4].headers.Get("If-Match") != `"8"` {
		t.Fatalf("conditional headers were not preserved: %#v", requests)
	}
	if _, exists := reflect.TypeOf(sdk.TrackingLinks).MethodByName("Update"); exists {
		t.Fatal("tracking links must not expose destination update")
	}
}

func TestTrackingAnalyticsEndpointsFiltersPagersAndOpenResponseNetwork(t *testing.T) {
	requests := make([]string, 0, 9)
	pageCalls := make(map[string]int)
	client, err := NewClient(WithAccessToken("pat_tracking"), WithHTTPClient(&http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		requests = append(requests, request.Method+" "+request.URL.Path+"?"+request.URL.RawQuery)
		headers := http.Header{"Content-Type": {"application/json"}}
		operation := strings.TrimPrefix(request.URL.Path, "/api/v1/tracking-analytics/")
		switch operation {
		case "summary":
			return httpResponse(200, headers, `{"data":{"human_clicks":10,"unique_visitors":8,"unknown_bot_clicks":2,"known_bot_clicks":1},"meta":{"filter":{"from":"2026-08-01","to":"2026-08-13","link_id":42,"post_id":null,"network":"future_network"}}}`), nil
		case "timeseries":
			return httpResponse(200, headers, `{"data":[{"date":"2026-08-01","human_clicks":3,"unique_visitors":2,"unknown_bot_clicks":1,"known_bot_clicks":0}],"meta":{"filter":{"from":"2026-08-01","to":"2026-08-13","link_id":42,"post_id":null,"network":"vk"}}}`), nil
		case "geo":
			return httpResponse(200, headers, `{"data":{"countries":[{"country_code":"RU","human_clicks":4}],"cities":{"type":"FeatureCollection","features":[{"type":"Feature","geometry":{"type":"Point","coordinates":[37.6,55.8]},"properties":{"country_code":"RU","region_name":"Moscow","city_name":"Moscow","human_clicks":4}}]}},"meta":{"filter":{"from":"2026-08-01","to":"2026-08-13","link_id":42,"post_id":null,"network":"vk"}}}`), nil
		case "links", "posts", "sources":
			pageCalls[operation]++
			next := "null"
			if request.URL.Query().Get("cursor") == "" {
				next = `"next-` + operation + `"`
			}
			row := map[string]string{
				"links":   `{"link_id":42,"code":"AbCdEf123","post_id":null,"post_target_id":null,"network":"future_network","human_clicks":1,"unique_visitors":1,"unknown_bot_clicks":0,"known_bot_clicks":0}`,
				"posts":   `{"post_id":7,"post_target_id":null,"title":null,"network":"future_network","human_clicks":1,"unique_visitors":1,"unknown_bot_clicks":0,"known_bot_clicks":0}`,
				"sources": `{"source_type":"utm_source","value":"vk","human_clicks":1,"unique_visitors":1,"unknown_bot_clicks":0,"known_bot_clicks":0}`,
			}[operation]
			return httpResponse(200, headers, `{"data":[`+row+`],"meta":{"filter":{"from":"2026-08-01","to":"2026-08-13","link_id":42,"post_id":null,"network":"vk"},"next_cursor":`+next+`,"has_more":`+strconv.FormatBool(next != "null")+`,"limit":1}}`), nil
		default:
			t.Fatalf("unexpected analytics route: %s", request.URL.Path)
			return nil, nil
		}
	})}))
	if err != nil {
		t.Fatal(err)
	}
	sdk := NewWithClient(client)
	ctx := context.Background()
	filter := TrackingAnalyticsFilter{From: "2026-08-01", To: "2026-08-13", LinkID: pointer(int64(42)), Network: pointer(TrackingNetworkVK)}
	listFilter := TrackingAnalyticsListFilter{TrackingAnalyticsFilter: filter, Limit: pointer(1)}

	summary, err := sdk.TrackingAnalytics.Summary(ctx, filter)
	if err != nil || summary.Data.Data.HumanClicks != 10 || summary.Data.Meta.Filter.Network == nil || *summary.Data.Meta.Filter.Network != "future_network" {
		t.Fatalf("summary = %#v, error = %v", summary, err)
	}
	timeseries, err := sdk.TrackingAnalytics.Timeseries(ctx, filter)
	if err != nil || len(timeseries.Data.Data) != 1 || timeseries.Data.Data[0].Date != "2026-08-01" {
		t.Fatalf("timeseries = %#v, error = %v", timeseries, err)
	}
	if _, err := sdk.TrackingAnalytics.Links(ctx, listFilter); err != nil {
		t.Fatal(err)
	}
	if _, err := sdk.TrackingAnalytics.Posts(ctx, listFilter); err != nil {
		t.Fatal(err)
	}
	if _, err := sdk.TrackingAnalytics.Sources(ctx, listFilter); err != nil {
		t.Fatal(err)
	}
	geo, err := sdk.TrackingAnalytics.Geo(ctx, filter)
	if err != nil || !reflect.DeepEqual(geo.Data.Data.Cities.Features[0].Geometry.Coordinates, []float64{37.6, 55.8}) {
		t.Fatalf("geo = %#v, error = %v", geo, err)
	}

	linkPager := sdk.TrackingAnalytics.IterateLinks(listFilter)
	postPager := sdk.TrackingAnalytics.IteratePosts(listFilter)
	sourcePager := sdk.TrackingAnalytics.IterateSources(listFilter)
	for _, next := range []func() (bool, error){
		func() (bool, error) { _, ok, err := linkPager.Next(ctx); return ok, err },
		func() (bool, error) { _, ok, err := postPager.Next(ctx); return ok, err },
		func() (bool, error) { _, ok, err := sourcePager.Next(ctx); return ok, err },
	} {
		for index := 0; index < 2; index++ {
			ok, err := next()
			if err != nil || !ok {
				t.Fatalf("pager result ok=%v error=%v", ok, err)
			}
		}
	}
	for _, operation := range []string{"links", "posts", "sources"} {
		if pageCalls[operation] != 3 {
			t.Fatalf("%s calls = %d, want direct + 2 pager pages", operation, pageCalls[operation])
		}
	}
	for _, request := range requests {
		if !strings.Contains(request, "from=2026-08-01") || !strings.Contains(request, "link_id=42") || !strings.Contains(request, "network=vk") || !strings.Contains(request, "to=2026-08-13") {
			t.Fatalf("analytics filter lost from %q", request)
		}
	}
}

func TestTrackingRequestNetworkRejectsUnknownKeyBeforeIO(t *testing.T) {
	called := false
	client, err := NewClient(WithHTTPClient(&http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		called = true
		return httpResponse(200, nil, `{"data":{}}`), nil
	})}))
	if err != nil {
		t.Fatal(err)
	}
	network := TrackingNetwork("future_network")
	_, err = NewWithClient(client).TrackingAnalytics.Summary(context.Background(), TrackingAnalyticsFilter{From: "2026-08-01", To: "2026-08-13", Network: &network})
	var configuration *ConfigurationError
	if !errors.As(err, &configuration) || called {
		t.Fatalf("error = %#v, called = %v", err, called)
	}
}

func TestTrackingLifecycleRequiresCanonicalHeadersBeforeIO(t *testing.T) {
	called := false
	client, err := NewClient(WithHTTPClient(&http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		called = true
		return httpResponse(200, nil, `{"data":{}}`), nil
	})}))
	if err != nil {
		t.Fatal(err)
	}
	sdk := NewWithClient(client)
	cases := []struct {
		name string
		call func() error
	}{
		{"create missing Idempotency-Key", func() error {
			_, err := sdk.TrackingLinks.Create(context.Background(), CreateTrackingLinkInput{DestinationURL: "https://example.com"})
			return err
		}},
		{"create invalid Idempotency-Key", func() error {
			_, err := sdk.TrackingLinks.Create(context.Background(), CreateTrackingLinkInput{DestinationURL: "https://example.com"}, WithIdempotencyKey("bad key"))
			return err
		}},
		{"disable missing If-Match", func() error { _, err := sdk.TrackingLinks.Disable(context.Background(), 42); return err }},
		{"archive invalid If-Match", func() error {
			_, err := sdk.TrackingLinks.Archive(context.Background(), 42, WithIfMatch("bad\r\nvalue"))
			return err
		}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var configuration *ConfigurationError
			if err := test.call(); !errors.As(err, &configuration) {
				t.Fatalf("error = %#v", err)
			}
		})
	}
	if called {
		t.Fatal("required-header validation performed I/O")
	}
}

func TestTrackingTypedFiltersOwnCanonicalQueryKeys(t *testing.T) {
	called := false
	client, err := NewClient(WithHTTPClient(&http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		called = true
		return httpResponse(200, nil, `{"data":{}}`), nil
	})}))
	if err != nil {
		t.Fatal(err)
	}
	sdk := NewWithClient(client)
	injected := CallOptions{Query: url.Values{
		"network": {"future_network"}, "link_id": {"999"}, "post_id": {"888"},
		"cursor": {"injected"}, "limit": {"100"}, "extension": {"kept"},
	}}
	filter := TrackingAnalyticsFilter{From: "2026-08-01", To: "2026-08-13"}
	if _, err := sdk.TrackingAnalytics.Summary(context.Background(), filter, WithCallOptions(injected)); err == nil {
		t.Fatal("direct analytics call accepted reserved query injection")
	}
	pager := sdk.TrackingAnalytics.IterateLinks(TrackingAnalyticsListFilter{TrackingAnalyticsFilter: filter}, WithCallOptions(injected))
	if _, _, err := pager.Next(context.Background()); err == nil {
		t.Fatal("analytics pager accepted reserved query injection")
	}
	linkPager := sdk.TrackingLinks.Iterate(TrackingLinkListFilter{}, WithCallOptions(CallOptions{Query: url.Values{"cursor": {"injected"}}}))
	if _, _, err := linkPager.Next(context.Background()); err == nil {
		t.Fatal("tracking-link pager accepted reserved query injection")
	}
	if called {
		t.Fatal("reserved-query validation performed I/O")
	}
}

func TestPostTrackingSettingsAndNullableModelsPreserveCanonicalJSON(t *testing.T) {
	request := struct {
		Link    string                     `json:"link"`
		Options PostTrackingRequestOptions `json:"options"`
	}{
		Link:    "https://example.com/raw?a=1#fragment",
		Options: PostTrackingRequestOptions{Tracking: TrackingSettings{ShortenLinks: false, AddSource: false}},
	}
	encoded, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"link":"https://example.com/raw?a=1#fragment","options":{"tracking":{"shorten_links":false,"add_source":false}}}`
	if string(encoded) != want {
		t.Fatalf("post request = %s, want %s", encoded, want)
	}
	var response TrackingAnalyticsPostListResponse
	if err := json.Unmarshal([]byte(`{"data":[{"post_id":1,"post_target_id":null,"title":null,"network":"future_network","human_clicks":0,"unique_visitors":0,"unknown_bot_clicks":0,"known_bot_clicks":0}],"meta":{"filter":{"from":"2026-08-01","to":"2026-08-13","link_id":null,"post_id":null,"network":null},"next_cursor":null,"has_more":false,"limit":100}}`), &response); err != nil {
		t.Fatal(err)
	}
	if response.Data[0].PostTargetID != nil || response.Data[0].Title != nil || response.Meta.Filter.Network != nil || response.Meta.NextCursor != nil {
		t.Fatalf("nullable fields = %#v", response)
	}
}

func exportedOperationMethod(operation string) string {
	if operation == "getOpenApi" {
		return "GetOpenAPI"
	}
	trackingMethods := map[string]string{
		"archiveTrackingLink":            "Archive",
		"createTrackingLink":             "Create",
		"disableTrackingLink":            "Disable",
		"getTrackingLink":                "Get",
		"listTrackingLinks":              "List",
		"getTrackingAnalyticsGeo":        "Geo",
		"getTrackingAnalyticsSummary":    "Summary",
		"getTrackingAnalyticsTimeseries": "Timeseries",
		"listTrackingAnalyticsLinks":     "Links",
		"listTrackingAnalyticsPosts":     "Posts",
		"listTrackingAnalyticsSources":   "Sources",
	}
	if method, ok := trackingMethods[operation]; ok {
		return method
	}
	return strings.ToUpper(operation[:1]) + operation[1:]
}

func TestCalendarImportAndRecoveryOperations(t *testing.T) {
	for id, path := range map[string]string{
		"getCalendarReadiness":  "/calendar/readiness",
		"previewCalendarImport": "/calendar/import/preview",
		"commitCalendarImport":  "/calendar/import/commit",
		"recoverPostTarget":     "/posts/{id}/recover",
	} {
		if operation := Operations()[id]; operation.Path != path {
			t.Errorf("%s path = %q, want %q", id, operation.Path, path)
		}
	}
}

func TestVKPhotoLayoutOnlySentWhenRequested(t *testing.T) {
	var bodies []map[string]any
	client, err := NewClient(WithAccessToken("test-layout"), WithHTTPClient(&http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		var body map[string]any
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			return nil, err
		}
		bodies = append(bodies, body)
		switch request.URL.Path {
		case "/api/v1/posts":
			return httpResponse(201, nil, `{"data":{"options":{"vk_photo_layout":"grid"}}}`), nil
		case "/api/v1/plugin-publications/42/preflight":
			return httpResponse(200, nil, `{"data":{"vk_photo_layout":"grid"}}`), nil
		default:
			return httpResponse(200, nil, `{}`), nil
		}
	})}))
	if err != nil {
		t.Fatal(err)
	}

	sdk := NewWithClient(client)
	ctx := context.Background()
	grid := map[string]any{"media_ids": []int{3, 4}, "vk_photo_layout": VKPhotoLayoutGrid, "vk_story": true, "vk_message_button": true}
	created, err := sdk.Posts.CreatePostDraft(ctx, CallOptions{IdempotencyKey: "create-layout", Body: grid})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(created.Data, map[string]any{"data": map[string]any{"options": map[string]any{"vk_photo_layout": "grid"}}}) {
		t.Fatalf("post = %#v", created.Data)
	}
	if _, err := sdk.Posts.CheckPostConstraints(ctx, CallOptions{Body: grid}); err != nil {
		t.Fatal(err)
	}
	draft := map[string]any{"project_id": "00000000-0000-4000-8000-000000000001", "media_ids": []int{3, 4}, "vk_photo_layout": VKPhotoLayoutGrid, "vk_story": true, "vk_message_button": true}
	if _, err := sdk.PluginPublications.CreatePluginPublicationDraft(ctx, CallOptions{IdempotencyKey: "plugin-layout", Body: draft}); err != nil {
		t.Fatal(err)
	}

	path := map[string]string{"id": "42"}
	preflight, err := sdk.PluginPublications.PreflightPluginPublication(ctx, CallOptions{Path: path, Body: map[string]string{"action": "publish"}})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(preflight.Data, map[string]any{"data": map[string]any{"vk_photo_layout": "grid"}}) {
		t.Fatalf("preflight = %#v", preflight.Data)
	}
	if _, err := sdk.Posts.UpdatePostDraft(ctx, CallOptions{Path: path, IfMatch: `"1"`, Body: map[string]any{"vk_photo_layout": VKPhotoLayoutCarousel}}); err != nil {
		t.Fatal(err)
	}
	if _, err := sdk.Posts.UpdatePostDraft(ctx, CallOptions{Path: path, IfMatch: `"2"`, Body: map[string]string{"content": "updated"}}); err != nil {
		t.Fatal(err)
	}
	for i, want := range []any{"grid", "grid", "grid", nil, "carousel", nil} {
		if i < 3 && (bodies[i]["vk_story"] != true || bodies[i]["vk_message_button"] != true) {
			t.Fatalf("missing story flag in body %d", i)
		}
		got, present := bodies[i]["vk_photo_layout"]
		if got != want || present != (want != nil) {
			t.Fatalf("body[%d] = %#v, want layout %v", i, bodies[i], want)
		}
	}
}
