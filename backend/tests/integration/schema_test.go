//go:build integration

package integration

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"

	"github.com/ismlint/aihub/backend/internal/domain"
	"github.com/ismlint/aihub/backend/internal/repository"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func TestSchemaAndRepositories(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("integration test requires DATABASE_URL")
	}
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.PingContext(context.Background()); err != nil {
		t.Fatalf("database unavailable: %v", err)
	}
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatal(err)
	}
	if err := goose.Up(db, "../../migrations"); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	down := true
	defer func() {
		if down {
			if err := goose.Down(db, "../../migrations"); err != nil {
				t.Errorf("migrate down: %v", err)
			}
		}
	}()

	assertTables := func(expected int) {
		var count int
		if err := db.QueryRow("SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public' AND table_name IN ('users', 'provider_connections', 'conversations', 'messages')").Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != expected {
			t.Fatalf("expected %d Phase 3.1 tables, got %d", expected, count)
		}
	}

	assertTables(4)

	ctx := context.Background()
	pool, err := pgxPool(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	repositories := repository.NewPostgresRepositories(pool)
	user, err := repositories.Users.Create(ctx, domain.User{Username: "schema-test", Email: "schema-test@example.test", PasswordHash: "argon2id-placeholder"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repositories.Users.Create(ctx, domain.User{Username: "SCHEMA-TEST", Email: "other@example.test", PasswordHash: "argon2id-placeholder"}); !errors.Is(err, repository.ErrConflict) {
		t.Fatalf("duplicate username error = %v", err)
	}
	if _, err := repositories.Users.Create(ctx, domain.User{Username: "other", Email: "SCHEMA-TEST@EXAMPLE.TEST", PasswordHash: "argon2id-placeholder"}); !errors.Is(err, repository.ErrConflict) {
		t.Fatalf("duplicate email error = %v", err)
	}

	connection, err := repositories.Connections.Create(ctx, domain.ProviderConnection{UserID: user.ID, Provider: "openai", Name: "work"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repositories.Connections.Create(ctx, domain.ProviderConnection{UserID: user.ID, Provider: "openai", Name: "work"}); !errors.Is(err, repository.ErrConflict) {
		t.Fatalf("duplicate connection error = %v", err)
	}
	if _, err := repositories.Connections.Create(ctx, domain.ProviderConnection{UserID: user.ID, Provider: "openai", Name: "personal"}); err != nil {
		t.Fatal(err)
	}
	otherUser, err := repositories.Users.Create(ctx, domain.User{Username: "schema-other", Email: "schema-other@example.test", PasswordHash: "argon2id-placeholder"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repositories.Conversations.Create(ctx, domain.Conversation{UserID: otherUser.ID, ProviderConnectionID: &connection.ID, Title: "wrong owner"}); err == nil {
		t.Fatal("expected owner-scoped provider connection foreign key error")
	}

	conversation, err := repositories.Conversations.Create(ctx, domain.Conversation{UserID: user.ID, ProviderConnectionID: &connection.ID, Title: "Schema test"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repositories.Messages.Create(ctx, domain.Message{ConversationID: conversation.ID, Role: domain.MessageRoleUser, Content: "hello"}); err != nil {
		t.Fatal(err)
	}
	if _, err := repositories.Messages.Create(ctx, domain.Message{ConversationID: conversation.ID, Role: domain.MessageRole("invalid"), Content: "bad"}); err == nil {
		t.Fatal("expected invalid role constraint error")
	}
	if _, err := repositories.Messages.Create(ctx, domain.Message{Role: domain.MessageRoleUser, Content: "orphan"}); err == nil {
		t.Fatal("expected message foreign key error")
	}

	if _, err := db.ExecContext(ctx, "DELETE FROM provider_connections WHERE id = $1", connection.ID); err != nil {
		t.Fatal(err)
	}
	var providerConnectionID sql.NullString
	if err := db.QueryRowContext(ctx, "SELECT provider_connection_id::text FROM conversations WHERE id = $1", conversation.ID).Scan(&providerConnectionID); err != nil {
		t.Fatal(err)
	}
	if providerConnectionID.Valid {
		t.Fatalf("expected provider connection to be nulled after delete, got %s", providerConnectionID.String)
	}

	var messageCount int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM messages WHERE conversation_id = $1", conversation.ID).Scan(&messageCount); err != nil {
		t.Fatal(err)
	}
	if messageCount != 1 {
		t.Fatalf("expected one valid message, got %d", messageCount)
	}
	if _, err := db.ExecContext(ctx, "DELETE FROM users WHERE id = $1", user.ID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM conversations WHERE id = $1", conversation.ID).Scan(&messageCount); err != nil {
		t.Fatal(err)
	}
	if messageCount != 0 {
		t.Fatal("expected user delete to cascade to conversation")
	}

	if err := goose.Down(db, "../../migrations"); err != nil {
		t.Fatalf("migrate down: %v", err)
	}
	down = false
	assertTables(0)
}

func pgxPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	return pgxpool.New(ctx, databaseURL)
}
