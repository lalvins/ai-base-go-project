BIN ?= bin/base-go-project
VERSION ?= dev
COVERAGE_THRESHOLD ?= 90
GO_PKGS := ./...

.PHONY: run build test coverage lint fmt tidy watch clean

run:
	go run ./cmd/base-go-project serve

build:
	go build -ldflags "-X main.version=$(VERSION)" -o $(BIN) ./cmd/base-go-project

test:
	go test -race -covermode=atomic -coverprofile=coverage.out $(GO_PKGS)
	@go tool cover -func=coverage.out | awk -v min=$(COVERAGE_THRESHOLD) '/^total:/ { sub(/%/, "", $$3); if ($$3 + 0 < min) { printf "total coverage %s%% is below %d%% threshold\n", $$3, min; exit 1 } }'
	@go tool cover -func=coverage.out | tail -1

coverage:
	go tool cover -html=coverage.out

lint:
	golangci-lint run

fmt:
	gofmt -l -w .
	golangci-lint fmt

tidy:
	go mod tidy
	go mod verify

watch:
	air

clean:
	rm -rf bin tmp coverage.out coverage.dir