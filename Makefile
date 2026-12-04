BINARY  := emu
MODULE  := github.com/stringdong/emu
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

.PHONY: build test test-e2e test-e2e-real lint clean install generate release-dry setup

build:
	go build -ldflags "-s -w -X $(MODULE)/cmd.Version=$(VERSION)" -o $(BINARY) .

test:
	go test -count=1 ./...

test-e2e:
	go test -count=1 -v ./e2e

test-e2e-real:
	go test -count=1 -v -run Real ./e2e

test-v:
	go test -v -count=1 ./...

lint:
	go vet ./...

generate:
	go generate ./...

release-dry:
	goreleaser release --snapshot --clean

clean:
	rm -f $(BINARY)
	rm -rf dist/

install: build
	mv $(BINARY) $(GOPATH)/bin/$(BINARY) 2>/dev/null || mv $(BINARY) $(HOME)/go/bin/$(BINARY)

setup:
	npm install
