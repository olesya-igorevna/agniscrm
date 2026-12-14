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
go -C backend run ./cmd/server
```

Адрес по умолчанию: `http://localhost:8080`.
`HTTP_ADDR` — адрес прослушивания (например, `:8090`),
`GIN_MODE` — режим Gin (`debug`, `release`, `test`),
`DB_TIMEOUT` — таймаут запроса к базе (по умолчанию `3s`).
`DATABASE_URL` обязательна: без неё сервер завершится с ошибкой.

### Проверки кода

```sh
go -C backend fmt ./...
go -C backend vet ./...
go -C backend build ./...
go -C backend test -race ./...
```

## Интеграционные тесты с PostgreSQL

Тесты хранилища PostgreSQL (`internal/storage/postgres`) запускаются только при
заданной `TEST_DATABASE_URL`, иначе пропускаются (`t.Skip`). База при этом должна
быть поднята, а миграции применены (шаги 1–2 выше).

```sh
export TEST_DATABASE_URL="postgres://agnis:agnis@localhost:5432/agnis?sslmode=disable"
go -C backend test -race ./...
```

Проверка «на живой БД» одной командой (БД → миграции down/up → тесты):

```sh
./deploy/scripts/check-live-db.sh
```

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
`backend/cmd/`, `backend/internal/`, `backend/go.mod`, `backend/go.sum` и файлы сборки; `.env` исключены.
Для запуска приложения из контейнера требуется DATABASE_URL с адресом
доступной PostgreSQL; миграции применяются отдельно.

## Компании на PostgreSQL

CRUD компаний использует основу PostgreSQL из принятого PR #6. Схема `companies` уже есть в миграции `00001_init.sql`;
дополнительных миграций для этого CRUD не требуется.

Порядок запуска с базой данных приведён в разделе «Запуск» выше.

| Метод | Путь | Успешный ответ |
| --- | --- | --- |
| GET | `/api/v1/companies` | 200, `{"items": [...], "total": N}` |
| GET | `/api/v1/companies/{id}` | 200, карточка |
| POST | `/api/v1/companies` | 201, созданная карточка |
| POST | `/api/v1/companies/{id}/update` | 200, изменённая карточка |
| POST | `/api/v1/companies/{id}/delete` | 200, `{"id": N, "deleted": true}` |

Название обязательно (1–200 символов). Сайт — пустая строка или URL с `http://`
или `https://` до 255 символов. Телефон — пустая строка или `+` и 10–15 цифр.
Комментарий — до 2000 символов. Пробелы по краям обрезаются, длины считаются
в символах, включая кириллицу. Обновление заменяет все редактируемые поля;
серверные `id`, `created_at`, `updated_at` из запроса игнорируются.

Удаление компании с контактами или сделками возвращает 409: связи защищены
внешними ключами PostgreSQL. Ошибки имеют общий JSON-формат, включая `details`
для валидации. Запросы используют `context` и настройку `DB_TIMEOUT`.
Компании не добавляются в моковое хранилище контактов; без подключения базы
их методы возвращают 503 `unavailable`.

Примеры запросов: [docs/companies.http](docs/companies.http).
Интеграционные тесты используют `TEST_DATABASE_URL` — отдельную тестовую базу
с применёнными миграциями. Не задавайте адрес рабочей базы:

```sh
TEST_DATABASE_URL='postgres://agnis:agnis@localhost:5432/agnis_test?sslmode=disable' go -C backend test -race ./...
```

### Создание тестовой базы с нуля

Нужны запущенный Docker, Go 1.26+ и установленный `goose`.
Команды выполняются из корня репозитория. Для тестов создаётся отдельная
база `agnis_test`; рабочая база `agnis` не очищается и не изменяется.

```sh
# Запустить PostgreSQL и дождаться готовности.
docker compose -f deploy/docker-compose.yml up -d --wait db

# Выполняется один раз, когда agnis_test ещё не существует.
docker compose -f deploy/docker-compose.yml exec -T db createdb -U agnis -O agnis agnis_test

# Адрес именно тестовой базы; DATABASE_URL рабочего сервера не меняем.
export TEST_DATABASE_URL='postgres://agnis:agnis@localhost:5432/agnis_test?sslmode=disable'

# Создать таблицы и загрузить начальные данные в тестовую базу.
goose -dir migrations postgres "$TEST_DATABASE_URL" up
goose -dir migrations postgres "$TEST_DATABASE_URL" status

# Выполнить все тесты, включая интеграционные, без использования кеша.
go -C backend test -race -count=1 ./...
```

При повторном запуске пропустите `createdb`: миграции `goose up` применяют
только ещё не выполненные изменения. Если переменная `TEST_DATABASE_URL`
не задана, интеграционные тесты PostgreSQL пропускаются. Тесты добавляют и
удаляют свои записи, поэтому нельзя указывать здесь базу с рабочими данными.

## Этапы воронки и сделки на PostgreSQL

Реализация использует подключение PostgreSQL из принятого PR #6. Все методы
используют `context` и `DB_TIMEOUT`. Схема stages/deals/tasks уже создана
миграциями основы PostgreSQL, дополнительных миграций не требуется.

Для запуска нужны Go 1.26+, Docker и установленный `goose`:

