APP := bin/appointmenthub
VERSION ?= dev
LDFLAGS := -X main.version=$(VERSION)

.PHONY: all web web-install build test integration lint fmt run migrate-up migrate-down migrate-status ci clean

all: build

web-install:
	cd web && npm ci

web:
	cd web && npm run check && npm run build

build: web
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(APP) ./cmd/appointmenthub

test:
	go test ./...

integration:
	@test -n "$$TEST_DATABASE_URL" || (echo 'TEST_DATABASE_URL is required (PostgreSQL); SQLite is not a substitute' >&2; exit 1)
	go test -count=1 ./internal/database ./internal/migrate

lint:
	@files=$$(gofmt -l cmd internal migrations web/embed.go); \
	if [ -n "$$files" ]; then echo "unformatted files: $$files"; exit 1; fi
	go vet ./...

fmt:
	gofmt -w cmd internal migrations web/embed.go

run:
	go run ./cmd/appointmenthub serve

migrate-up:
	go run ./cmd/appointmenthub migrate up

migrate-down:
	go run ./cmd/appointmenthub migrate down

migrate-status:
	go run ./cmd/appointmenthub migrate status

ci:
	./scripts/ci.sh

clean:
	rm -rf bin
