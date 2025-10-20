.PHONY: run test build lambda-zip docker-up docker-down

run:
	APP_ENV=dev HTTP_PORT=8080 go run ./cmd/auth-service

test:
	go test ./...

build:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o ./bin/server ./cmd/auth-service

lambda-zip: build
	cd bin && zip -9 auth.zip server

docker-up:
	docker compose up -d

docker-down:
	docker compose down -v