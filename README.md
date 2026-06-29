# Subscriptions Aggregator

REST-сервис для агрегации данных об онлайн-подписках пользователей: CRUDL-операции над подписками и подсчёт суммарной стоимости за период с фильтрами.

## Стек

- **Go 1.26**, [chi](https://github.com/go-chi/chi) — роутинг
- **PostgreSQL** + [pgx](https://github.com/jackc/pgx) (pool)
- [golang-migrate](https://github.com/golang-migrate/migrate) — миграции (вшиты в бинарь через `//go:embed`, накатываются на старте)
- [cleanenv](https://github.com/ilyakaznacheev/cleanenv) — конфигурация
- `log/slog` — структурные логи (JSON)
- [swaggo](https://github.com/swaggo/swag) — Swagger-документация
- [testcontainers-go](https://github.com/testcontainers/testcontainers-go) — интеграционные тесты на реальном Postgres

## Быстрый старт (Docker)

```bash
docker compose up --build
```

Поднимется Postgres и приложение; миграции применятся автоматически. Сервис будет доступен на `http://localhost:8080`.

- API: `http://localhost:8080/api/v1`
- Swagger UI: `http://localhost:8080/swagger/index.html`

### Пример запросов

```bash
# создать подписку
curl -X POST http://localhost:8080/api/v1/subscriptions \
  -H 'Content-Type: application/json' \
  -d '{
        "service_name": "Yandex Plus",
        "price": 400,
        "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
        "start_date": "07-2025"
      }'
# → 201 {"id":"019f12e9-..."}

# получить по id
curl http://localhost:8080/api/v1/subscriptions/<id>

# сумма за период с фильтрами
curl "http://localhost:8080/api/v1/subscriptions/total-cost?from=01-2025&to=12-2025&user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba"
# → 200 {"total_cost":400}
```

## API

Базовый префикс — `/api/v1`.

| Метод  | Путь                          | Описание                                   | Успех |
|--------|-------------------------------|--------------------------------------------|-------|
| POST   | `/subscriptions`              | Создать подписку                           | 201   |
| GET    | `/subscriptions/{id}`         | Получить подписку по id                    | 200   |
| PUT    | `/subscriptions/{id}`         | Обновить подписку                          | 200   |
| DELETE | `/subscriptions/{id}`         | Удалить подписку                           | 204   |
| GET    | `/subscriptions`              | Список подписок (фильтры в query)          | 200   |
| GET    | `/subscriptions/total-cost`   | Суммарная стоимость за период              | 200   |

Поля записи: `service_name`, `price` (целое число рублей), `user_id` (UUID), `start_date` (месяц-год), опционально `end_date`.

**Формат дат — `MM-YYYY`** (например, `07-2025`), и на входе, и на выходе.

Параметры запросов:
- `GET /subscriptions` — `user_id` (обязательный), `service_name` (опциональный).
- `GET /subscriptions/total-cost` — `from`, `to` (обязательные, период `MM-YYYY`), `user_id`, `service_name` (опциональные фильтры).

Коды ошибок: `400` — невалидный ввод, `404` — не найдено, `409` — конфликт (дубликат), `500` — внутренняя ошибка. Полная схема — в Swagger.

> Проверка существования пользователя вне зоны ответственности сервиса: `user_id` хранится как есть.

## Конфигурация

Значения читаются из переменных окружения (в Docker — через `docker-compose.yml`, локально — из `.env`, см. `.env.example`).

| Переменная                  | По умолчанию | Описание                              |
|-----------------------------|--------------|---------------------------------------|
| `POSTGRESQL_URL`            | — (обязательна) | DSN Postgres                       |
| `HTTP_PORT`                 | `8080`       | Порт HTTP-сервера                     |
| `HTTP_SHUTDOWN_TIMEOUT`     | `10s`        | Таймаут graceful shutdown             |
| `HTTP_READ_HEADER_TIMEOUT`  | `5s`         | Таймаут чтения заголовков запроса     |
| `LOG_LEVEL`                 | `info`       | `debug` / `info` / `warn` / `error`   |

## Локальный запуск (без Docker)

Нужен запущенный Postgres. Скопируй пример конфига и укажи свой DSN:

```bash
cp .env.example .env
# отредактируй POSTGRESQL_URL под свою БД
go run ./cmd/app
```

Миграции применяются при старте автоматически.

## Тесты

```bash
go test ./...
```

Тесты репозитория и `testdb` поднимают Postgres в Docker через testcontainers — **нужен запущенный Docker**. Юнит-тесты домена и `apitypes` от Docker не зависят.

## Swagger

Документация генерируется из аннотаций над хендлерами. Сгенерированный пакет `docs/` закоммичен (нужен для сборки). Перегенерация после правки аннотаций:

```bash
swag init -g internal/controller/http/router.go --parseInternal
```

## Структура

```
cmd/app/                      — точка входа (composition root)
db/migrations/                — SQL-миграции (embed)
internal/
  domain/                     — доменная модель + валидация
  apitypes/                   — транспортные типы (MonthYear)
  config/                     — конфигурация (cleanenv)
  httpx/                      — общие HTTP-хелперы (маппинг ошибок, JSON-ответы)
  adapter/repository/         — слой доступа к Postgres (pgx)
  subscription/               — вертикальные слайсы по операциям
    create/ read/ update/ delete/ list/ totalcost/
  controller/http/            — chi-роутер, сборка маршрутов, Swagger
  testdb/                     — тестовый контейнер Postgres (testcontainers)
```

Каждый слайс самодостаточен: DTO (`dto.go`), бизнес-логика (`usecase.go`), HTTP-обработчик (`http.go`).
