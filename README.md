# Cinema Booking API

[![CI](https://github.com/ardhisparahita/cinema-booking-api/actions/workflows/ci.yml/badge.svg)](https://github.com/ardhisparahita/cinema-booking-api/actions/workflows/ci.yml)

REST API for a cinema ticket booking system, built with Go, Fiber v3, GORM and MySQL. Seats are protected against double booking with a Redis seat lock plus database constraints, unpaid bookings expire automatically, and every list and error answers in one consistent JSON shape.

## Features

- JWT authentication (short-lived access token and rotating refresh token) with `admin` and `user` roles
- Master data managed by admins: genres, movies, theaters, studios, seats and showtimes
- Showtime search by movie, theater and date, plus a per-showtime seat map (`available`, `locked`, `booked`)
- Booking with Redis seat locks (Lua script) and a database unique constraint on `(showtime_id, seat_id)`
- Payment simulation (QRIS, e-wallet) that confirms a booking
- Background worker that expires unpaid bookings and releases their seats
- Abuse protection: CORS allow list, rate limit on login and register, request body limit
- Graceful shutdown, startup validation of the JWT settings
- Observability: structured logs (slog), OpenTelemetry traces (Jaeger), Prometheus metrics, health endpoints

## Tech stack

Go, Fiber v3, GORM (MySQL 8), Redis, golang-jwt, go-playground/validator, OpenTelemetry, Prometheus, Docker Compose, GitHub Actions.

## Quick start

Prerequisites: Go 1.26+, Docker, and the [golang-migrate](https://github.com/golang-migrate/migrate) CLI:

```bash
go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

```bash
cp .env.example .env                 # then set DB_PASSWORD, JWT_SECRET and ADMIN_PASSWORD
docker compose up -d                 # MySQL, Redis, Jaeger, Prometheus
migrate -path migrations -database 'mysql://root:YOUR_DB_PASSWORD@tcp(127.0.0.1:3306)/YOUR_DB_NAME' up
go run ./cmd                         # http://localhost:3000
```

`make up`, `make migrate-up` and `make run` do the same when `make` is available (on Windows use Git Bash or WSL, or run the commands above directly). Percent-encode special characters (`@ / : # %`) if the database password contains any.

On first start the app seeds an admin user, `admin@gmail.com`, with the password from `ADMIN_PASSWORD`. Log in as that user to create genres, movies, theaters, studios, seats and showtimes.

| Tool | URL |
|---|---|
| API | http://localhost:3000/api/v1 |
| Jaeger (traces) | http://localhost:16686 |
| Prometheus | http://localhost:9090 |

The Prometheus target in `prometheus/prometheus.yml` is `host.docker.internal:3000`; change it if you change `PORT`.

## Configuration

Copy `.env.example` to `.env`. The app refuses to start when the JWT settings or `PORT` are invalid.

| Variable | Default | Description |
|---|---|---|
| `PORT` | `3000` | HTTP port |
| `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME` | | MySQL connection. `docker compose` creates the database as `root` with `DB_PASSWORD` |
| `REDIS_ADDR`, `REDIS_PASSWORD`, `REDIS_DB` | | Redis connection. `REDIS_PORT` is only used by `docker-compose.yaml` |
| `JWT_SECRET` | | Required, at least 32 characters |
| `JWT_ISSUER` | | Required, must not be empty |
| `ACCESS_TOKEN_MINUTES` | | Access token lifetime |
| `REFRESH_TOKEN_DAYS` | | Refresh token lifetime |
| `ADMIN_PASSWORD` | | Password of the seeded admin user |
| `SEAT_LOCK_MINUTES` | | How long seats stay held for an unpaid booking |
| `CORS_ALLOWED_ORIGINS` | empty | Comma separated frontend origins. Empty blocks every other origin |
| `AUTH_RATE_LIMIT_PER_MINUTE` | `10` | Requests per minute per IP for `/auth/login` and `/auth/register` |
| `OTEL_SERVICE_NAME` | | Service name in traces |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | | OTLP gRPC endpoint, `http://host:port` or `host:port` |

## API conventions

All endpoints live under `/api/v1`. Except for `/auth/*`, send `Authorization: Bearer <access token>`. Request bodies are JSON and limited to 1 MiB.

**Success**

```json
{ "code": 200, "status": "Success", "message": "showtime retrieved successfully", "data": { } }
```

**Lists** put the items and the paging info inside `data`. Use `page` (default 1) and `limit` (default 10, maximum 100):

```json
{
  "code": 200, "status": "Success", "message": "showtimes retrieved successfully",
  "data": {
    "data": [ { "id": 2, "movie_id": 1, "studio_id": 1, "price": 35000 } ],
    "pagination": { "page": 1, "limit": 10, "total": 25, "total_pages": 3 }
  }
}
```

**Errors** always have this shape, including the ones raised by middleware (missing token, unknown route, rate limit). For validation errors `data` maps each field to a message:

```json
{ "code": 409, "status": "Error", "message": "one or more seats already booked", "data": null }
```

| Status | Meaning |
|---|---|
| 400 | Invalid body, query parameter or id; validation errors |
| 401 | Missing, invalid or expired token; wrong credentials |
| 403 | The user's role is not allowed |
| 404 | Resource not found |
| 409 | Conflict: seat already booked, booking closed, email already registered, or data still referenced by other data |
| 429 | Rate limit exceeded; see the `Retry-After` header |
| 500 | Unexpected error; details are only written to the logs |

## Endpoints

| Area | Endpoints | Access |
|---|---|---|
| Auth | `POST /auth/register`, `/auth/login`, `/auth/refresh`, `/auth/logout` | public |
| Users | `GET /users/me`, `PUT /users/me`, `DELETE /users/me` | user |
| Genres, movies, theaters | `GET /`, `GET /:id` | user |
| | `POST /`, `PUT /:id`, `DELETE /:id` | admin |
| Studios | `GET /theaters/:theaterId/studios`, `GET /studios/:id` | user |
| | `POST /theaters/:theaterId/studios`, `PUT /studios/:id`, `DELETE /studios/:id` | admin |
| Seats | `GET /studios/:studioId/seats`, `GET /seats/:id` | user |
| | `POST /studios/:studioId/seats`, `PUT /seats/:id`, `DELETE /seats/:id` | admin |
| Showtimes | `GET /showtimes`, `GET /showtimes/:id`, `GET /showtimes/:id/seats` | user |
| | `POST /showtimes`, `PUT /showtimes/:id`, `DELETE /showtimes/:id` | admin |
| Bookings | `POST /bookings`, `GET /bookings/me`, `GET /bookings/:id`, `POST /bookings/:id/cancel` | user |
| Payments | `POST /payments`, `GET /payments/:id`, `POST /payments/:id/confirm` | user |

Outside `/api/v1`: `GET /livez`, `GET /readyz` (checks MySQL and Redis, 503 when not ready) and `GET /metrics`.

The full contract (request bodies, responses and the error codes of every endpoint) is in [`docs/openapi.yaml`](docs/openapi.yaml), an OpenAPI 3.0 file. To browse it, import it into [Swagger Editor](https://editor.swagger.io) (File, Import file), Postman or Insomnia, or serve it locally:

```bash
docker run --rm -p 8081:8080 -e SWAGGER_JSON=/spec/openapi.yaml -v "$(pwd)/docs:/spec" swaggerapi/swagger-ui
```

Then open http://localhost:8081. In Git Bash on Windows prefix the command with `MSYS_NO_PATHCONV=1`.

**Showtime filters.** `GET /showtimes?movie_id=3&theater_id=2&date=2026-12-20&page=1&limit=10`. All filters are optional and can be combined. `date` is `YYYY-MM-DD` in the server's time zone and matches showtimes that start that day.

**Seat map.** `GET /showtimes/:id/seats` returns every seat of the studio with a status:

```json
{
  "showtime_id": 2, "studio_id": 1, "price": 35000,
  "summary": { "total": 7, "available": 5, "locked": 0, "booked": 2 },
  "seats": [ { "seat_id": 2, "row_label": "A", "col_number": 2, "seat_type": "regular", "status": "booked" } ]
}
```

- `booked`: a confirmed booking exists
- `locked`: a pending booking that has not expired yet, or an active Redis lock
- `available`: everything else

## Booking

1. `POST /bookings` with `{"showtime_id": 2, "seat_ids": [2, 3]}` locks the seats in Redis (for `SEAT_LOCK_MINUTES`) and creates a `pending` booking in one transaction.
2. `POST /payments` with `{"booking_Id": 22, "method": "qris"}` creates a payment for that booking (`method`: `qris` or `e_wallet`).
3. `POST /payments/:id/confirm` marks the payment `paid` and the booking `confirmed`.
4. An unpaid booking is marked `expired` by the background worker and its seats are released. `POST /bookings/:id/cancel` cancels a pending booking.

Rules:

- Booking closes **15 minutes before the showtime starts**.
- A booking holds at most **10 seats**.
- A seat can only belong to one active booking per showtime, even under concurrent requests.
- Movies, studios, theaters, seats and showtimes that are still referenced cannot be deleted (409). For example a showtime with bookings, or a studio with showtimes.

## Observability and operations

- **Health:** `/livez` always answers while the process runs; `/readyz` also checks MySQL and Redis.
- **Traces:** every request is traced with OpenTelemetry; the trace id is returned in the `X-Trace-Id` header and included in the logs. Browse traces in Jaeger.
- **Metrics:** Prometheus scrapes `/metrics`.
- **Shutdown:** on Ctrl+C or SIGTERM the server stops accepting requests and drains in-flight ones (up to 10 seconds), lets the expiry worker finish its current run, then closes Redis and MySQL and flushes traces.
- **Rate limit:** counters live in the memory of one process. Behind a reverse proxy, configure Fiber to trust it, otherwise every request appears to come from the proxy's IP.

## Testing

```bash
go test ./... -count=1
```

- **Unit tests** (services, handlers, middleware, config, worker) need no external services.
- **Integration tests** in `internal/test` use a real MySQL and Redis: seat availability, booking and payment flow, concurrent booking, cancel versus confirm races, pagination, filters and delete conflicts. They read `DB_DSN_TEST` from the environment or from a `.env.test` file (copy `.env.test.example`), and are skipped when it is not set. The test database must already be migrated. They call `FlushDB` on Redis database `REDIS_DB_TEST` (default 15), so never point it at the Redis database the app uses.
- **CI** (`.github/workflows/ci.yml`) runs on every push and pull request: formatting, `go vet`, build, migrations on a clean MySQL, and all tests with MySQL and Redis service containers. A second job runs `python scripts/check_openapi.py`, which validates `docs/openapi.yaml` and fails when a route or a status code in it no longer matches the handlers.

## Project structure

```
cmd/                entry point and dependency wiring
internal/
  handler/          HTTP layer: bind and validate input, map errors to status codes
  service/          business logic and transactions
  repository/       database access (GORM)
  models/           table models
  dto/              request and response structs
  errors/           domain errors
  routes/           route registration
  worker/           booking expiry worker
  seeders/          admin seeder
  test/             integration tests
middleware/         JWT auth, role check, CORS, rate limit, request logger
pkg/                config, database, jwt, redis, logger, telemetry, utils
migrations/         SQL migrations (golang-migrate)
prometheus/         Prometheus scrape config
```

Request flow: `Route -> Middleware -> Handler -> Service -> Repository -> MySQL / Redis`.
