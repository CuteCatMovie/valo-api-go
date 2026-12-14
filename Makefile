-include .env
export

.PHONY: up down run db schema

up:
	docker compose up -d --wait

down:
	docker compose down

run:
	go run .

db:
	docker compose exec db mysql --default-character-set=utf8mb4 -u$(MYSQL_USER) -p$(MYSQL_PASSWORD) $(MYSQL_DATABASE)

schema:
	docker compose exec -T db mysql --default-character-set=utf8mb4 -u$(MYSQL_USER) -p$(MYSQL_PASSWORD) $(MYSQL_DATABASE) < schema.sql
