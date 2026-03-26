.PHONY: install-deps local-deps-up local-deps-down local-run

up:  ## Поднять и запустить зависимости в контейнерах
	docker compose -f build/local/docker-compose.yml up --no-deps -d --build
	sleep 1
	make migrate-up camunda-deploy imposters

down:  ## Остановить и удалить зависимости
	docker compose -f build/local/docker-compose.yml down --remove-orphans

status:  ## Получить список контейнеров с текущими статусами и портами
	docker compose -f build/local/docker-compose.yml ps

run:  ## Запустить сервис
	bash -c 'set -a; . ./build/local/.env; set +a; go run main.go serve'
