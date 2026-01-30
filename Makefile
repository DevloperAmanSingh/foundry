.PHONY: build run migrate dev

build:
	go build -o bin/foundry cmd/foundry/main.go

run:
	go run cmd/foundry/main.go

migrate:
	go run cmd/migrate/main.go

# optional local dev convenience
# dev:
# 	docker compose -f docker/docker-compose.yml up -d postgres redis traefik
