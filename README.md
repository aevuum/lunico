# Lúnico — сайт ресторана

Сайт испанского ресторана Lúnico с живым меню, онлайн-бронированием столиков и админ-панелью.
Монорепозиторий: React-фронтенд, API-шлюз на Go + Fiber и gRPC-сервис бизнес-логики на Go
с PostgreSQL и Redis.

## Возможности

- **Меню** — категории и блюда загружаются из API, публичное меню кэшируется в Redis.
  Администратор добавляет, редактирует, скрывает и удаляет блюда и категории; любое изменение
  сразу сбрасывает кэш.
- **Бронирование** — любая кнопка «Book Now» открывает форму: имя, телефон, дата и время,
  количество гостей, комментарий. Заявка попадает в админку со статусом `pending`.
- **Админ-панель** (`/admin`) — вход по JWT, список броней с фильтрами по статусу и датам,
  смена статусов, управление меню.

## Архитектура

```mermaid
flowchart LR
    B[Браузер] -->|HTTP :3000| N[frontend<br/>Nginx + React SPA]
    N -->|/api/* → HTTP| G[api-gateway<br/>Go + Fiber :8080]
    G -->|gRPC :50051| C[core-service<br/>Go + gRPC]
    C -->|pgx/v5| P[(PostgreSQL)]
    C -->|go-redis| R[(Redis)]
```

| Сервис | Ответственность |
|---|---|
| `frontend` | Nginx отдаёт собранный React SPA и проксирует `/api` в gateway, добавляя `X-Request-ID` |
| `api-gateway` | Публичный REST API: CORS, структурированные логи, проверка JWT, лимит попыток входа, перевод JSON ↔ gRPC и gRPC-кодов в HTTP-статусы |
| `core-service` | Бизнес-логика по чистой архитектуре `transport/grpc → service → repository`; PostgreSQL через `pgxpool`, миграции goose, кэш меню в Redis |
| `postgres` | Категории, блюда, брони, администраторы |
| `redis` | Кэш публичного меню (`menu:public:v1`, TTL 10 минут) |

### Как проходит запрос

**Меню.** `GET /api/menu` → gateway → `MenuService.GetMenu`. Сервис читает меню из Redis;
при промахе собирает его из Postgres (только доступные блюда, пустые категории пропускаются)
и кладёт в Redis. Если Redis недоступен, меню отдаётся из Postgres, а в лог пишется
предупреждение. Любое изменение блюда или категории удаляет ключ кэша.

**Бронирование.** `POST /api/reservations` → `ReservationService.CreateReservation`. Сервисный
слой нормализует телефон и проверяет правила: от 1 до 10 гостей, не раньше чем через 30 минут
и не дальше 60 дней, время с 12:00 до 23:00 по Дубаю. Ошибки валидации возвращаются как gRPC
`InvalidArgument` с `BadRequest`-деталями, а gateway превращает их в
`400 {"error": "...", "fields": {...}}`, и форма подсвечивает конкретные поля.

**Статусы брони.** `pending → confirmed | cancelled`, `confirmed → completed | cancelled`;
`cancelled` и `completed` финальные. Недопустимый переход даёт `409`. Обновление условное
(`WHERE status = <текущий>`), поэтому два администратора не перезапишут изменения друг друга.

**Авторизация.** `POST /api/auth/login` → `AuthService.Login` проверяет bcrypt-хэш и выпускает
JWT (HS256, 12 часов). Gateway проверяет токен на `/api/admin/*` и передаёт его в gRPC-метаданных
`authorization`; auth-интерсептор core-service проверяет токен ещё раз для всех методов, кроме
публичных (`GetMenu`, `ListCategories`, `CreateReservation`, `Login`, health). Учётная запись
администратора создаётся или обновляется при старте из `ADMIN_USERNAME` / `ADMIN_PASSWORD`.

**gRPC-интерсепторы core-service:** логирование (метод, код, длительность, `request_id`, peer),
восстановление после паники, замер времени ответа (trailer `x-response-time-ms` и предупреждение
о медленных вызовах дольше `SLOW_REQUEST_THRESHOLD`), проверка JWT в метаданных.

## Стек

