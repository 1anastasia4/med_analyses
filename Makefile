.PHONY: up down test

up:
	docker compose up --build

down:
	docker compose down -v

test:
	docker run --rm -v $(PWD)/data-management:/app -w /app golang:1.22-alpine sh -c "go mod tidy && go test -cover ./internal/..."
	docker run --rm -v $(PWD)/analytics:/app -w /app golang:1.22-alpine sh -c "go mod tidy && go test -cover ./internal/..."
