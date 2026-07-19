package vedismm

import (
	"encoding/json"
	"os"
	"sort"
	"strings"
	"testing"
)

type contractManifest struct {
	OperationCount int `json:"operation_count"`
	Operations     []struct {
		OperationID string `json:"operation_id"`
		Path        string `json:"path"`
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
	if manifest.OperationCount != 83 {
		t.Fatalf("manifest operation count = %d, want 83", manifest.OperationCount)
	}

	expected := make([]string, 0, len(manifest.Operations))
	for _, operation := range manifest.Operations {
		expected = append(expected, operation.OperationID)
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
	if len(actual) != 83 {
		t.Fatalf("SDK operation count = %d, want 83", len(actual))
	}
	if strings.Join(actual, "\n") != strings.Join(expected, "\n") {
		t.Fatalf("SDK operation catalog differs from canonical manifest")
	}
}
