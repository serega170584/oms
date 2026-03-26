.PHONY: migrate-up

migrate-up: ## Apply migrations
	bash -c 'set -a; . ./build/local/.env; set +a; go run main.go migrate up'