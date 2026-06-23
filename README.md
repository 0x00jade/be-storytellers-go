# be-storytellers-go

Go/Gin backend for the StoryTeller platform — a full REST API for publishing and reading serialized stories.

Converted from the original Spring Boot service (`be-storytellers`).

---

## Tech Stack

| Layer       | Technology                        |
|-------------|-----------------------------------|
| Language    | Go 1.23                           |
| HTTP        | Gin v1.10                         |
| Database    | PostgreSQL 16 (pgx v5 pool)       |
| Cache       | Redis 7                           |
| Auth        | Google OAuth → JWT (HS256)        |
| Storage     | AWS S3 (pre-signed URL upload)    |
| CORS        | gin-contrib/cors                  |

---

## Project Structure

```
.
├── cmd/server/main.go          # Entrypoint, DI wiring, graceful shutdown
├── config/config.go            # All env-var config with defaults
├── migrations/001_init.sql     # Full DB schema (PostgreSQL)
├── docker-compose.yml          # Local PostgreSQL + Redis
├── .env.example                # All supported environment variables
└── internal/
    ├── apperr/     # Typed application errors (HTTP status + error code)
    ├── auth/       # JWT sign/verify/blacklist; principal extraction
    ├── cache/      # Redis client wrapper
    ├── db/         # pgxpool connection
    ├── dto/        # Request/response JSON shapes (transport layer)
    ├── handler/    # Gin handlers (thin — delegate to services)
    ├── httpx/      # APIResponse[T] + PageResponse[T] envelope helpers
    ├── middleware/ # Auth (Bearer JWT), RequireAuth guard, panic recovery
    ├── models/     # DB row structs
    ├── repository/ # SQL queries (pgx — no ORM)
    ├── router/     # Route registration
    ├── service/    # Business logic
    ├── storage/    # S3 pre-sign helper
    └── util/       # Slug generation
```

---

## Quick Start

### 1. Start Infrastructure

```bash
docker compose up -d
```

This starts:
- PostgreSQL on `localhost:5432` (db: `storytellers`, user/pass: `dev/dev`)
- Redis on `localhost:6380` (password: `root`)

### 2. Apply DB Schema

```bash
psql postgres://dev:dev@localhost:5432/storytellers -f migrations/001_init.sql
```

### 3. Configure Environment

```bash
cp .env.example .env
# edit .env — see Configuration section below
```

### 4. Run

```bash
go run ./cmd/server
# or build first:
go build -o storytellers ./cmd/server && ./storytellers
```

Server starts on `http://localhost:8080` by default.

### Health Check

```
GET /health
→ 200 { "status": "UP" }
```

---

## Configuration

All config is read from environment variables. Defaults are suitable for local development (matching the `docker-compose.yml` services).

| Variable                  | Default                                              | Description                                 |
|---------------------------|------------------------------------------------------|---------------------------------------------|
| `PORT`                    | `8080`                                               | HTTP listen port                            |
| `GIN_MODE`                | `debug`                                              | Gin mode: `debug` / `release` / `test`      |
| `DATABASE_URL`            | `postgres://dev:dev@localhost:5432/storytellers?sslmode=disable` | Full PostgreSQL DSN          |
| `REDIS_HOST`              | `localhost`                                          | Redis hostname                              |
| `REDIS_PORT`              | `6380`                                               | Redis port                                  |
| `REDIS_PASSWORD`          | `root`                                               | Redis password                              |
| `JWT_SECRET`              | `supersecretkey256bitminimumrequiredforsecurity`     | HMAC-SHA256 signing secret (min 32 chars)   |
| `JWT_ACCESS_TOKEN_EXPIRY` | `300` (5 min)                                        | Access token TTL in seconds or Go duration  |
| `JWT_REFRESH_TOKEN_EXPIRY`| `604800` (7 days)                                    | Refresh token TTL in seconds or Go duration |
| `AWS_REGION`              | `ap-southeast-1`                                     | AWS region for S3                           |
| `S3_BUCKET`               | `projectdemo01`                                      | S3 bucket name for uploads                  |
| `CORS_ALLOWED_ORIGIN`     | `http://localhost:3000`                              | Single allowed CORS origin                  |
| `FRONTEND_URL`            | `http://localhost:3000`                              | Frontend public URL (used in email links)   |

> **Production**: set `GIN_MODE=release`, use a strong random `JWT_SECRET`, and configure real AWS credentials via instance profile or `AWS_ACCESS_KEY_ID` / `AWS_SECRET_ACCESS_KEY`.

---

## Response Envelope

Every endpoint returns the same JSON envelope:

```jsonc
// Success
{ "success": true, "data": <payload> }

// Paginated success
{
  "success": true,
  "data": {
    "content": [...],
    "page": 0,
    "size": 20,
    "total": 100,
    "totalPages": 5
  }
}

// Error
{ "success": false, "message": "Human-readable error", "code": "ERROR_CODE" }
```

Pagination is **zero-indexed** (`page=0` is the first page).

---

## Authentication

The API uses **Google OAuth → JWT** flow:

1. Client exchanges a Google `accessToken` for app JWTs via `POST /api/v1/auth/verify-token`.
2. Include the access token in every protected request: `Authorization: Bearer <accessToken>`.
3. When the access token expires, use `POST /api/v1/auth/refresh` with the refresh token.
4. Logout blacklists the JTI in Redis.

Protected routes are marked **🔒 Auth required** in the API reference below.

---

## API Reference

See [docs/api.md](docs/api.md) for the full endpoint reference.

---

## Running Tests

```bash
go test ./...
```

---

## Building for Production

```bash
GIN_MODE=release go build -ldflags="-s -w" -o storytellers ./cmd/server
```
