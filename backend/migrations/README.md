# Migrations

Phase 3.1 contains `00001_initial_schema.sql`; Phase 3.3 contains `00002_sessions.sql` for persistent refresh sessions; Phase 3.5 contains `00003_provider_connection_hints.sql` for safe credential display hints. Migrations must be applied in order. Session refresh rotation is implemented in the repository transaction and uses row locking.

Install the pinned Goose CLI version used by this project, then apply or roll back migrations:

```bash
go install github.com/pressly/goose/v3/cmd/goose@v3.24.3
goose -dir migrations postgres "$DATABASE_URL" up
goose -dir migrations postgres "$DATABASE_URL" down
```

Migration files must use Goose annotations and must not contain credentials or other secrets.
