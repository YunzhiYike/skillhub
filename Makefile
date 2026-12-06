WAILS ?= $(shell go env GOPATH)/bin/wails

.PHONY: setup server server-demo server-package desktop-dev desktop-build preview ui check test test-ui screenshots format

setup:
	go mod download
	go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
	npm --prefix apps/desktop/frontend ci
	go run ./scripts/prepare-assets
	go run ./scripts/icon
	cd apps/desktop && $(WAILS) generate module

server:
	go run ./apps/server

server-demo:
	SKILLHUB_SEED_EXAMPLES=1 go run ./apps/server

server-package:
	go run ./scripts/package-server

desktop-dev:
	cd apps/desktop && $(WAILS) dev

desktop-build:
	cd apps/desktop && $(WAILS) build -clean

preview:
	SKILLHUB_DESKTOP_DATA=$(CURDIR)/.data/desktop go run ./apps/desktop -preview

ui:
	npm --prefix apps/desktop/frontend run dev

test:
	go test ./...

check:
	go vet ./...
	go test ./...
	npm --prefix apps/desktop/frontend run build

test-ui:
	cd apps/desktop/frontend && npx playwright test

screenshots:
	node scripts/screenshots.mjs

format:
	gofmt -w apps contract internal
	cd apps/desktop/frontend && npm run format
