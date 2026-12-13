MIGRATIONS_DIR := db/migrations
SEEDS_DIR := db/seeds

.PHONY: migrate-new openapi seed-screenshots
migrate-new:
	@test -n "$(name)" || (echo "usage: make migrate-new name=create_user_table" && exit 1)
	@mkdir -p $(MIGRATIONS_DIR)
	@touch "$(MIGRATIONS_DIR)/$$(date +%Y%m%d%H%M%S)_$(name).sql"

openapi:
	@docker compose up swagger-ui

seed-screenshots:
	@docker compose exec -T postgres psql -U familyquest -d familyquest < $(SEEDS_DIR)/coursework_screenshots.sql
