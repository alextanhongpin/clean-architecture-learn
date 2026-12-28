# The oldest Go release we support: the latest patch of the version in go.mod.
OLDEST_GO := go1.25.14

POSTGRES_IMAGE := postgres:17
# Only for databases that this machine alone can reach.
POSTGRES_PASSWORD := postgres
DB_PORT ?= 5432
TEST_DB_PORT ?= 55432

# The code of the learning guide is a module of its own.
EXAMPLES := docs/guide/examples

.PHONY: run test test-postgres test-oldest db lint

run:
	go run ./cmd/server

test:
	go test -race ./...
	go -C $(EXAMPLES) test -race ./...

# Runs all tests, including those that need Postgres, against a new database in
# Docker. The container is removed afterwards, also after a failure or Ctrl+C.
# -count=1 because Go would reuse earlier results, although the database is new.
test-postgres:
	@set -eu; \
	container=$$(docker run --rm --detach --env POSTGRES_PASSWORD=$(POSTGRES_PASSWORD) \
		--publish 127.0.0.1:$(TEST_DB_PORT):5432 $(POSTGRES_IMAGE)); \
	trap 'docker rm --force --volumes "$$container" >/dev/null' EXIT; \
	trap 'exit 130' INT; \
	trap 'exit 143' TERM; \
	tries=0; \
	until docker exec "$$container" pg_isready --quiet --host 127.0.0.1; do \
		tries=$$((tries + 1)); \
		if [ $$tries -ge 60 ]; then echo "Postgres did not start within a minute" >&2; exit 1; fi; \
		sleep 1; \
	done; \
	export TEST_DATABASE_URL='postgres://postgres:$(POSTGRES_PASSWORD)@127.0.0.1:$(TEST_DB_PORT)/postgres?sslmode=disable'; \
	go test -race -count=1 ./...; \
	go -C $(EXAMPLES) test -race -count=1 ./...

test-oldest:
	GOTOOLCHAIN=$(OLDEST_GO) go test -race ./...
	GOTOOLCHAIN=$(OLDEST_GO) go -C $(EXAMPLES) test -race ./...

# Runs Postgres in the foreground, for use by hand. Ctrl+C stops it and removes
# its data.
db:
	@echo "Use it in another terminal:"
	@echo "  export DATABASE_URL='postgres://postgres:$(POSTGRES_PASSWORD)@127.0.0.1:$(DB_PORT)/postgres?sslmode=disable'"
	@echo "  make run"
	@echo "Or run the tests against it:"
	@echo '  TEST_DATABASE_URL="$$DATABASE_URL" make test'
	docker run --rm --env POSTGRES_PASSWORD=$(POSTGRES_PASSWORD) --publish 127.0.0.1:$(DB_PORT):5432 $(POSTGRES_IMAGE)

lint:
	go vet ./...
	go -C $(EXAMPLES) vet ./...
	@files=$$(gofmt -l .) || exit 1; \
	if [ -n "$$files" ]; then echo "run gofmt -w on:"; echo "$$files"; exit 1; fi
