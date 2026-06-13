.PHONY: run test build sqlc

run:
	go run ./cmd/server

test:
	go test ./...

build:
	go build ./cmd/server

sqlc:
	sqlc generate
