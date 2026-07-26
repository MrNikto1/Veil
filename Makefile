.PHONY: build run test

build:
	go build -o bin/api ./cmd/api
	go build -o bin/bot ./cmd/bot

run-api:
	go run ./cmd/api

run-bot:
	go run ./cmd/bot

test:
	go test ./... -v

lint:
	golangci-lint run