| Слой | Технологии |
|---|---|
| Фронтенд | React 19, Vite 7, Tailwind CSS 4, React Router 7, Splide |
| API-шлюз | Go 1.26, Fiber v3, grpc-go, golang-jwt |
| Core-сервис | Go 1.26, grpc-go, pgx/v5 (`pgxpool`), goose v3, go-redis v9, bcrypt |
| Контракты | Protocol Buffers 3, `protoc-gen-go`, `protoc-gen-go-grpc` |
| Данные | PostgreSQL 17, Redis 7 |
| Тесты | testify (`assert`, `require`, `mock`), bufconn, testcontainers-go |
| Инфраструктура | Docker, Docker Compose, Nginx |

## Структура репозитория

```
.
├── frontend/                  React + Vite SPA, nginx.conf, Dockerfile
│   └── src/
│       ├── api/               HTTP-клиент и вызовы API
│       ├── components/        компоненты сайта, MenuSection, ReservationModal
│       └── pages/admin/       вход, брони, управление меню
├── proto/                     .proto контракты, сгенерированный Go-код (gen/go), Makefile
├── backend/
│   ├── api-gateway/           Fiber: config, client, handler, middleware, router
│   └── core-service/
│       ├── cmd/core-service/  serve | migrate up|down|status | healthcheck
│       ├── migrations/        SQL-миграции goose (схема + seed меню)
│       └── internal/
│           ├── domain/        сущности, правила статусов, доменные ошибки
│           ├── service/       бизнес-логика
│           ├── repository/    postgres (pgx) и redis (кэш меню)
│           ├── transport/grpc хендлеры, маппинг, interceptor/
│           └── auth/          JWT и bcrypt
├── docker-compose.yml
├── go.work
└── Makefile
```

## Запуск через Docker Compose

Нужны Docker и Docker Compose v2.

1. Клонируйте репозиторий:

   ```bash
   git clone https://github.com/aevuum/lunico.git && cd lunico
   ```

2. Необязательно: создайте `.env`, чтобы задать свои секреты. Без него используются
   значения для локальной разработки из `docker-compose.yml`, они совпадают с `.env.example`.

   ```bash
   cp .env.example .env
   ```

   Перед любым развёртыванием за пределами своей машины поменяйте `JWT_SECRET` (не короче
   32 символов) и `ADMIN_PASSWORD`.

3. Поднимите всё одной командой:

   ```bash
   docker compose up --build -d
   ```

   Или `make up`. Compose запустит `postgres` и `redis`, дождётся их healthcheck’ов, затем
   `core-service` (миграции и seed меню применяются автоматически), `api-gateway` и `frontend`.

4. Откройте:
   - сайт: <http://localhost:3000>
   - админка: <http://localhost:3000/admin>, логин и пароль — `ADMIN_USERNAME` /
     `ADMIN_PASSWORD` из `.env` (или `.env.example`)
   - API напрямую: <http://localhost:8080/api/menu>, проверка готовности:
     <http://localhost:8080/readyz>

5. Полезные команды:

   ```bash
   docker compose ps
   ```

   ```bash
   docker compose logs -f api-gateway core-service
   ```

   ```bash
   docker compose run --rm --no-deps core-service migrate status
   ```

   ```bash
   docker compose exec postgres psql -U lunico -d lunico
   ```

   ```bash
   docker compose down
   ```

   `docker compose down -v` дополнительно удаляет том с базой данных.

Порты меняются через `FRONTEND_PORT` и `GATEWAY_PORT` в `.env`.

### Фронтенд в режиме разработки

Бэкенд работает в Docker, фронтенд запускается с hot reload. Vite проксирует `/api` на
`http://localhost:8080` (адрес меняется через `VITE_API_PROXY_TARGET`).

```bash
docker compose up -d --build api-gateway
```

```bash
cd frontend && npm ci && npm run dev
```

Сайт откроется на <http://localhost:5173>.

## Тесты

Go-тесты запускаются из корня через `make` (нужен Go 1.26+).

```bash
make test
```

Unit-тесты и тесты хендлеров обоих сервисов, Docker не нужен:

- `core-service/internal/service` — бизнес-логика на `testify/mock`: кэш меню (попадание,
  промах, деградация при недоступном Redis, инвалидация), валидация и часы работы для броней,
  пагинация, переходы статусов, логин и создание администратора;
- `core-service/internal/transport/grpc` — настоящий gRPC-сервер через `bufconn`
  со всеми интерсепторами: публичные и закрытые методы, маппинг ошибок в коды, `BadRequest`-детали,
  recovery, trailer времени ответа;
