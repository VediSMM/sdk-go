package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	vedismm "github.com/VediSMM/sdk-go"
)

func main() {
	required := []string{
		"README.md", "README.ru.md", "docs/en/guide.md", "docs/ru/guide.md",
		"docs/en/api-reference.md", "docs/ru/api-reference.md", "examples/quickstart/main.go",
		"CHANGELOG.md", "SECURITY.md", "CONTRIBUTING.md", "LICENSE",
	}
	for _, file := range required {
		contents, err := os.ReadFile(file)
		if err != nil || len(strings.TrimSpace(string(contents))) == 0 {
			fail("missing or empty documentation file: %s", file)
		}
		upper := strings.ToUpper(string(contents))
		if strings.Contains(upper, "T"+"BD") || strings.Contains(upper, "T"+"ODO") || strings.Contains(upper, "F"+"IXME") {
			fail("placeholder found in %s", file)
		}
	}

	english, err := os.ReadFile("docs/en/api-reference.md")
	if err != nil {
		fail("read English API reference: %v", err)
	}
	russian, err := os.ReadFile("docs/ru/api-reference.md")
	if err != nil {
		fail("read Russian API reference: %v", err)
	}
	operations := vedismm.Operations()
	ownership := vedismm.OperationOwnership()
	owned := make(map[string]bool)
	for _, operationIDs := range ownership {
		for _, operationID := range operationIDs {
			if owned[operationID] {
				fail("duplicate operation ownership: %s", operationID)
			}
			owned[operationID] = true
		}
	}
	if len(operations) != 108 || len(owned) != 108 {
		fail("operation coverage must be 108/108, got %d/%d", len(operations), len(owned))
	}
	ids := make([]string, 0, len(operations))
	for operationID := range operations {
		ids = append(ids, operationID)
	}
	sort.Strings(ids)
	for _, operationID := range ids {
		needle := "`" + operationID + "`"
		if !strings.Contains(string(english), needle) || !strings.Contains(string(russian), needle) {
			fail("missing API reference entry: %s", operationID)
		}
	}
	fmt.Println("Documentation covers all 108 operations in English and Russian.")
}

func fail(format string, arguments ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", arguments...)
	os.Exit(1)
}
