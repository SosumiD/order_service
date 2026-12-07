# Order Service

REST-сервис заказов на Go 1.22+ с PostgreSQL, историей статусов и Swagger. Итоговый проект: обязательная часть и три дополнительных задания — JWT, Docker Compose, gRPC.

## Быстрый запуск (Windows / Linux)

Требуется запущенный Docker Desktop или Docker Engine с Docker Compose v2. Для первого запуска нужен интернет: образы, Go-модули и Swagger UI скачиваются при сборке.

В Git Bash из корня проекта:

```bash
cp .env.example .env
docker compose up --build --wait
```

При использовании Docker Compose запускаются три контейнера: PostgreSQL, gRPC-сервис статусов и REST API. API дождётся готовности БД и gRPC, применит миграцию и начнёт принимать запросы. Данные хранятся в именованном томе `orders-data`.

- Health: http://localhost:8080/health
- Swagger UI: http://localhost:8080/swagger/
- OpenAPI: http://localhost:8080/swagger/openapi.json

```bash
docker compose ps
docker compose logs -f api status
docker compose down
```

`docker compose down` сохраняет данные; `docker compose down -v` удаляет том вместе со всеми заказами. Последнюю команду используйте только для чистого тестового запуска.

`.env.example` содержит демонстрационные значения, а не реальные секреты. Скопируйте его в `.env`, измените `JWT_SECRET` (не менее 32 байт), `WRITER_PASSWORD`, `READER_PASSWORD` (разные пароли) и `POSTGRES_PASSWORD`. Для пароля PostgreSQL используйте URL-безопасные символы или вручную URL-кодируйте пароль в `DATABASE_URL`; Compose собирает DSN из `POSTGRES_PASSWORD`. При изменении пароля после инициализации тома также измените пароль пользователя PostgreSQL. Настоящий `.env` не добавляется в Git. TLS и внешняя система управления пользователями не входят в учебный проект; порты PostgreSQL и HTTP опубликованы только на localhost, gRPC доступен внутри сети Compose.

## JWT (дополнительное задание)

`POST /api/v1/auth/token` принимает JSON `username`, `password`. Возвращает `access_token`, `token_type: Bearer`, `expires_in: 3600`. Токен HS256 подписан серверным секретом и действует один час. `reader` может читать заказы, `writer` — читать, создавать и менять статус. Отсутствующий, просроченный, поддельный токен или неверные учётные данные дают `401`; недостаток прав — `403`. Health и Swagger доступны без авторизации.

В Swagger UI выполните запрос `POST /api/v1/auth/token` с `{"username":"writer","password":"writer_dev"}` (или паролем из `.env`). Скопируйте `access_token`, нажмите **Authorize**, вставьте токен без префикса `Bearer`. Далее можно выполнить любой запрос к заказам. Для проверки `403` войдите как `reader` и попробуйте создать заказ.

Для демонстрации в Git Bash с неизменёнными тестовыми паролями и Python:

```bash
TOKEN=$(curl -fsS http://localhost:8080/api/v1/auth/token \
  -H 'Content-Type: application/json' \
  -d '{"username":"writer","password":"writer_dev"}' \
  | python -c 'import json,sys; print(json.load(sys.stdin)["access_token"])')
```

## REST API

| Метод | Путь | HTTP при успехе | Доступ |
|---|---|---|---|
| GET | /health | 200 | Открытый |
| POST | /api/v1/auth/token | 200 | Открытый |
| POST | /api/v1/orders | 201 | writer |
| GET | /api/v1/orders | 200 | reader, writer |
| GET | /api/v1/orders/{id} | 200 | reader, writer |
| PATCH | /api/v1/orders/{id}/status | 200 | writer |
| GET | /api/v1/orders/{id}/history | 200 | reader, writer |

Прежние шесть маршрутов, форматы заказов и бизнес-ошибок сохранены. JWT — дополнительное требование к доступу, поэтому к запросам заказов нужно добавлять `Authorization: Bearer <token>`.

```bash
curl -fsS -X POST http://localhost:8080/api/v1/orders \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -H 'X-Request-ID: demo-1' \
  -d '{"items":[{"name":"Keyboard","quantity":2,"price":500000}]}'
```

Ответ (пример):

```json
{"id":1,"items":[{"name":"Keyboard","quantity":2,"price":500000}],"total_price":1000000,"status":"new","created_at":"2026-12-07T10:00:00Z"}
```

Скопируйте фактический ID из ответа (ниже используется `1`).

```bash
ID=1
curl -fsS http://localhost:8080/api/v1/orders -H "Authorization: Bearer $TOKEN"
curl -fsS "http://localhost:8080/api/v1/orders/$ID" -H "Authorization: Bearer $TOKEN"
curl -fsS -X PATCH "http://localhost:8080/api/v1/orders/$ID/status" \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"status":"processing"}'
curl -fsS "http://localhost:8080/api/v1/orders/$ID/history" -H "Authorization: Bearer $TOKEN"
```

