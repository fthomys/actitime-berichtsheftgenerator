BINARY := berichtsheft
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -X main.version=$(VERSION)

.PHONY: build test vet tidy run pdf all remind check docker-build compose-up compose-logs clean

build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(BINARY) .

test:
	go test ./...

vet:
	go vet ./...

tidy:
	go mod tidy

run:
	go run . --once

pdf:
	go run . --pdf

all:
	go run . --all

remind:
	go run . --remind

check:
	go run . --check

docker-build:
	docker compose build

compose-up:
	docker compose up -d

compose-logs:
	docker compose logs -f

clean:
	rm -f $(BINARY)