- `api-gateway/internal/router` — полный роутер Fiber через `app.Test` с мок-клиентами gRPC:
  JWT, CORS, rate limit, маппинг ошибок, проброс токена и `request_id`, плюс регрессионный тест
  с настоящим gRPC-соединением.

```bash
make test-race
```

То же самое с race detector.

```bash
make test-integration
```

Интеграционные тесты репозиториев (build tag `integration`): testcontainers-go поднимает
настоящие PostgreSQL 17 и Redis 7, накатывает миграции и проверяет SQL-запросы, ограничения,
фильтры и пагинацию, условное обновление статуса и TTL кэша. Нужен запущенный Docker.

Фронтенд:

```bash
cd frontend && npm ci && npm run lint && npm run build
```

## Контракты и генерация кода

Контракты лежат в `proto/` (`menu/v1`, `reservation/v1`, `auth/v1`), сгенерированный Go-код
закоммичен в `proto/gen/go`, поэтому для сборки сервисов `protoc` не нужен. После изменения
`.proto` нужны `protoc` и Go:

```bash
make proto
```

## REST API

| Метод | Путь | Доступ | Описание |
|---|---|---|---|
| GET | `/api/menu` | публичный | меню, сгруппированное по категориям |
| GET | `/api/menu/categories` | публичный | список категорий |
| POST | `/api/reservations` | публичный | заявка на бронь |
| POST | `/api/auth/login` | публичный, 10 попыток в минуту | JWT администратора |
| GET | `/api/admin/me` | JWT | текущий администратор |
| GET, POST | `/api/admin/dishes` | JWT | блюда (фильтр `?category_id=`), создание |
| GET, PUT, DELETE | `/api/admin/dishes/:id` | JWT | блюдо |
| POST | `/api/admin/categories` | JWT | создание категории |
| PUT, DELETE | `/api/admin/categories/:id` | JWT | категория (удаление непустой → 409) |
| GET | `/api/admin/reservations` | JWT | брони: `status`, `from`, `to` (RFC 3339), `page`, `page_size` |
| GET | `/api/admin/reservations/:id` | JWT | бронь |
| PATCH | `/api/admin/reservations/:id/status` | JWT | смена статуса `{"status": "confirmed"}` |
| GET | `/healthz`, `/readyz` | — | liveness и готовность (проверяет core-service) |

Ошибки возвращаются как `{"error": "...", "fields": {"поле": "описание"}}`. Цены хранятся
в минимальных единицах (1 AED = 100 fils), время — в RFC 3339.

## Конфигурация

**core-service**

| Переменная | По умолчанию | Описание |
|---|---|---|
| `DATABASE_URL` | — | строка подключения PostgreSQL (обязательна) |
| `GRPC_ADDR` | `:50051` | адрес gRPC-сервера |
| `REDIS_ADDR`, `REDIS_PASSWORD`, `REDIS_DB` | `localhost:6379`, пусто, `0` | Redis |
| `MENU_CACHE_TTL` | `10m` | TTL кэша меню |
| `JWT_SECRET` | — | секрет HS256, не короче 32 символов |
| `JWT_TTL` | `12h` | время жизни токена |
| `ADMIN_USERNAME`, `ADMIN_PASSWORD` | `admin`, — | администратор, создаётся при старте |
| `MIGRATE_ON_START` | `true` | накатывать миграции при запуске |
| `RESTAURANT_TIMEZONE` | `Asia/Dubai` | часовой пояс для часов работы |
| `SLOW_REQUEST_THRESHOLD` | `500ms` | порог предупреждения о медленном gRPC-вызове |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |

**api-gateway**

| Переменная | По умолчанию | Описание |
|---|---|---|
| `HTTP_ADDR` | `:8080` | адрес HTTP-сервера |
| `CORE_GRPC_ADDR` | `localhost:50051` | адрес core-service |
| `JWT_SECRET` | — | тот же секрет, что у core-service |
| `CORS_ALLOW_ORIGINS` | `http://localhost:5173,http://localhost:3000` | разрешённые origin’ы |
| `REQUEST_TIMEOUT` | `5s` | таймаут gRPC-вызова |
| `LOGIN_RATE_LIMIT` | `10` | попыток входа в минуту с одного IP |
| `TRUST_PROXY` | `false` | брать IP клиента из `X-Forwarded-For` (в compose `true`) |
| `LOG_LEVEL` | `info` | уровень логов |
