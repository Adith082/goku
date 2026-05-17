# Makefile
.PHONY: build run test lint clean

build:
	go build -o bin/goku ./...

run:
	go run . -i $(FILE) -o $(FMT)

test:
	go test ./... -v -race

lint:
	golangci-lint run ./...

clean:
	rm -rf bin/