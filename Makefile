GO_SERVICES := backend/core-service backend/api-gateway

.PHONY: up down logs ps proto test test-race test-integration test-all frontend-build

up:
	docker compose up --build -d

down:
	docker compose down

logs:
	docker compose logs -f

ps:
	docker compose ps

proto:
	$(MAKE) -C proto tools generate

test:
	@for dir in $(GO_SERVICES); do \
		echo "==> $$dir"; \
		(cd $$dir && go test ./...) || exit 1; \
	done

test-race:
	@for dir in $(GO_SERVICES); do \
		echo "==> $$dir"; \
		(cd $$dir && go test -race ./...) || exit 1; \
	done

test-integration:
	cd backend/core-service && go test -tags=integration -count=1 ./...

test-all: test test-integration

frontend-build:
	cd frontend && npm ci && npm run build
