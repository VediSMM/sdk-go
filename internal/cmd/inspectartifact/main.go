package main

import (
	"archive/tar"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fail("usage: inspectartifact <archive.tar>")
	}
	file, err := os.Open(os.Args[1])
	if err != nil {
		fail("open artifact: %v", err)
	}
	defer file.Close()
	reader := tar.NewReader(file)
	entries := make(map[string]bool)
	forbiddenEntry := regexp.MustCompile(`(?:^|/)(?:\.git|\.github|contract|dist|internal/cmd|tests?)(?:/|$)|_test\.go$`)
	localPath := regexp.MustCompile(`/` + `(?:Users|home)` + `/[^/\s]+/`)
	privateKey := regexp.MustCompile(`-----BEGIN (?:RSA |EC |OPENSSH )?PRIVATE KEY-----`)
	for {
		header, nextErr := reader.Next()
		if nextErr == io.EOF {
			break
		}
		if nextErr != nil {
			fail("read artifact: %v", nextErr)
		}
		name := strings.TrimPrefix(header.Name, "./")
		entries[name] = true
		if forbiddenEntry.MatchString(name) {
			fail("forbidden artifact entry: %s", name)
		}
		if header.Typeflag != tar.TypeReg {
			continue
		}
		contents, readErr := io.ReadAll(io.LimitReader(reader, 8*1024*1024))
		if readErr != nil {
			fail("read artifact entry %s: %v", name, readErr)
		}
		if localPath.Match(contents) || privateKey.Match(contents) {
			fail("sensitive artifact content: %s", name)
		}
	}
	for _, required := range []string{
		"go.mod", "client.go", "services.go", "types.go", "README.md", "README.ru.md",
		"docs/en/guide.md", "docs/ru/guide.md", "LICENSE",
	} {
		if !entries[required] {
			fail("missing artifact entry: %s", required)
		}
	}
	fmt.Printf("Artifact verified: %d entries.\n", len(entries))
}

func fail(format string, arguments ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", arguments...)
	os.Exit(1)
}
