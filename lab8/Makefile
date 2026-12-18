.PHONY: tidy producer worker server up

tidy:
	go mod tidy

producer:
	go run ./cmd/producer

worker:
	go run ./cmd/worker

server:
	go run ./cmd/server

up:
	docker compose up -d
