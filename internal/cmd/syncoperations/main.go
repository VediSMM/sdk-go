package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"go/format"
	"os"
)

type manifest struct {
	Operations []manifestOperation `json:"operations"`
}

type manifestOperation struct {
	OperationID         string   `json:"operation_id"`
	Method              string   `json:"method"`
	Path                string   `json:"path"`
	Tag                 string   `json:"tag"`
	Authenticated       bool     `json:"authenticated"`
	Scopes              []string `json:"scopes"`
	RequestContentTypes []string `json:"request_content_types"`
	ResponseStatuses    []string `json:"response_statuses"`
	Capabilities        []string `json:"capabilities"`
}

func main() {
	check := flag.Bool("check", false, "fail if operations.go differs from the manifest")
	flag.Parse()
	raw, err := os.ReadFile("contract/sdk-operations.json")
	if err != nil {
		fail("read manifest: %v", err)
	}
	var source manifest
	if err := json.Unmarshal(raw, &source); err != nil {
		fail("decode manifest: %v", err)
	}
	generated, err := generate(source)
	if err != nil {
		fail("generate operations: %v", err)
	}
	if *check {
		current, err := os.ReadFile("operations.go")
		if err != nil {
			fail("read operations.go: %v", err)
		}
		if !bytes.Equal(current, generated) {
			fail("operations.go differs from contract/sdk-operations.json; run go run ./internal/cmd/syncoperations")
		}
		return
	}
	if err := os.WriteFile("operations.go", generated, 0o644); err != nil {
		fail("write operations.go: %v", err)
	}
}

func generate(source manifest) ([]byte, error) {
	var output bytes.Buffer
	output.WriteString("// Code generated from contract/sdk-operations.json for conformance. DO NOT EDIT.\n")
	output.WriteString("// The transport and public service API are native, hand-designed Go code.\n\n")
	output.WriteString("package vedismm\n\n")
	output.WriteString("// Operation describes one canonical VediSMM user API operation.\n")
	output.WriteString("type Operation struct {\nMethod string\nPath string\nTag string\nAuthenticated bool\nScopes []string\nRequestContentTypes []string\nResponseStatuses []string\nCapabilities []string\n}\n\n")
	output.WriteString("var operationCatalog = map[string]Operation{\n")
	for _, operation := range source.Operations {
		fmt.Fprintf(&output, "%q: {Method: %q, Path: %q, Tag: %q, Authenticated: %t, Scopes: %#v, RequestContentTypes: %#v, ResponseStatuses: %#v, Capabilities: %#v},\n",
			operation.OperationID, operation.Method, operation.Path, operation.Tag, operation.Authenticated,
			operation.Scopes, operation.RequestContentTypes, operation.ResponseStatuses, operation.Capabilities)
	}
	output.WriteString("}\n\n")
	output.WriteString(`// Operations returns a defensive copy of exactly the public user API v1 surface.
func Operations() map[string]Operation {
	result := make(map[string]Operation, len(operationCatalog))
	for operationID, operation := range operationCatalog {
		operation.Scopes = append([]string(nil), operation.Scopes...)
		operation.RequestContentTypes = append([]string(nil), operation.RequestContentTypes...)
		operation.ResponseStatuses = append([]string(nil), operation.ResponseStatuses...)
		operation.Capabilities = append([]string(nil), operation.Capabilities...)
		result[operationID] = operation
	}
	return result
}
`)
	return format.Source(output.Bytes())
}

func fail(format string, arguments ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", arguments...)
	os.Exit(1)
}