### Валидация и статусы

Позиции не могут быть пустыми, имя товара не может состоять только из пробелов, цена и количество строго положительные. Цена целочисленная в минимальных денежных единицах. `total_price = sum(price * quantity)`, переполнение проверяется.

```text
new ───> processing ───> completed
 │            │
 └────────────┴────────> cancelled
```

Допустимы только четыре перехода. Повторный статус и изменение конечного статуса запрещены. `/history` возвращает упорядоченный JSON-массив записей, включая начальное состояние `new`, например:

```json
[{"status":"new","changed_at":"2026-12-07T10:00:00Z"},{"status":"processing","changed_at":"2026-12-07T10:01:00Z"}]
```

При ошибке возвращается единый контракт `{"error":"status transition is not allowed","code":"INVALID_STATUS_TRANSITION"}`.

| HTTP | Причина |
|---|---|
| 400 | Неверный JSON, ID, данные, неизвестный статус |
| 401 | Нет валидного JWT или неверный пароль |
| 403 | Не хватает прав |
| 404 | Заказ отсутствует |
| 405 | Метод не поддерживается |
| 409 | Запрещённый или конкурентно изменившийся статус |
| 500 | Внутренняя ошибка, включая недоступность gRPC/БД |

### X-Request-ID

Если клиент передал `X-Request-ID`, middleware возвращает его в заголовке ответа и пишет в структурированный JSON-лог. Если не передал, генерируется локальный ID. Логи HTTP содержат method, path, status, duration, request_id. Recovery перехватывает панику и возвращает безопасный JSON 500. Пароли, JWT и содержимое запросов не логируются.

## Архитектура

```text
HTTP → handler (JWT, JSON, ошибки, логи)
     → service (валидация, сумма, история)
          ├── gRPC StatusService.Check(from, to)
          └── order.Repository → PostgreSQL
```

`cmd/api` — запуск HTTP и подключение ресурсов; `cmd/status` — отдельный gRPC-сервис; `cmd/migrate` — управление схемой. Слои разделены интерфейсами. `internal/repository/memory` используется только для тестирования без БД; рабочий API использует SQL-репозиторий. `internal/order` содержит модели, ошибки, интерфейс и правила переходов. `internal/service` — бизнес-логика. `internal/handler` — HTTP и JWT. `internal/transition` — gRPC-клиент и сервер. `proto` — `.proto` и Go-обвязка. `migrations` — SQL-схема. `integration` — тесты с PostgreSQL и gRPC.

### PostgreSQL, миграции и транзакции

- `orders`: PK `id`, статус, сумма, время создания.
- `order_items`: PK `id`, FK `order_id`, название, количество, цена.
- `order_status_history`: PK `id`, FK `order_id`, статус, время изменения.

Поля `NOT NULL`, `CHECK`, первичные и внешние ключи и индексы по `order_id` определены в SQL. Миграция `001_init.up.sql` и обратная `001_init.down.sql` хранятся в Git. Встроенный мигратор выполняет SQL и запись версии в одной транзакции, использует advisory lock, поэтому повторное применение безопасно.

Создание заказа: `BEGIN` → `INSERT orders` → `INSERT order_items` → `INSERT order_status_history` → `COMMIT`. Ошибка на любом шаге вызывает rollback. Изменение статуса: `UPDATE orders ... WHERE id=$2 AND status=$3` + запись истории в одной транзакции. Проверка предыдущего статуса защищает от потерянных обновлений между экземплярами API. Чтение заказа и списка использует read-only repeatable-read для согласованного снимка связанных таблиц. История сортируется по ID, время очередной записи не меньше предыдущей.

`r.Context()` передаётся через service и repository в `BeginTx`, `QueryContext`, `ExecContext`, `QueryRowContext`; RPC получает тот же контекст с дополнительным таймаутом 2 секунды. Пул `database/sql`: максимум 10 соединений, 5 idle, lifetime 30 минут. При запуске выполняется `PingContext`.

Миграции применяются автоматически при старте API. Для ручной проверки на **тестовой** БД:

```bash
docker compose stop api
docker compose run --rm --no-deps --entrypoint /app/migrate api down
docker compose run --rm --no-deps --entrypoint /app/migrate api up
docker compose up -d api
```

`down` удаляет таблицы и данные; не используйте его на нужных данных.

### gRPC (дополнительное задание)

`proto/status.proto` описывает `StatusService.Check(TransitionRequest) -> TransitionResponse`. Запрос содержит `from`, `to`; ответ — `allowed`. API обращается к отдельному процессу при каждом изменении статуса. Неуспешный RPC не изменяет заказ. Сервер регистрирует стандартный gRPC health service, который используется в Compose и при запуске API. Обвязка protobuf и gRPC лежит в `proto/`; её штатная регенерация:

```bash
bash scripts/generate-proto.sh
```

