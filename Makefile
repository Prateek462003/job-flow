.PHONY: run build migrate-up migrate-down docker-up docker-down

run:
	go run cmd/api/main.go

build:
	go build -o bin/api cmd/api/main.go

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

migrate-up:
	goose up

migrate-down:
	goose down

migrate-create:
	goose -dir migrations create $(name) sql

test:
	go test -v ./...

lint:
	golangci-lint run