.PHONY: fmt fmt-check lint test

fmt:
	gofmt -w .

fmt-check:
	@test -z "$$(gofmt -l .)" || (echo "Unformatted files:"; gofmt -l .; exit 1)

lint:
	golangci-lint run

test:
	go test ./... -race -cover
