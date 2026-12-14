.PHONY: format run-dev run-test db-generate

format:
	@gofmt -w .
	@echo "Code base formatted"

run-dev: format
	@echo "Running the application in development mode..."
	@go run cmd/api/main.go

run-test: format
	@echo "Test running..."
	@go test -v ./...

db-generate:
	@echo "generating sql queries"
	@sqlc generate