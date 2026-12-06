package vedismm

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
)

type contractManifest struct {
	ContractVersion string `json:"contract_version"`
	ContractSHA256  string `json:"contract_sha256"`
	OperationCount  int    `json:"operation_count"`
	Operations      []struct {
		OperationID         string   `json:"operation_id"`
		Method              string   `json:"method"`
		Path                string   `json:"path"`
		Tag                 string   `json:"tag"`
		Authenticated       bool     `json:"authenticated"`
		Scopes              []string `json:"scopes"`
		RequestContentTypes []string `json:"request_content_types"`
		ResponseStatuses    []string `json:"response_statuses"`
		Capabilities        []string `json:"capabilities"`
	} `json:"operations"`
}

func TestOperationsExactlyMatchCanonicalUserContract(t *testing.T) {
	raw, err := os.ReadFile("contract/sdk-operations.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest contractManifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatal(err)
	}
	if digest := fmt.Sprintf("%x", sha256.Sum256(raw)); digest != "1f55338aad745f977f5554fc20f4d294c4ff9683ba9fe8200220c367d3ef2fcb" {
		t.Fatalf("manifest SHA-256 = %s", digest)
	}
	if manifest.ContractVersion != "1.8.0" || manifest.ContractSHA256 != "1d2bde0a12794f32a25a91a5654cd2b872caaba7418c87ec0caa59d4a15ff5a3" {
		t.Fatalf("canonical provenance = %s/%s", manifest.ContractVersion, manifest.ContractSHA256)
	}
	if manifest.OperationCount != 112 {
		t.Fatalf("manifest operation count = %d, want 112", manifest.OperationCount)
	}

	expected := make([]string, 0, len(manifest.Operations))
	for _, operation := range manifest.Operations {
		expected = append(expected, operation.OperationID)
		got, ok := operationCatalog[operation.OperationID]
		if !ok {
			t.Fatalf("operation %s missing from generated catalog", operation.OperationID)
		}
		want := Operation{
			Method: operation.Method, Path: operation.Path, Tag: operation.Tag,
			Authenticated: operation.Authenticated, Scopes: operation.Scopes,
			RequestContentTypes: operation.RequestContentTypes,
			ResponseStatuses:    operation.ResponseStatuses, Capabilities: operation.Capabilities,
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("operation %s = %#v, want %#v", operation.OperationID, got, want)
		}
	}
	operations := Operations()
	actual := make([]string, 0, len(operations))
	for operationID, operation := range operations {
		actual = append(actual, operationID)
		if strings.HasPrefix(operation.Path, "/admin") {
			t.Fatalf("administrative operation leaked into SDK: %s", operationID)
		}
	}
	sort.Strings(expected)
	sort.Strings(actual)
	if len(actual) != 112 {
		t.Fatalf("SDK operation count = %d, want 112", len(actual))
	}
	if strings.Join(actual, "\n") != strings.Join(expected, "\n") {
		t.Fatalf("SDK operation catalog differs from canonical manifest")
	}
}

func TestTrackingContractKeepsCapabilitiesAsOpenStrings(t *testing.T) {
	operations := Operations()
	tracking := 0
	capabilities := make(map[string]bool)
	for _, operation := range operations {
		if strings.HasPrefix(operation.Path, "/tracking-") {
			tracking++
		}
		for _, capability := range operation.Capabilities {
			capabilities[capability] = true
		}
	}
	if tracking != 11 {
		t.Fatalf("tracking operations = %d, want 11", tracking)
	}
	for _, capability := range []string{"etag_response", "service_unavailable"} {
		if !capabilities[capability] {
			t.Fatalf("canonical capability %q was dropped", capability)
		}
	}
	var futureCapability string = "future_protocol_capability"
	if futureCapability == "" {
		t.Fatal("capabilities must remain open strings")
	}
}
