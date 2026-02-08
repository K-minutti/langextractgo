.PHONY: all build test lint clean tid

all: build test lint

build:
	go build ./...

test:
	go test -v ./... -race

lint:
	golangci-lint run ./...

clean:
	go clean
	rm -f langextractgo

tidy:
	go mod tidy
