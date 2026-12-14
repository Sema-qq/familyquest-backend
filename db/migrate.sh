#!/bin/sh

set -eu

psql -v ON_ERROR_STOP=1 <<'SQL'
CREATE TABLE IF NOT EXISTS schema_migrations (
    version    TEXT PRIMARY KEY,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO schema_migrations (version)
SELECT '20261001180917_create_users_table.sql'
WHERE to_regclass('public.users') IS NOT NULL
ON CONFLICT DO NOTHING;

INSERT INTO schema_migrations (version)
SELECT '20261001180928_create_families_table.sql'
WHERE to_regclass('public.families') IS NOT NULL
ON CONFLICT DO NOTHING;

INSERT INTO schema_migrations (version)
SELECT '20261001180941_create_family_members_table.sql'
WHERE to_regclass('public.family_members') IS NOT NULL
ON CONFLICT DO NOTHING;

INSERT INTO schema_migrations (version)
SELECT '20261003231853_create_tasks_table.sql'
WHERE to_regclass('public.tasks') IS NOT NULL
ON CONFLICT DO NOTHING;

INSERT INTO schema_migrations (version)
SELECT '20261004165207_create_seasons_table.sql'
WHERE to_regclass('public.seasons') IS NOT NULL
ON CONFLICT DO NOTHING;

INSERT INTO schema_migrations (version)
SELECT '20261004165232_create_season_tasks_table.sql'
WHERE to_regclass('public.season_tasks') IS NOT NULL
ON CONFLICT DO NOTHING;

INSERT INTO schema_migrations (version)
SELECT '20261004165244_create_season_task_slots_table.sql'
WHERE to_regclass('public.season_task_slots') IS NOT NULL
ON CONFLICT DO NOTHING;

INSERT INTO schema_migrations (version)
SELECT '20261004165254_create_task_completions_table.sql'
WHERE to_regclass('public.task_completions') IS NOT NULL
ON CONFLICT DO NOTHING;

INSERT INTO schema_migrations (version)
SELECT '20261210120000_create_balances_and_shop.sql'
WHERE to_regclass('public.shop_products') IS NOT NULL
  AND to_regclass('public.wallet_transactions') IS NOT NULL
  AND EXISTS (
      SELECT 1
      FROM information_schema.columns
      WHERE table_schema = 'public'
        AND table_name = 'family_members'
        AND column_name = 'balance'
  )
ON CONFLICT DO NOTHING;
SQL

for migration in /migrations/*.sql; do
    version="$(basename "$migration")"
    applied="$(psql -At -v ON_ERROR_STOP=1 \
        -c "SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = '$version')")"

    if [ "$applied" = "t" ]; then
        echo "migration already applied: $version"
        continue
    fi

    echo "applying migration: $version"
    psql -v ON_ERROR_STOP=1 --single-transaction -f "$migration"
    psql -v ON_ERROR_STOP=1 \
        -c "INSERT INTO schema_migrations (version) VALUES ('$version')"
done
