.PHONY: migrate-seed imposters

migrate-seed: ## Create mocks data
	bash -c 'set -a; . ./build/local/.env; set +a; go run main.go dbseeder'

imposters: ## Imposters
	bash -c 'set -a; . ./build/local/.env; set +a; go run tests/mountebank/cmd/main.go'
