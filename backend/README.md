# AI Hub Backend

The backend is a Go modular monolith using `net/http`, `pgx/v5`, `log/slog` and Goose migration tooling. It includes registration/authentication, encrypted provider connections, the AI Gateway/SSE stream, and Phase 3.8 owner-scoped conversation history persistence.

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
├── migrations/              # Goose SQL migrations for the initial domain schema
├── tests/integration/        # PostgreSQL tests, built with the integration tag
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
- `PROVIDER_HTTP_TIMEOUT=30s`
- `PROVIDER_STREAM_TIMEOUT=5m`
- `JWT_SECRET`, `PROVIDER_ENCRYPTION_KEY` and the JWT issuer/audience are required for the API.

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

The Phase 3.1 foundation migration creates `users`, `provider_connections`,
`conversations` and `messages`. Apply it with:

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
- `POST /api/v1/chat/completions` — authenticated, non-streaming completion through an owned OpenAI, Gemini, Anthropic, or DeepSeek connection.
- `POST /api/v1/conversations`, `GET /api/v1/conversations`, `GET /api/v1/conversations/{id}`, `GET /api/v1/conversations/{id}/messages`, `DELETE /api/v1/conversations/{id}` — authenticated conversation and message history API.

Pass `conversation_id` to either completion endpoint to persist the latest user message and the successful assistant response. Streaming failures and cancellations do not persist a partial assistant message. No database migration was needed for Phase 3.8.

Errors use `{"error":{"code":"...","message":"...","requestId":"..."}}`. Every request receives an `X-Request-ID` response header. Structured logs contain request ID, method, path, status and duration; request bodies and secrets are not logged.

## Tests and checks

```bash
gofmt -w .
go vet ./...
go test ./...
go build ./cmd/api
go build ./cmd/migrate
```

The ordinary test suite excludes PostgreSQL integration tests. Run those separately
against a disposable database:

```bash
DATABASE_URL='postgres://aihub:<local-password>@localhost:5432/aihub?sslmode=disable' \
go test -tags=integration ./tests/integration -v
```