Для регенерации нужен `protoc` в PATH. Dockerfile и CI выполняют генерацию официальными `protoc-gen-go` и `protoc-gen-go-grpc` автоматически. В сгенерированных файлах могут появиться служебные комментарии инструментов; прикладной код написан без поясняющих комментариев.

### Graceful shutdown

`signal.NotifyContext` обрабатывает SIGINT и SIGTERM; `http.Server.Shutdown` ждёт активные запросы до 5 секунд. После остановки HTTP закрывается gRPC-клиент и SQL-пул. При успешной остановке код выхода 0; результат пишется в лог. gRPC-сервис также выполняет `GracefulStop` с ограничением времени. Для проверки в контейнерах:

```bash
docker compose stop api status
docker compose ps -a
docker compose logs api status
```

### Swagger

Спецификация OpenAPI 3.0.3 находится в `docs/openapi.json`: все маршруты, параметры, JSON-схемы, JWT и ошибки. Dockerfile скачивает фиксированную версию Swagger UI 5.17.14 при сборке и встраивает файлы в бинарник; браузер не требует интернета. В локальной сборке без установки официальных файлов используется встроенный упрощённый интерфейс с полем JWT.

## Тесты

Требуется Go 1.22+, для race на Windows — CGO и GCC (MSYS2 UCRT64). Для PostgreSQL-тестов нужен Docker или доступная тестовая БД. Миграции в тестах выполняются в изолированных временных схемах. Пользователь БД должен иметь право `CREATE SCHEMA`.

```bash
go mod tidy
cp .env.example .env
docker compose up -d --wait db
export TEST_DATABASE_URL='postgres://orders:orders_dev@localhost:5432/orders?sslmode=disable'
go test -count=1 -v ./...
go test -count=1 -race ./...
go test ./internal/service/... -cover
go vet ./...
go build ./...
```

При изменённых паролях используйте актуальный DSN. Без `TEST_DATABASE_URL` интеграционные тесты явно пропускаются (не считать это полной проверкой). На Windows при установленном MSYS2:

```bash
export PATH="/c/msys64/ucrt64/bin:$PATH"
export CGO_ENABLED=1
go test -count=1 -race ./...
```

Модульные тесты используют fake repository и проверяют валидацию, расчёт цены, переходы, ошибки, историю. API-тесты через `httptest` проверяют все маршруты, JSON, коды, middleware, подпись, срок действия JWT и роли. Интеграционные тесты проверяют реальную БД, миграции up/down, повторное применение, сохранение, rollback создания и смены статуса, конкурентные изменения, отмену контекста и весь REST → gRPC → PostgreSQL сценарий. `internal/transition` содержит отдельный настоящий RPC-тест через `bufconn`.

Для проверки всех контейнеров и сохранения заказа после перезапуска API:

```bash
docker compose up --build --wait
bash scripts/smoke.sh
```

Скрипту нужны `curl` и Python. GitHub Actions (`.github/workflows/ci.yml`) запускает тесты на PostgreSQL, race, coverage, vet, build и отдельный Compose smoke-test с официальным Swagger UI. Откройте вкладку **Actions** после push, убедитесь в зелёном статусе двух jobs.

## Запуск без контейнеров API и gRPC

При запущенном PostgreSQL (`docker compose up -d --wait db`), установленных Go и `protoc`:

```bash
go mod tidy
bash scripts/generate-proto.sh
bash scripts/install-swagger-ui.sh
cp .env.example .env
set -a; source .env; set +a
go run ./cmd/status
```

Во втором терминале из корня проекта:

```bash
set -a; source .env; set +a
go run ./cmd/api
```

При ручной остановке `go run` может обрабатывать сигналы через обёртку; для проверки exit code соберите бинарник (`go build -o bin/api ./cmd/api`) и запускайте его напрямую. На Windows используйте `.exe`.

## Защита: порядок демонстрации

1. Показать архитектуру, модели и `migrations/001_init.up.sql`.
2. Выполнить `docker compose up --build --wait` и `docker compose ps`.
3. Показать логи миграции, Swagger UI и JWT (401, 403, успешный токен).
4. Создать заказ, показать список, заказ, переходы, историю и 409.
5. Показать таблицы: `docker compose exec db psql -U orders -d orders -c 'SELECT * FROM orders;'` и `SELECT * FROM order_status_history;`.
6. Показать `proto/status.proto` и `internal/transition/transition.go`, объяснить реальный вызов Check.
7. Запустить все тесты с `TEST_DATABASE_URL`, coverage, race, vet и build, показать CI.
8. Остановить API и gRPC через `docker compose stop api status`, показать лог graceful shutdown и `docker compose ps -a`.

Дополнительные задания: JWT (выдача, проверка, две роли), Docker (три сервиса, volume, env, healthcheck, depends_on), gRPC (контракт, генерация, отдельный процесс, реальный вызов). Секреты и артефакты сборки не включаются в репозиторий.
