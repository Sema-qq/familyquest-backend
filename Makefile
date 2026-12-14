MIGRATIONS_DIR := db/migrations
SEEDS_DIR := db/seeds

.PHONY: migrate-new openapi seed-screenshots seed-initial-tasks
migrate-new:
	@test -n "$(name)" || (echo "usage: make migrate-new name=create_user_table" && exit 1)
	@mkdir -p $(MIGRATIONS_DIR)
	@touch "$(MIGRATIONS_DIR)/$$(date +%Y%m%d%H%M%S)_$(name).sql"

openapi:
	@docker compose up swagger-ui

seed-screenshots:
	@docker compose exec -T postgres psql -U familyquest -d familyquest < $(SEEDS_DIR)/coursework_screenshots.sql

seed-initial-tasks:
	@test -n "$(owner_login)" || (echo "usage: make seed-initial-tasks owner_login=parent_login" && exit 1)
	@docker compose exec -T postgres psql -v owner_login="$(owner_login)" -U familyquest -d familyquest < $(SEEDS_DIR)/initial_tasks.sql
