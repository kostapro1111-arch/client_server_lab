.PHONY: proto build server client run tidy

export PATH := $(HOME)/.local/bin:$(PATH):$(shell go env GOPATH)/bin

proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/media.proto

tidy:
	go mod tidy

build: tidy
	go build -o bin/server ./cmd/server
	go build -o bin/client ./cmd/client

server:
	go run ./cmd/server

client:
	go run ./cmd/client
