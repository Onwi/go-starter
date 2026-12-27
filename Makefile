.PHONY: generate install build unit-tests integration-tests clean

TEST_DATABASE_URL := postgres://app:app@127.0.0.1:5433/app_test?sslmode=disable

generate: ## Generate Ent code and sync dependencies
	go generate ./ent
	go mod tidy

install: generate ## Install the server binary into your Go bin folder
	go install ./cmd/server

build: generate ## Build the server into ./bin
	go build -o bin/server ./cmd/server

unit-tests: ## No database needed
	go test ./internal/api/...

integration-tests: generate ## Needs Docker
	docker compose --profile test up -d --wait db-test
	TEST_DATABASE_URL="$(TEST_DATABASE_URL)" go test -tags=integration -count=1 ./internal/store/...; \
	status=$$?; docker compose --profile test rm -sf db-test; exit $$status

clean: ## Remove built binaries
	rm -rf bin
