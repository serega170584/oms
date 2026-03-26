.PHONY: camunda-deploy camunda-worker

camunda-deploy: ## Деплой процессов камунды
	bash -c 'set -a; . ./build/local/.env; set +a; go run main.go camunda-migrate'

camunda-worker: ## Запуск обработчика камунда тасок
	bash -c 'set -a; . ./build/local/.env; set +a; OMS_DEBUG_SERVER_LISTEN_PORT=8013 go run main.go camunda-worker'
