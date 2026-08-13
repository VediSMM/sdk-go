.PHONY: operations-sync operations-check fmt-check test race vet staticcheck docs-check secrets-check quality artifact

operations-sync:
	go run ./internal/cmd/syncoperations

operations-check:
	go run ./internal/cmd/syncoperations --check

fmt-check:
	test -z "$$(gofmt -l .)"

test:
	go test ./...

race:
	go test -race ./...

vet:
	go vet ./...

staticcheck:
	go run honnef.co/go/tools/cmd/staticcheck@v0.7.0 ./...

docs-check:
	go run ./internal/cmd/checkdocs

secrets-check:
	go run ./internal/cmd/checksecrets

quality: operations-check fmt-check vet race docs-check secrets-check
	go mod verify

artifact:
	mkdir -p dist
	git archive --format=tar -o dist/sdk-go.tar HEAD
	go run ./internal/cmd/inspectartifact dist/sdk-go.tar
