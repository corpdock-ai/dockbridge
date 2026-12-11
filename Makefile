.PHONY: gateway-test gateway-build gateway-run web-install web-dev web-build docker-up docker-down

gateway-test:
	cd gateway && go test -v -race ./...

gateway-build:
	cd gateway && go build -o bin/dockbridge-gateway ./cmd/dockbridge-gateway

gateway-run:
	cd gateway && DOCKBRIDGE_RULES_PATH=../rules/wecom-5.0.x.json DOCKBRIDGE_WEB_DIR=../web/dist go run ./cmd/dockbridge-gateway

pg-up:
	docker compose up -d dockbridge-postgres

gateway-run-pg:
	cd gateway && DOCKBRIDGE_DSN="postgres://dockbridge:dockbridge@127.0.0.1:5439/dockbridge?sslmode=disable" DOCKBRIDGE_RULES_PATH=../rules/wecom-5.0.x.json DOCKBRIDGE_WEB_DIR=../web/dist go run ./cmd/dockbridge-gateway

web-install:
	cd web && npm install

web-dev:
	cd web && npm run dev

web-build:
	cd web && npm run build

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down
