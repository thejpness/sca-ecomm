SHELL := /bin/bash

.PHONY: up down logs api web migrate status

up:
	docker compose up -d --build

down:
	docker compose down -v

logs:
	docker compose logs -f --tail=100

api:
	docker compose exec api /app/api

migrate:
	# run migrations using goose via the api container
	docker compose exec api sh -lc 'goose -dir /app/migrations postgres "$$DATABASE_URL" up'

status:
	docker compose exec api sh -lc 'goose -dir /app/migrations postgres "$$DATABASE_URL" status'

webdev:
	docker compose logs -f web
