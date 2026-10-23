.PHONY: help fmt check test vet hooks test-hooks test-integration swagger

help:
	@printf '%s\n' \
	  'make fmt              Format all Go files and go.mod' \
	  'make check            Check formatting, run tests and go vet' \
	  'make hooks            Enable repository Git hooks locally' \
	  'make test-hooks       Test Git hooks in an isolated repository' \
	  'make test-integration Run tests with a temporary PostgreSQL and race detector' \
	  'make swagger          Regenerate the OpenAPI specification'

fmt:
	gofmt -w .
	go mod edit -fmt

check:
	bash scripts/check.sh

test:
	TEST_DATABASE_URL= go test ./...

vet:
	go vet ./...

hooks:
	bash scripts/install-hooks.sh

test-hooks:
	bash scripts/test-hooks.sh

test-integration:
	bash scripts/test-integration.sh -race

swagger:
	python3 scripts/generate-openapi.py
