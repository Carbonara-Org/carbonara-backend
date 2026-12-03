.PHONY: setup up down build restart logs migrate seed clean ps timezone verify-tz swag swag-check

# Pinned so CI and local runs produce identical output.
SWAG_VERSION ?= v1.16.6

setup:
	@echo "Setting up configuration files..."
	@if [ ! -f config/config.json ]; then \
		cp config/config.example.json config/config.json; \
		echo "Created config/config.json from example."; \
	else \
		echo "config/config.json already exists, skipping."; \
	fi
	@echo "Setup complete! You can now run 'make up'."

build:
	@echo "Building Docker containers..."
	docker compose build

up:
	@echo "Starting services in detached mode..."
	docker compose up -d
	@echo "Checking services status..."
	@docker compose ps
	@echo "To view logs, run 'make logs'."

down:
	@echo "Stopping and removing containers..."
	docker compose down

restart: down up

logs:
	@echo "Tailing application logs..."
	docker compose logs -f app

migrate:
	@echo "Running database migrations..."
	docker compose exec app ./carbonara-backend migrate

seed:
	@echo "Running database seeders (psql)..."
	docker compose exec -w /app/seeders -T app sh -c \
		'PGPASSWORD=$${APP_POSTGRES_PASSWORD} psql -h $${APP_POSTGRES_HOST} \
		 -p $${APP_POSTGRES_PORT} -U $${APP_POSTGRES_USER} \
		 -d $${APP_POSTGRES_DB} -v ON_ERROR_STOP=1 -f runall.sql'

ps:
	docker compose ps

# Regenerate the OpenAPI document from handler annotations, then run the
# post-processor that injects per-endpoint response examples.
# NOTE: `docs/embed.go` is hand-written and is NOT touched by swag init.
swag:
	@echo "Regenerating swagger docs..."
	@command -v swag >/dev/null 2>&1 || go install github.com/swaggo/swag/cmd/swag@$(SWAG_VERSION)
	swag init -g cmd/serve.go --parseDependency --parseInternal \
		-o docs --outputTypes go,json,yaml
	@echo "Post-processing response examples..."
	go run ./tools/swaggerpost
	@echo "Done -> docs/swagger.{json,yaml}, docs/docs.go"

# CI guard: fail if the committed swagger is out of date with the annotations.
swag-check:
	@$(MAKE) --no-print-directory swag >/dev/null
	@git diff --quiet -- docs/ || { \
		echo "ERROR: swagger docs are stale. Run 'make swag' and commit docs/."; \
		git --no-pager diff --stat -- docs/; \
		exit 1; \
	}

timezone:
	@echo "Pinning Postgres session timezone to Asia/Jakarta..."
	@docker compose exec -T db psql -U postgres -d carbonara \
		-c "ALTER DATABASE carbonara SET timezone TO 'Asia/Jakarta';"
	@docker compose exec -T db psql -U postgres -d carbonara -c "SHOW timezone;"

verify-tz:
	@echo "TZ inside app container:"
	@docker compose exec -T app sh -c 'echo "TZ=$$TZ"; ls -l /usr/share/zoneinfo/Asia/Jakarta'
	@echo "TZ inside db container:"
	@docker compose exec -T db sh -c 'echo "TZ=$$TZ"; psql -U postgres -d carbonara -c "SHOW timezone;"'

clean:
	@echo "Stopping and removing containers, networks, and volumes..."
	docker compose down -v
