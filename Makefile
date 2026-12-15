.PHONY: help build clean test bench eval lint deps tidy
.DEFAULT_GOAL := help

help:
	@echo "Usage: make <target>"
	@echo ""
	@echo "Targets:"
	@echo "  build        Build joe into ./bin"
	@echo "  clean        Remove the build output in ./bin"
	@echo "  test         Run all tests"
	@echo "  bench        Run benchmarks"
	@echo "  eval         Run the routing eval against a real decision model (PROFILE=<name>, default: default)"
	@echo "  lint         Run golangci-lint"
	@echo "  deps         Update dependencies"
	@echo "  tidy         Tidy go.mod"
	@echo ""
	@echo "CI runs on GitHub Actions (.github/workflows/ci.yml)."

build:
	go build -o bin/joe ./cmd

clean:
	rm -rf bin

test:
	go test -race ./...

bench:
	go test -bench=. ./...

PROFILE ?= default

eval:
	JOE_EVAL_PROFILE=$(PROFILE) go test -tags eval -count=1 -v ./evals/

lint:
	golangci-lint run

deps:
	go get -u ./...

tidy:
	go mod tidy
