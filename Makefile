.PHONY: up down restart logs test coverage swagger generate migrate seed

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
	@echo "=== Testing data-service ==="
	cd services/data-service && go test ./...
	@echo "=== Testing analytics-service ==="
	cd services/analytics-service && go test ./...

coverage:
	@echo "=== Coverage of business logic ==="
	@cd services/data-service && go test -coverprofile=coverage.out ./internal/services/dataService > /dev/null 2>&1 && \
		DATA=$$(go tool cover -func=coverage.out | grep total | awk '{print $$3}' | tr -d '%') && \
		echo "data-service:       $$DATA%" && \
	cd ../analytics-service && go test -coverprofile=coverage.out ./internal/services/analyticsService > /dev/null 2>&1 && \
		ANALYTICS=$$(go tool cover -func=coverage.out | grep total | awk '{print $$3}' | tr -d '%') && \
		echo "analytics-service:  $$ANALYTICS%" && \
		echo "" && \
		echo "Total (average):    $$(echo "scale=1; ($$DATA + $$ANALYTICS) / 2" | bc)%"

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
