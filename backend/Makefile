.PHONY: run build test migrate rollback seed swagger lint fmt clean docker-up docker-down

# Variables
APP_NAME=go-enterprise-monolith
MAIN_PATH=cmd/api/main.go
BUILD_DIR=bin

run:
	go run $(MAIN_PATH)

build:
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)

test:
	go test -v ./...

migrate:
	go run $(MAIN_PATH) -migrate=up

rollback:
	go run $(MAIN_PATH) -migrate=down

seed:
	go run $(MAIN_PATH) -seed=true

swagger:
	swag init -g $(MAIN_PATH) -o docs/

lint:
	golangci-lint run

fmt:
	go fmt ./...

clean:
	rm -rf $(BUILD_DIR)
	rm -rf docs/swagger.*

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down
