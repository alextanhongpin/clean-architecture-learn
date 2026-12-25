.PHONY: run test lint

run:
	go run ./cmd/server

test:
	go test -race ./...

lint:
	go vet ./...
	gofmt -l .
