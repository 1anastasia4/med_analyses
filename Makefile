.PHONY: up down restart logs test coverage swagger generate migrate seed

# Use 'docker compose' (Compose V2 plugin). Fallback to docker-compose if needed.
COMPOSE ?= docker compose

up:
	$(COMPOSE) build --no-cache
	$(COMPOSE) up -d

rebuild:
	$(COMPOSE) build --no-cache
	$(COMPOSE) up -d --force-recreate

down:
	$(COMPOSE) down -v

restart: down up

logs:
	$(COMPOSE) logs -f

test:
	go test ./...

coverage:
	@echo "=== Coverage of business logic (service packages) ==="
	go test -coverprofile=coverage.out \
		./services/data-service/internal/service/... \
		./services/analytics-service/internal/service/...
	@echo ""
	go tool cover -func=coverage.out | tail -15
	@echo ""
	@echo "Total business-logic coverage:"
	@go tool cover -func=coverage.out | grep total

swagger:
	bash ./scripts/generate-swagger.sh

generate:
	bash ./scripts/generate-proto.sh

migrate:
	@echo "Running migrations..."
	$(COMPOSE) exec -T postgres psql -U postgres -d labcontrol -c "SELECT 1" >/dev/null 2>&1 || (echo "Waiting for postgres..." && sleep 5)
	$(COMPOSE) exec -T postgres psql -U postgres -d labcontrol -f /docker-entrypoint-initdb.d/migrations/001_create_patients.sql
	$(COMPOSE) exec -T postgres psql -U postgres -d labcontrol -f /docker-entrypoint-initdb.d/migrations/002_create_reference_values.sql
	$(COMPOSE) exec -T postgres psql -U postgres -d labcontrol -f /docker-entrypoint-initdb.d/migrations/003_create_analyses.sql
	$(COMPOSE) exec -T postgres psql -U postgres -d labcontrol -f /docker-entrypoint-initdb.d/migrations/004_create_results.sql
	@echo "Migrations applied"

seed:
	$(COMPOSE) exec -T postgres psql -U postgres -d labcontrol -f /docker-entrypoint-initdb.d/seed/reference_values.sql
	@echo "Seed applied"
