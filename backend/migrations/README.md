# Migrations

Phase 3.1 contains the first migration, `00001_initial_schema.sql`. It creates users, provider connections, conversations and messages only. Authentication/session, catalog, credential lifecycle and audit tables are deferred.

Install the pinned Goose CLI version used by this project, then apply or roll back migrations:

```bash
go install github.com/pressly/goose/v3/cmd/goose@v3.24.3
goose -dir migrations postgres "$DATABASE_URL" up
goose -dir migrations postgres "$DATABASE_URL" down
```

Migration files must use Goose annotations and must not contain credentials or other secrets.
