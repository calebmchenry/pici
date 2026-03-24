VERSION ?= dev
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE ?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

LDFLAGS := -s -w \
	-X github.com/calebmchenry/pici/internal/version.Version=$(VERSION) \
	-X github.com/calebmchenry/pici/internal/version.Commit=$(COMMIT) \
	-X github.com/calebmchenry/pici/internal/version.Date=$(DATE)

SCHEMA_SRC := pici.schema.json
SCHEMA_EMBED := internal/schema/pici.schema.json

.PHONY: build dev test lint clean prepare-schema

prepare-schema:
	mkdir -p internal/schema
	cp $(SCHEMA_SRC) $(SCHEMA_EMBED)

build: prepare-schema
	npm run --prefix web build
	CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o pici ./cmd/pici

dev:
	npm run --prefix web dev

test: prepare-schema
	go test ./...
	npm run --prefix web test

lint:
	go vet ./...

clean:
	rm -f pici
	rm -f $(SCHEMA_EMBED)
	find web/dist -mindepth 1 ! -name '.gitkeep' ! -name 'index.html' -exec rm -rf {} +
