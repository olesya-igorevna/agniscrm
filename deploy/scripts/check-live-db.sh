#!/usr/bin/env bash
# Проверка на живой БД (этап 2).
#
# Скрипт НЕ трогает основную базу (DATABASE_URL): весь цикл выполняется на
# отдельной тестовой базе, которую скрипт сам создаёт начисто.
#
# Последовательность:
#   1. поднимает PostgreSQL из deploy/docker-compose.yml и ждёт healthy;
#   2. пересоздаёт тестовую базу (drop + create), чтобы стартовать с чистого листа;
#   3. goose up на чистой базе -> goose down-to 0 -> повторный goose up;
#   4. go test -race ./... с TEST_DATABASE_URL этой же тестовой базы.
#
# Использование:
#   ./deploy/scripts/check-live-db.sh
#
# Требования:
#   - docker (с запущенным демоном/движком);
#   - goose в PATH (иначе ставится через go install, см. README);
#   - Go 1.26+.

set -euo pipefail

# --- Настройки (можно переопределить через переменные окружения) ------------
# Основная база (DATABASE_URL) скриптом не изменяется.
DATABASE_URL="${DATABASE_URL:-postgres://agnis:agnis@localhost:5432/agnis?sslmode=disable}"

# Параметры тестовой базы. Совпадают с deploy/docker-compose.yml по умолчанию.
POSTGRES_USER="${POSTGRES_USER:-agnis}"
POSTGRES_PASSWORD="${POSTGRES_PASSWORD:-agnis}"
POSTGRES_PORT="${POSTGRES_PORT:-5432}"
TEST_DB_NAME="${TEST_DB_NAME:-agnis_test}"

COMPOSE_FILE="deploy/docker-compose.yml"
CONTAINER_NAME="agnis-db"

# URL отдельной тестовой базы.
TEST_URL="postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@localhost:${POSTGRES_PORT}/${TEST_DB_NAME}?sslmode=disable"

# --- Рабочий каталог: корень репозитория -----------------------------------
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"

echo "==> Каталог проекта: $ROOT"

# --- 1. Поднимаем БД ---------------------------------------------------------
echo "==> Поднимаю PostgreSQL ($COMPOSE_FILE) ..."
docker compose -f "$COMPOSE_FILE" up -d

echo "==> Жду, пока контейнер $CONTAINER_NAME станет healthy ..."
for i in $(seq 1 60); do
    status="$(docker inspect -f '{{.State.Health.Status}}' "$CONTAINER_NAME" 2>/dev/null || echo 'missing')"
    if [ "$status" = "healthy" ]; then
        echo "==> БД готова (healthy)."
        break
    fi
    if [ "$i" -eq 60 ]; then
        echo "!! Контейнер не стал healthy за 120 секунд." >&2
        docker compose -f "$COMPOSE_FILE" ps >&2
        exit 1
    fi
    sleep 2
done

# --- 2. Пересоздаём тестовую базу (основную не трогаем) ----------------------
echo "==> Пересоздаю тестовую базу '$TEST_DB_NAME' (основная '$DATABASE_URL' не затрагивается) ..."
docker exec "$CONTAINER_NAME" psql -U "$POSTGRES_USER" -d postgres -v ON_ERROR_STOP=1 \
    -c "DROP DATABASE IF EXISTS \"$TEST_DB_NAME\" WITH (FORCE);" \
    -c "CREATE DATABASE \"$TEST_DB_NAME\";"

# --- 3. Цикл миграций Goose на тестовой базе ---------------------------------
echo "==> Миграции: goose up (чистая база) ..."
goose -dir migrations postgres "$TEST_URL" up

echo "==> Миграции: goose down-to 0 (полный откат) ..."
goose -dir migrations postgres "$TEST_URL" down-to 0

echo "==> Миграции: повторный goose up ..."
goose -dir migrations postgres "$TEST_URL" up

echo "==> Статус миграций:"
goose -dir migrations postgres "$TEST_URL" status

# --- 4. Тесты с -race на тестовой базе ---------------------------------------
# -count=1 отключает кеш тестов: интеграционные тесты реально выполнятся.
echo "==> go test -race ./... (с TEST_DATABASE_URL=$TEST_URL) ..."
TEST_DATABASE_URL="$TEST_URL" go test -race -count=1 ./...

echo
echo "Готово: тестовая база '$TEST_DB_NAME' создана, миграции up/down/up прошли,"
echo "тесты с -race зелёные. Основная база не изменялась."
