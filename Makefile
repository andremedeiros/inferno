.DEFAULT_GOAL := all

GO_SOURCES = $(shell find . -name '*.go')
RESCRIPT_SOURCES = $(shell find ui/src -name '*.res')

inferno-collector: $(GO_SOURCES)
	go build -o inferno-collector ./internal/cmd/inferno-collector

inferno-ui: $(GO_SOURCES) ui/dist/index.html
	go build -o inferno-ui ./internal/cmd/inferno-ui

ui/dist/index.html: $(RESCRIPT_SOURCES)
	cd ui && npm run res:build && npm run build

ui/node_modules: ui/package-lock.json
	cd ui && npm install

test:
	go test ./... -v -coverprofile=coverage.out
.PHONY: test

lint:
	golangci-lint run ./...
.PHONY: lint

clean:
	rm -f inferno-collector inferno-ui
	rm -rf ui/src/*.mjs
	rm -f coverage.out
.PHONY: clean

all: inferno-collector inferno-ui
.PHONY: all
