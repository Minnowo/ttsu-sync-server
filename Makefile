
VERSION := $(shell git describe --tags --abbrev=0)
COMMIT  := $(shell git rev-parse --verify HEAD)
DATE    := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

LDFLAGS := -s -w
LDFLAGS += -X main.BuildMode=prod
LDFLAGS += -X main.BuildDate=$(DATE)
LDFLAGS += -X main.BuildCommit=$(COMMIT)
LDFLAGS += -X main.BuildVersion=$(VERSION)

TAGS    := netgo osusergo

SITE_SRC := ./main.go
SITE_DST := ./main.o
UI_DIR   := ./src/ui/client

format:
	gofmt -w -s .
	goimports -w .

test: format
	go test ./...

test-race: format
	go test -race ./... -v

test-verbose: format
	go test ./... -v

test-clean: format
	go clean -testcache

build-site:
	go build -ldflags "$(LDFLAGS)" -tags="$(TAGS)" -o $(SITE_DST) $(SITE_SRC)

build-site-windows:
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build \
		-ldflags "$(LDFLAGS)" \
		-tags="$(TAGS)" \
		-o $(SITE_DST).exe \
		$(SITE_SRC)

build-ui:
	cd $(UI_DIR) && npm run build

run: format build-ui
	LOG_LEVEL=debug go run $(SITE_SRC) run


