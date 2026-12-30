# Fulgur Makefile

BIN := bin/fulgur

.PHONY: help build install test vet mcp clean pr-check

help:
	@echo "Available targets:"
	@echo "  make build     Compile Fulgur binary to $(BIN)"
	@echo "  make install   Install fulgur to GOPATH/bin"
	@echo "  make test      Run Go unit tests"
	@echo "  make vet       Run go vet static checks"
	@echo "  make mcp       Start stdio MCP server"
	@echo "  make clean     Remove build artifacts"
	@echo "  make pr-check  Run vet, test, and build"

build:
	@mkdir -p bin
	@go build -o $(BIN) .

install:
	@go install .

test:
	@go test -v ./...

vet:
	@go vet ./...

mcp:
	@go run . mcp

clean:
	@rm -rf bin coverage.out fulgur

pr-check: vet test build
	@echo "All Fulgur checks passed."
