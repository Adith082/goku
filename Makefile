.PHONY: build run test lint clean db-up db-down migrate

build:
	go build -o bin/goku ./...

test:
	go test ./... -v -race

lint:
	golangci-lint run ./...

clean:
	rm -rf bin/

# Database
db-up:
	docker compose up -d

db-down:
	docker compose down

migrate:
	go run migrations/migrate.go up

migrate-down:
	go run migrations/migrate.go down