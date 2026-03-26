.PHONY: full-up

full-up: up migrate-up migrate-seed imposters camunda-deploy ## Up full environment in docker