GO_SOURCES = $(shell find . -name '*.go')
ELM_SOURCES = $(shell find ui/src -name '*.elm')

inferno-collector: $(GO_SOURCES)
	go build -o inferno-collector ./internal/cmd/inferno-collector

inferno-ui: $(GO_SOURCES) ui/elm.js ui/index.html
	go build -o inferno-ui ./internal/cmd/inferno-ui

ui/elm.js: $(ELM_SOURCES)
	cd ui && elm make src/Main.elm --output=elm.js --optimize

test:
	go test ./... -v -coverprofile=coverage.out
.PHONY: test
