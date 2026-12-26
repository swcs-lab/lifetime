.PHONY: dev build run lint test verify run-backend-test

dev:
	cd web && npm run dev

build:
	./.agents/scripts/build_binary.sh

run: build
	./bin/lifetime

lint:
	cd web && npm run lint
	@if command -v golangci-lint >/dev/null 2>&1; then golangci-lint run; fi

test:
	CGO_ENABLED=0 go test ./...

verify:
	./.agents/scripts/verify.sh

run-backend-test:
	go run ./examples/backend-test
