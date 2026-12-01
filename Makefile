.PHONY: setup build-api dev test lint build bench e2e serve fuzz

ROOT := $(abspath $(dir $(lastword $(MAKEFILE_LIST))))
API_BIN := $(ROOT)/backend/bin/server

setup:
	cd $(ROOT)/backend && go mod tidy
	cd $(ROOT)/frontend && npm ci
	cd $(ROOT)/frontend && npx playwright install chromium

# Always invoke go build; Go's build cache keeps it incremental after source edits.
build-api:
	cd $(ROOT)/backend && go build -o bin/server ./cmd/server

# Rebuild API, run binary in background, Vite in foreground.
# Ctrl+C / EXIT kills the API PID so ports are released.
# Start the absolute binary without `cd && cmd &` so $! is the server, not a shell.
dev: build-api
	@$(API_BIN) -data $(ROOT)/sample_listings.json -as-of 2026-09-05 & echo $$! > $(ROOT)/.api.pid
	@sleep 0.3
	@if ! kill -0 `cat $(ROOT)/.api.pid` 2>/dev/null; then echo "API failed to start"; rm -f $(ROOT)/.api.pid; exit 1; fi
	@trap 'pid=`cat $(ROOT)/.api.pid 2>/dev/null`; if [ -n "$$pid" ]; then kill $$pid 2>/dev/null; wait $$pid 2>/dev/null; fi; rm -f $(ROOT)/.api.pid' EXIT INT TERM; \
		cd $(ROOT)/frontend && npm run dev

test:
	cd $(ROOT)/backend && go test -race -cover ./...
	cd $(ROOT)/frontend && npm test

lint:
	cd $(ROOT)/backend && test -z "$$(gofmt -l cmd internal)"
	cd $(ROOT)/backend && go vet ./...
	cd $(ROOT)/frontend && npm run lint

build: build-api
	cd $(ROOT)/frontend && npm run build

bench:
	cd $(ROOT)/backend && go test -bench=Search -benchmem -count=5 ./internal/listing

fuzz:
	cd $(ROOT)/backend && go test -fuzz=FuzzParseSearchParams -fuzztime=5s ./internal/api
	cd $(ROOT)/backend && go test -fuzz=FuzzPageBounds -fuzztime=5s ./internal/listing

e2e:
	cd $(ROOT)/frontend && npm run test:e2e

serve: build
	cd $(ROOT)/backend && ./bin/server -data $(ROOT)/sample_listings.json -as-of 2026-09-05 -static $(ROOT)/frontend/dist
