# agniscrm
Лёгкая self-hosted CRM для малого бизнеса

Этап 2: хранение контактов переведено с моков в PostgreSQL (sqlx + драйвер
`lib/pq`), добавлены миграции Goose, `context.Context` прокинут через все слои
(`handler → usecase → storage`).

## Запуск локально

Нужен Go 1.26 или новее и PostgreSQL 16.

### 1. Поднять PostgreSQL через Docker Compose

```sh
docker compose -f deploy/docker-compose.yml up -d
```

Поднимется контейнер `agnis-db` (образ `postgres:16-alpine`): пользователь,
пароль и база — `agnis`, порт `5432`, именованный том `pgdata` для сохранности
данных и healthcheck через `pg_isready`. Проверка готовности:

```sh
docker compose -f deploy/docker-compose.yml ps
# ожидаем: agnis-db  Up (healthy)
```

Остановить (данные тома сохраняются): `docker compose -f deploy/docker-compose.yml down`
Удалить и данные: `... down -v`.

### 2. Применить миграции Goose

```sh
export DATABASE_URL="postgres://agnis:agnis@localhost:5432/agnis?sslmode=disable"
goose -dir migrations postgres "$DATABASE_URL" up
```

Миграции: `migrations/00001_init.sql` (схема) и `migrations/00002_seed.sql`
(начальные данные приложения А). Статус и откат:

```sh
goose -dir migrations postgres "$DATABASE_URL" status
goose -dir migrations postgres "$DATABASE_URL" down   # откатить последнюю
goose -dir migrations postgres "$DATABASE_URL" up     # применить заново
```

> `goose` ставится через `go install github.com/pressly/goose/v3/cmd/goose@latest`
> и кладётся в `~/go/bin`. Если `~/go/bin` нет в `PATH`, добавь
> `export PATH="$PATH:$HOME/go/bin"` в `~/.zshrc`.

### 3. Запустить сервер

```sh
export DATABASE_URL="postgres://agnis:agnis@localhost:5432/agnis?sslmode=disable"
go run ./cmd/server
```

Адрес по умолчанию: `http://localhost:8080`.
`HTTP_ADDR` — адрес прослушивания (например, `:8090`),
`GIN_MODE` — режим Gin (`debug`, `release`, `test`),
`DB_TIMEOUT` — таймаут запроса к базе (по умолчанию `3s`).
`DATABASE_URL` обязательна: без неё сервер завершится с ошибкой.

### Проверки кода

```sh
go fmt ./...
go vet ./...
go build ./...
go test -race ./...
```

## Интеграционные тесты с PostgreSQL

Тесты хранилища PostgreSQL (`internal/storage/postgres`) запускаются только при
заданной `TEST_DATABASE_URL`, иначе пропускаются (`t.Skip`). База при этом должна
быть поднята, а миграции применены (шаги 1–2 выше).

```sh
export TEST_DATABASE_URL="postgres://agnis:agnis@localhost:5432/agnis?sslmode=disable"
go test -race ./...
```

Проверка «на живой БД» одной командой (БД → миграции up/down/up → тесты):

```sh
./deploy/scripts/check-live-db.sh
```

Скрипт работает на **отдельной тестовой базе** `agnis_test` (создаётся и
пересоздаётся начисто), поэтому основную базу `agnis` не затрагивает.

## Методы контактов

| Метод | Путь | Успешный ответ |
| --- | --- | --- |
| GET | `/health` | 200, `{"status":"ok"}` |
| GET | `/api/v1/contacts` | 200, `{"items":[...],"total":3}` |
| GET | `/api/v1/contacts/{id}` | 200, карточка |
| POST | `/api/v1/contacts` | 201, созданная карточка |
| POST | `/api/v1/contacts/{id}/update` | 200, изменённая карточка |
| POST | `/api/v1/contacts/{id}/delete` | 200, `{"id":4,"deleted":true}` |

Изменение принимает **все редактируемые поля**, как создание: пропущенные
необязательные поля сбрасываются. Это полная замена, а не частичное обновление.
Серверные поля (`id`, даты) игнорируются в запросе. Список отсортирован по id.
Необязательные строки возвращаются как `""`, компания — как `null`, теги — как `[]`.

Пример создания:

```sh
curl -i http://localhost:8080/api/v1/contacts \
  -H 'Content-Type: application/json' \
  -d '{"first_name":"Арина","telegram":"arina_test","tags":["лид","лид"]}'

curl -i http://localhost:8080/api/v1/contacts/4

curl -i http://localhost:8080/api/v1/contacts/4/update \
  -H 'Content-Type: application/json' \
  -d '{"first_name":"Арина","phone":"+79990000000"}'

curl -i -X POST http://localhost:8080/api/v1/contacts/4/delete
```

Пример рассчитан на свежий запуск: первые три контакта — из приложения А ТЗ.
Полная подборка запросов и ошибок: [docs/contacts.http](docs/contacts.http).

## Проверки данных

Проверяются длины в символах (включая кириллицу), формат телефона/email/Telegram,
хотя бы один способ связи, до 10 тегов по 1–30 символов. Теги очищаются от
пробелов и повторов с сохранением порядка. Telegram получает префикс `@`.
Отсутствующий `owner_id` заменяется на 1; явный 0 отклоняется.

Ошибки возвращаются в виде `{"error":{"code":"...","message":"..."}}`.
При `validation_error` добавляется `details`: массив `{field,message}`.
Проверки связей возвращают 400, несуществующая карточка — 404,
удаление используемого контакта — 409, неверный метод — 405.

## Подключение к общему приложению

`Handler.Register` подключает методы контактов к общему Gin-router.
`usecase.ContactRepository` задаёт интерфейс хранилища; его реализуют
`storage/memory` (мок, для модульных тестов) и `storage/postgres` (sqlx).
Фасад `storage.Storage` делегирует PostgreSQL, когда подключение задано.

Проверка существования связанных сущностей (`company_id`, `owner_id`) и запрет
удаления используемого контакта на этапе 2 выполняются ограничениями PostgreSQL
(внешние ключи `ON DELETE RESTRICT`); ошибки БД переводятся в доменные в
`storage/postgres/errors.go` (таблица 9.1 ТЗ).

В приложении А ТЗ у Сергея Лебедева (id=3) отсутствует способ связи.
Начальная запись перенесена как в ТЗ; при её изменении требуется указать
хотя бы один способ связи.

## Запуск в Docker

Нужен запущенный Docker (например, Docker Desktop). Устанавливать Go на
компьютер для этого запуска не требуется.

```sh
docker build -t agniscrm .
docker run --rm -p 8080:8080 agniscrm
```

Проверка из другого терминала:

```sh
curl http://localhost:8080/health
curl http://localhost:8080/api/v1/contacts
```

По умолчанию контейнер слушает `:8080`, Gin работает в режиме `release`.
Чтобы поменять внешний порт, достаточно `-p 8090:8080`.
Если меняется порт сервера внутри контейнера, нужно изменить и `HTTP_ADDR`,
и соответствие портов:

```sh
docker run --rm -p 8090:8090 -e HTTP_ADDR=:8090 agniscrm
```

Dockerfile собирает `cmd/server` на Go 1.26, затем переносит готовый сервер
и корневые сертификаты в отдельный образ без компилятора. Сервер запускается
от непривилегированного пользователя. В контекст сборки попадают только
`cmd/`, `internal/`, `go.mod`, `go.sum` и файлы сборки; `.env` исключены.
Для запуска приложения из контейнера требуется DATABASE_URL с адресом
доступной PostgreSQL; миграции применяются отдельно.

