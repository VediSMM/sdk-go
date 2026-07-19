package vedismm

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"reflect"
	"sort"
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
		"audit": sdk.Audit, "personalTokens": sdk.PersonalTokens, "preferences": sdk.Preferences,
		"networks": sdk.Networks, "connections": sdk.Connections, "accounts": sdk.Accounts,
		"groups": sdk.Groups, "media": sdk.Media, "posts": sdk.Posts, "jobs": sdk.Jobs,
		"calendar": sdk.Calendar, "analytics": sdk.Analytics, "webhooks": sdk.Webhooks,
	}
	actual := make([]string, 0, 83)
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
	if len(actual) != 83 || strings.Join(actual, "\n") != strings.Join(expected, "\n") {
		t.Fatalf("service coverage differs from canonical 83 operations")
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

func exportedOperationMethod(operation string) string {
	if operation == "getOpenApi" {
		return "GetOpenAPI"
	}
	return strings.ToUpper(operation[:1]) + operation[1:]
}
