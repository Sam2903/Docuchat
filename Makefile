.PHONY: run build tidy test up down

run:
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

tidy:
	go mod tidy

test:
	go test ./...

up:
	docker compose up -d

down:
	docker compose down
