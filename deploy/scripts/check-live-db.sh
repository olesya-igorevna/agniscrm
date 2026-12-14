#!/usr/bin/env bash

# Скрипт последовательно:
#   1. поднимает PostgreSQL из deploy/docker-compose.yml и ждёт healthy;
#   2. прогоняет цикл миграций Goose: down до 0 -> повторный up;
#   3. запускает go test -race ./... с TEST_DATABASE_URL на живой базе.

# Требования:
#   - docker (с запущенным демоном/движком);
#   - goose в PATH (иначе ставится через go install, см. README);
#   - Go 1.26+.

set -euo pipefail

# --- Настройки (можно переопределить через переменные окружения) ------------
DATABASE_URL="${DATABASE_URL:-postgres://agnis:agnis@localhost:5432/agnis?sslmode=disable}"
TEST_DATABASE_URL="${TEST_DATABASE_URL:-$DATABASE_URL}"
COMPOSE_FILE="deploy/docker-compose.yml"
CONTAINER_NAME="agnis-db"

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

# --- 2. Цикл миграций Goose --------------------------------------------------
echo "==> Миграции: goose down-to 0 (полный откат) ..."
goose -dir migrations postgres "$DATABASE_URL" down-to 0

echo "==> Миграции: goose up (повторное применение) ..."
goose -dir migrations postgres "$DATABASE_URL" up

echo "==> Статус миграций:"
goose -dir migrations postgres "$DATABASE_URL" status

# --- 3. Тесты с -race на живой БД -------------------------------------------
# -count=1 отключает кеш тестов: интеграционные тесты реально выполнятся.
echo "==> go test -race ./... (с TEST_DATABASE_URL) ..."
TEST_DATABASE_URL="$TEST_DATABASE_URL" go -C "$ROOT/backend" test -race -count=1 ./...

echo
echo "Готово: БД поднята, миграции down/up прошли, тесты с -race зелёные."
