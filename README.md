# Cinema Booking API

REST API for a cinema ticket booking system, built with Go, Fiber v3, GORM and MySQL. Seats are protected against double booking with a Redis seat lock plus database constraints, and pending bookings expire automatically.

## Features

- JWT authentication (access token + rotating refresh token), role-based access (`admin` / `user`)
- Master data: genres, movies, theaters, studios, seats, showtimes (admin-managed)
- Booking with seat locking (Redis Lua script) and a DB-level unique constraint on `(showtime_id, seat_id)`
- Payment simulation (QRIS / e-wallet) that confirms a booking
- Background worker that expires unpaid bookings and releases seats
- Structured logging (slog), OpenTelemetry tracing (Jaeger), `/livez` and `/readyz` health endpoints

## Tech stack

Go, Fiber v3, GORM (MySQL), Redis, golang-jwt, go-playground/validator, OpenTelemetry, Docker Compose.

## Getting started

Prerequisites: Go 1.26+, Docker, [golang-migrate](https://github.com/golang-migrate/migrate) CLI.

```bash
cp .env.example .env        # then edit the secrets
make up                     # MySQL, Redis, Jaeger
go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
make migrate-up
make run                    # http://localhost:3000
```

On startup the app seeds an admin user (`admin@gmail.com`) using `ADMIN_PASSWORD`. Jaeger UI: http://localhost:16686

## Environment variables

See [`.env.example`](.env.example). Tests use [`.env.test.example`](.env.test.example) (copy to `.env.test`, apply migrations to the test database first).

## Architecture

```
cmd/            entry point and dependency wiring
internal/
  handler/      HTTP layer (bind, validate, map errors to status codes)
  service/      business logic and transactions
  repository/   database access (GORM)
  models/       table models
  dto/          request / response structs
  errors/       domain errors
  routes/       route registration
  worker/       booking expiry worker
  seeders/      admin seeder
middleware/     auth (JWT), role check, request logger
pkg/            config, database, jwt, redis, logger, telemetry, utils
migrations/     SQL migrations (golang-migrate)
```

Request flow: `Route -> Middleware (JWT/role) -> Handler (DTO + validation) -> Service -> Repository -> MySQL/Redis`.

## Booking flow

1. `POST /api/v1/bookings` validates the showtime and seats, locks the seats in Redis (TTL = `SEAT_LOCK_MINUTES`), then creates the booking (`pending`) and `booking_seats` in one transaction.
2. `POST /api/v1/payments` creates a payment for the pending booking.
3. `POST /api/v1/payments/:id/confirm` marks the payment `paid` and the booking `confirmed`.
4. If unpaid, the worker marks the booking `expired` and releases the seats. `POST /api/v1/bookings/:id/cancel` cancels a pending booking.

## Endpoints (`/api/v1`)

| Area | Endpoints | Access |
|---|---|---|
| Auth | `POST /auth/register`, `/auth/login`, `/auth/refresh`, `/auth/logout` | public |
| Users | `GET/PUT/DELETE /users/me` | user |
| Genres, movies, theaters | `GET /`, `GET /:id` | user |
| | `POST /`, `PUT /:id`, `DELETE /:id` | admin |
| Studios | `GET /theaters/:theaterId/studios`, `GET /studios/:id` | user |
| | `POST /theaters/:theaterId/studios`, `PUT/DELETE /studios/:id` | admin |
| Seats | `GET /studios/:studioId/seats`, `GET /seats/:id` | user |
| | `POST /studios/:studioId/seats`, `PUT/DELETE /seats/:id` | admin |
| Showtimes | `GET /showtimes`, `GET /showtimes/:id` | user |
| | `POST /showtimes`, `PUT/DELETE /showtimes/:id` | admin |
| Bookings | `POST /bookings`, `GET /bookings/me`, `GET /bookings/:id`, `POST /bookings/:id/cancel` | user |
| Payments | `POST /payments`, `GET /payments/:id`, `POST /payments/:id/confirm` | user |

Health: `GET /livez`, `GET /readyz`.

## Testing

```bash
make test
```

Integration tests (booking/payment flow, concurrent booking, cancel vs confirm races) run only when `DB_DSN_TEST` is set; otherwise they are skipped.