```sh
docker compose -f deploy/docker-compose.yml up -d --wait db
export DATABASE_URL='postgres://agnis:agnis@localhost:5432/agnis?sslmode=disable'
goose -dir migrations postgres "$DATABASE_URL" up
go -C backend run ./cmd/server
```

В этой версии `DATABASE_URL` обязателен: сервер работает с PostgreSQL,
а мок контактов сохранён для модульных тестов. Без базы методы этапов и
сделок в тестовом моковом приложении возвращают 503 `unavailable`.

| Метод | Путь | Результат |
| --- | --- | --- |
| GET | `/api/v1/stages` | Список `{items,total}` по position |
| GET | `/api/v1/stages/{id}` | Карточка этапа |
| POST | `/api/v1/stages` | Создание, 201 |
| POST | `/api/v1/stages/{id}/update` | Полное обновление, 200 |
| POST | `/api/v1/stages/{id}/delete` | Удаление, 200 |
| GET | `/api/v1/deals` | Список `{items,total}` по id |
| GET | `/api/v1/deals/{id}` | Карточка сделки |
| POST | `/api/v1/deals` | Создание, 201 |
| POST | `/api/v1/deals/{id}/update` | Полное обновление, 200 |
| POST | `/api/v1/deals/{id}/delete` | Удаление, 200 |
| POST | `/api/v1/deals/{id}/move` | Перевод по `{stage_id}`, 200 |

Название этапа — 1–50 символов, уникальное без учёта регистра. Пустой outcome
заменяется на `open`; допустимы `open`, `won`, `lost`. Без position этап
помещается в конец, в том числе при полном обновлении. Вставка на занятую
позицию сдвигает остальные этапы, удаление закрывает освободившуюся позицию.
Позиция хранится в PostgreSQL INTEGER; API принимает значения 1–2147483647. Перед вставкой и сдвигом проверяются также итоговые позиции;
переполнение возвращает 400 validation_error с полем position. Перестановки выполняются в одной транзакции с
сериализацией параллельных изменений. Используемый сделкой этап удалить нельзя
(409). Изменение outcome этапа также согласует closed_at прикреплённых сделок.

Название сделки — 1–200 символов, description — до 2000, amount — целое
неотрицательное количество копеек. Contact обязателен. По умолчанию owner_id=1,
stage_id — первый по position, company_id — компания контакта, если поле отсутствует в запросе. Явный
`company_id: null` оставляет компанию пустой; это правило действует при создании
и при полном обновлении сделки.
Ссылки проверяются базой и в транзакции, неизвестная ссылка даёт 400 с details.
Ноль в stage_id/owner_id не означает значение по умолчанию и отклоняется.

При переходе на `won`/`lost` closed_at заполняется текущим временем; при возврате
на `open` сбрасывается в null. Повторный перевод в тот же закрытый этап сохраняет
дату закрытия; редактирование остальных полей на этом этапе её не перезаписывает.
Серверные поля из запроса игнорируются. При удалении сделки ссылки задач
обнуляются внешним ключом ON DELETE SET NULL, сами задачи остаются.
Примеры всех методов: [docs/pipeline.http](docs/pipeline.http).

### Проверка на отдельной базе с нуля

Интеграционные тесты изменяют данные. Используйте отдельную `agnis_test`,
не рабочую `agnis`. В корне репозитория выполните:

```sh
docker compose -f deploy/docker-compose.yml up -d --wait db
# Один раз, пока тестовая база ещё не создана:
docker compose -f deploy/docker-compose.yml exec -T db createdb -U agnis -O agnis agnis_test
export TEST_DATABASE_URL='postgres://agnis:agnis@localhost:5432/agnis_test?sslmode=disable'
goose -dir migrations postgres "$TEST_DATABASE_URL" up
goose -dir migrations postgres "$TEST_DATABASE_URL" status
go -C backend test -race -count=1 ./...
```

Повторно создавать уже существующую базу не нужно. `goose up` применяет только
новые миграции. Без TEST_DATABASE_URL интеграционные тесты пропускаются.


Интеграционные тесты этапов и сделок создают для каждого теста отдельную схему
в TEST_DATABASE_URL, применяют к ней миграции и начальные данные, затем удаляют
её. Схемы не используют public как резервный search_path, поэтому параллельные
пакеты не сдвигают позиции этапов друг у друга. Тестовому пользователю нужны
права CREATE SCHEMA в отдельной тестовой базе. Для повторной проверки порядка:

```sh
go -C backend test -race -shuffle=on -count=3 ./...
```


## Структура репозитория

- `backend/` — Go-модуль agnis-crm: cmd/server, internal, go.mod, go.sum.
- `backend/internal/entities/` — сущности и ошибки (прежняя папка domain).
- `backend/internal/utils/length.go` — проверка длины Unicode-строк.
- `frontend/` — интерфейс React/TypeScript.
- `migrations/`, `deploy/`, `docs/`, `Dockerfile` — общие файлы в корне.

Все команды в README выполняются из корня репозитория. Команды Go используют
`go -C backend ...`; Docker и Goose по-прежнему запускаются из корня.
Нормализация контакта разделена на очистку строк, значения по умолчанию,
проверки полей и обработку тегов. Контракт API и настройка роутера сохранены.
