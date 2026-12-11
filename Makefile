.PHONY: gateway-test gateway-build gateway-run docker-up docker-down

gateway-test:
	cd gateway && go test -v -race ./...

gateway-build:
	cd gateway && go build -o bin/dockbridge-gateway ./cmd/dockbridge-gateway

gateway-run:
	cd gateway && DOCKBRIDGE_RULES_PATH=../rules/wecom-5.0.x.json go run ./cmd/dockbridge-gateway

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down
