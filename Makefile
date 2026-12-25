# The oldest Go release we support: the latest patch of the version in go.mod.
OLDEST_GO := go1.25.14

.PHONY: run test test-oldest lint

run:
	go run ./cmd/server

test:
	go test -race ./...

test-oldest:
	GOTOOLCHAIN=$(OLDEST_GO) go test -race ./...

lint:
	go vet ./...
	gofmt -l .
