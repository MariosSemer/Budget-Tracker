# Check to see if we can use ash, in Alpine images, or default to BASH.
SHELL_PATH = /bin/ash
SHELL = $(if $(wildcard $(SHELL_PATH)),/bin/ash,/bin/bash)

run:
	go build -o bin/api ./cmd/api
	./bin/api

build:
	go build ./...

tidy:
	go mod tidy
	go mod vendor

balance:
	go test ./internal/budget/ -v

#Imports chi
deps:
	go get github.com/go-chi/chi/v5
	go mod tidy
	go mod vendor