# AI Hub Backend

Phase 3.0 provides the backend foundation only. It is a small Go modular monolith using `net/http`, `pgx/v5`, `log/slog` and Goose migration tooling. No users, auth, JWT, providers, credentials or chat business endpoints are implemented yet.

## Structure

```text
backend/
├── cmd/api/                 # process entrypoint and graceful shutdown
├── internal/config/         # environment configuration and validation
├── internal/database/       # pgxpool creation, ping and close ownership
├── internal/handler/        # health/readiness/version handlers
├── internal/middleware/     # request ID, slog logging, panic recovery
├── internal/response/       # JSON success/error envelopes
├── internal/server/         # router and HTTP server construction
├── migrations/              # Goose instructions; no business tables yet
├── Dockerfile
├── docker-compose.yml
└── go.mod
```

## Requirements

- Go 1.23 or newer
- PostgreSQL 16 or Docker Compose
- Goose CLI v3.24.3 for migrations

Copy `.env.example` to `.env` for local reference. The application reads environment variables directly; it does not load `.env` automatically.
For Compose, set a local `POSTGRES_PASSWORD` in `.env`; `.env` is ignored by Git.

Required variable:

```text
DATABASE_URL=postgres://aihub:<local-password>@localhost:5432/aihub?sslmode=disable
```

Optional variables and defaults are documented in `.env.example`:

- `APP_ENV=development`
- `HTTP_ADDR=:8080`
- `HTTP_READ_TIMEOUT=5s`
- `HTTP_READ_HEADER_TIMEOUT=2s`
- `HTTP_WRITE_TIMEOUT=10s`
- `HTTP_IDLE_TIMEOUT=60s`
- `HTTP_SHUTDOWN_TIMEOUT=10s`

## Run locally

Start PostgreSQL, export the variables, then run:

```bash
cd backend
export DATABASE_URL='postgres://aihub:<local-password>@localhost:5432/aihub?sslmode=disable'
go run ./cmd/api
```

The process handles SIGINT/SIGTERM, stops accepting new requests, waits up to `HTTP_SHUTDOWN_TIMEOUT`, and closes the pgx pool.

## Docker Compose

From `backend/`:

```bash
cp .env.example .env
# Replace POSTGRES_PASSWORD in .env with a local value.
docker compose up --build
```

PostgreSQL has a healthcheck; the API waits for that health state before starting. Stop the stack with `docker compose down`.

## Migrations

No business migration is included in Phase 3.0. When a migration is introduced:

```bash
go install github.com/pressly/goose/v3/cmd/goose@v3.24.3
goose -dir migrations postgres "$DATABASE_URL" up
goose -dir migrations postgres "$DATABASE_URL" down
```

The repository also includes the equivalent command wrapper:

```bash
go run ./cmd/migrate -direction up
go run ./cmd/migrate -direction down
```

Do not put passwords, API keys or other secrets in migration files.

## Endpoints

- `GET /health` — HTTP process health; returns `200`.
- `GET /ready` — pings PostgreSQL; returns `200` when ready and `503` otherwise.
- `GET /api/v1` or `GET /api/v1/` — versioned API foundation response.

Errors use `{"error":{"code":"...","message":"...","requestId":"..."}}`. Every request receives an `X-Request-ID` response header. Structured logs contain request ID, method, path, status and duration; request bodies and secrets are not logged.

## Tests and checks

```bash
gofmt -w .
go vet ./...
go test ./...
go build ./cmd/api
```

The ordinary test suite uses `testing` and `httptest` only. PostgreSQL integration tests are intentionally not present yet and must be separated when introduced.
