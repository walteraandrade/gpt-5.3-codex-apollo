.PHONY: build test test-race test-coverage test-integration clean run

BINARY := apollo
CMD := ./cmd/apollo

build:
	go build -o bin/$(BINARY) $(CMD)

test:
	go test ./...

test-race:
	go test -race ./...

test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

test-integration:
	go test -tags=integration ./test/integration/...

run:
	go run $(CMD)

clean:
	rm -rf bin coverage.out
