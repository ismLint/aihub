//go:build integration

package integration

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/ismlint/aihub/backend/internal/auth"
	chatservice "github.com/ismlint/aihub/backend/internal/chat"
	"github.com/ismlint/aihub/backend/internal/conversations"
	"github.com/ismlint/aihub/backend/internal/credentials"
	providercrypto "github.com/ismlint/aihub/backend/internal/crypto"
	"github.com/ismlint/aihub/backend/internal/domain"
	"github.com/ismlint/aihub/backend/internal/gateway"
	"github.com/ismlint/aihub/backend/internal/repository"
	"github.com/ismlint/aihub/backend/internal/users"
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
			for i := 0; i < 3; i++ {
				if err := goose.Down(db, "../../migrations"); err != nil {
					t.Errorf("migrate down: %v", err)
					break
				}
			}
		}
	}()

	assertTables := func(expected int) {
		var count int
		if err := db.QueryRow("SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public' AND table_name IN ('users', 'provider_connections', 'conversations', 'messages', 'sessions')").Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != expected {
			t.Fatalf("expected %d Phase 3.1 tables, got %d", expected, count)
		}
	}

	assertTables(5)

	ctx := context.Background()
	pool, err := pgxPool(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	repositories := repository.NewPostgresRepositories(pool)
	service := auth.NewService(repositories.Users)
	registered, err := service.Register(ctx, "registered_user", "REGISTERED@EXAMPLE.TEST", "SecurePassword123!")
	if err != nil {
		t.Fatal(err)
	}
	var persistedHash string
	if err := db.QueryRowContext(ctx, "SELECT password_hash FROM users WHERE id = $1", registered.ID).Scan(&persistedHash); err != nil {
		t.Fatal(err)
	}
	if persistedHash == "SecurePassword123!" || persistedHash == "" {
		t.Fatal("persisted password is plaintext or empty")
	}
	if _, err := service.VerifyCredentials(ctx, "registered@example.test", "SecurePassword123!"); err != nil {
		t.Fatalf("verify persisted password: %v", err)
	}
	tokenManager, err := auth.NewTokenManager(auth.TokenConfig{Secret: "01234567890123456789012345678901", Issuer: "integration", Audience: "integration", AccessTTL: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	sessionService := auth.NewSessionService(repositories.Users, repositories.Sessions, tokenManager, time.Hour)
	login, err := sessionService.Login(ctx, "registered@example.test", "SecurePassword123!")
	if err != nil {
		t.Fatal(err)
	}
	var storedHash []byte
	if err := db.QueryRowContext(ctx, "SELECT refresh_token_hash FROM sessions WHERE user_id = $1", registered.ID).Scan(&storedHash); err != nil {
		t.Fatal(err)
	}
	if string(storedHash) == login.RefreshToken || len(storedHash) != 32 {
		t.Fatal("refresh token was not stored as a SHA-256 hash")
	}
	rotated, err := sessionService.Refresh(ctx, login.RefreshToken)
	if err != nil || rotated.RefreshToken == login.RefreshToken {
		t.Fatalf("refresh rotation = %v, %v", rotated.RefreshToken, err)
	}
	if _, err := sessionService.Refresh(ctx, login.RefreshToken); !errors.Is(err, auth.ErrInvalidRefreshToken) {
		t.Fatalf("reused refresh token error = %v", err)
	}
	concurrentLogin, err := sessionService.Login(ctx, "registered@example.test", "SecurePassword123!")
	if err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 2)
	var wait sync.WaitGroup
	for i := 0; i < 2; i++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			_, refreshErr := sessionService.Refresh(ctx, concurrentLogin.RefreshToken)
			results <- refreshErr
		}()
	}
	wait.Wait()
	close(results)
	successes := 0
	for refreshErr := range results {
		if refreshErr == nil {
			successes++
		} else if !errors.Is(refreshErr, auth.ErrInvalidRefreshToken) {
			t.Fatalf("concurrent refresh error = %v", refreshErr)
		}
	}
	if successes != 1 {
		t.Fatalf("concurrent refresh successes = %d, want 1", successes)
	}
	var sessionCount int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM sessions WHERE user_id = $1", registered.ID).Scan(&sessionCount); err != nil {
		t.Fatal(err)
	}
	if sessionCount < 2 {
		t.Fatalf("expected persisted rotated sessions, got %d", sessionCount)
	}
	profileService := users.NewService(repositories.Users, repositories.Sessions)
	newUsername := "profile_user"
	newEmail := "PROFILE@EXAMPLE.TEST"
	profile, err := profileService.UpdateProfile(ctx, registered.ID, &newUsername, &newEmail)
	if err != nil || profile.Username != newUsername || profile.Email != "profile@example.test" {
		t.Fatalf("profile update = %+v, error = %v", profile, err)
	}
	var updatedHash string
	if err := db.QueryRowContext(ctx, "SELECT password_hash FROM users WHERE id = $1", registered.ID).Scan(&updatedHash); err != nil {
		t.Fatal(err)
	}
	rotatedClaims, err := tokenManager.ValidateAccess(rotated.AccessToken)
	if err != nil {
		t.Fatal(err)
	}
	if err := profileService.ChangePassword(ctx, registered.ID, rotatedClaims.SessionID, "SecurePassword123!", "NewSecurePassword456!"); err != nil {
		t.Fatal(err)
	}
	var changedHash string
	if err := db.QueryRowContext(ctx, "SELECT password_hash FROM users WHERE id = $1", registered.ID).Scan(&changedHash); err != nil {
		t.Fatal(err)
	}
	if changedHash == updatedHash || changedHash == "NewSecurePassword456!" {
		t.Fatal("password hash was not replaced safely")
	}
	if _, err := sessionService.Login(ctx, "profile@example.test", "NewSecurePassword456!"); err != nil {
		t.Fatalf("login with updated profile credentials: %v", err)
	}
	user, err := repositories.Users.Create(ctx, domain.User{Username: "schema-test", Email: "schema-test@example.test"}, "argon2id-placeholder")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repositories.Users.Create(ctx, domain.User{Username: "SCHEMA-TEST", Email: "other@example.test"}, "argon2id-placeholder"); !errors.Is(err, repository.ErrConflict) {
		t.Fatalf("duplicate username error = %v", err)
	}
	if _, err := repositories.Users.Create(ctx, domain.User{Username: "other", Email: "SCHEMA-TEST@EXAMPLE.TEST"}, "argon2id-placeholder"); !errors.Is(err, repository.ErrConflict) {
		t.Fatalf("duplicate email error = %v", err)
	}
	duplicateEmail := "schema-test@example.test"
	if _, err := profileService.UpdateProfile(ctx, registered.ID, nil, &duplicateEmail); !errors.Is(err, repository.ErrConflict) {
		t.Fatalf("duplicate profile email error = %v", err)
	}
	if _, err := db.ExecContext(ctx, "DELETE FROM users WHERE id = $1", registered.ID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM sessions WHERE user_id = $1", registered.ID).Scan(&sessionCount); err != nil {
		t.Fatal(err)
	}
	if sessionCount != 0 {
		t.Fatalf("expected session cascade delete, got %d", sessionCount)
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
	otherUser, err := repositories.Users.Create(ctx, domain.User{Username: "schema-other", Email: "schema-other@example.test"}, "argon2id-placeholder")
	if err != nil {
		t.Fatal(err)
	}
	secretBox, err := providercrypto.NewSecretBox(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	credentialService := credentials.NewService(repositories.Connections, secretBox)
	secureConnection, err := credentialService.Create(ctx, user.ID, "openai", "Secure", "sk-integration-placeholder")
	if err != nil {
		t.Fatal(err)
	}
	var storedCiphertext, storedNonce []byte
	if err := db.QueryRowContext(ctx, "SELECT encrypted_api_key, api_key_nonce FROM provider_connections WHERE id = $1", secureConnection.ID).Scan(&storedCiphertext, &storedNonce); err != nil {
		t.Fatal(err)
	}
	if string(storedCiphertext) == "sk-integration-placeholder" || len(storedNonce) != 12 {
		t.Fatal("provider API key was not encrypted")
	}
	decrypted, err := secretBox.Decrypt(storedCiphertext, storedNonce)
	if err != nil || string(decrypted) != "sk-integration-placeholder" {
		t.Fatalf("provider API key decrypt = %q, %v", decrypted, err)
	}
	if _, err := credentialService.Get(ctx, otherUser.ID, secureConnection.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("cross-user provider connection error = %v", err)
	}
	integrationAdapter := &fakeGatewayAdapter{}
	gatewayService := gateway.NewService(repositories.Connections, secretBox, integrationAdapter)
	completion, err := gatewayService.Complete(ctx, user.ID, "integration-request", gateway.CompletionRequest{ProviderConnectionID: secureConnection.ID, Model: "test-model", Messages: []gateway.Message{{Role: "user", Content: "hello"}}})
	if err != nil || integrationAdapter.apiKey != "sk-integration-placeholder" || completion.AssistantMessage.Content != "integration response" {
		t.Fatalf("gateway completion = %+v, adapter key=%q, error=%v", completion, integrationAdapter.apiKey, err)
	}
	var streamEvents []gateway.StreamEvent
	if err := gatewayService.Stream(ctx, user.ID, "integration-stream", gateway.CompletionRequest{ProviderConnectionID: secureConnection.ID, Model: "test-model", Messages: []gateway.Message{{Role: "user", Content: "hello"}}}, func(event gateway.StreamEvent) error {
		streamEvents = append(streamEvents, event)
		return nil
	}); err != nil || len(streamEvents) != 3 || streamEvents[1].Text != "integration stream" {
		t.Fatalf("gateway stream events = %+v, error=%v", streamEvents, err)
	}
	historyConversation, err := repositories.Conversations.Create(ctx, domain.Conversation{UserID: user.ID, ProviderConnectionID: &secureConnection.ID, Title: "History test"})
	if err != nil {
		t.Fatal(err)
	}
	historyService := chatservice.NewService(gatewayService, conversations.NewService(repositories.Conversations, repositories.Messages, repositories.Connections))
	if _, err := historyService.Complete(ctx, user.ID, "history-complete", &historyConversation.ID, gateway.CompletionRequest{ProviderConnectionID: secureConnection.ID, Model: "test-model", Messages: []gateway.Message{{Role: "user", Content: "persist me"}}}); err != nil {
		t.Fatal(err)
	}
	var historyMessageCount int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM messages WHERE conversation_id = $1", historyConversation.ID).Scan(&historyMessageCount); err != nil {
		t.Fatal(err)
	}
	if historyMessageCount != 2 {
		t.Fatalf("expected persisted user and assistant messages, got %d", historyMessageCount)
	}
	if err := historyService.Stream(ctx, user.ID, "history-stream", &historyConversation.ID, gateway.CompletionRequest{ProviderConnectionID: secureConnection.ID, Model: "test-model", Messages: []gateway.Message{{Role: "user", Content: "stream me"}}}, func(gateway.StreamEvent) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM messages WHERE conversation_id = $1", historyConversation.ID).Scan(&historyMessageCount); err != nil {
		t.Fatal(err)
	}
	if historyMessageCount != 4 {
		t.Fatalf("expected one user and one assistant message for stream, got %d", historyMessageCount)
	}
	errorConversation, err := repositories.Conversations.Create(ctx, domain.Conversation{UserID: user.ID, ProviderConnectionID: &secureConnection.ID, Title: "Provider error"})
	if err != nil {
		t.Fatal(err)
	}
	integrationAdapter.completeErr = errors.New("provider test failure")
	if _, err := historyService.Complete(ctx, user.ID, "history-error", &errorConversation.ID, gateway.CompletionRequest{ProviderConnectionID: secureConnection.ID, Model: "test-model", Messages: []gateway.Message{{Role: "user", Content: "keep user"}}}); err == nil {
		t.Fatal("expected provider error")
	}
	integrationAdapter.completeErr = nil
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM messages WHERE conversation_id = $1", errorConversation.ID).Scan(&historyMessageCount); err != nil {
		t.Fatal(err)
	}
	if historyMessageCount != 1 {
		t.Fatalf("expected only user message after provider error, got %d", historyMessageCount)
	}

	replacementKey := "sk-replaced-placeholder"
	if _, err := credentialService.Update(ctx, user.ID, secureConnection.ID, nil, &replacementKey); err != nil {
		t.Fatal(err)
	}
	if err := credentialService.Delete(ctx, user.ID, secureConnection.ID); err != nil {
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
	pagedConversations, ok := repositories.Conversations.(repository.PagedConversationRepository)
	if !ok {
		t.Fatal("conversation repository does not support pagination")
	}
	conversationPage, err := pagedConversations.ListByUserPage(ctx, user.ID, 1, 0)
	if err != nil || len(conversationPage.Items) != 1 || !conversationPage.HasMore {
		t.Fatalf("conversation page = %+v, error=%v", conversationPage, err)
	}
	pagedMessages, ok := repositories.Messages.(repository.PagedMessageRepository)
	if !ok {
		t.Fatal("message repository does not support pagination")
	}
	messagePage, err := pagedMessages.ListByConversationPage(ctx, conversation.ID, 1, 0)
	if err != nil || len(messagePage.Items) != 1 || messagePage.HasMore {
		t.Fatalf("message page = %+v, error=%v", messagePage, err)
	}
	deletable, ok := repositories.Conversations.(repository.ConversationDeleter)
	if !ok {
		t.Fatal("conversation repository does not support deletion")
	}
	if err := deletable.Delete(ctx, user.ID, historyConversation.ID); err != nil {
		t.Fatal(err)
	}
	var deletedMessageCount int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM messages WHERE conversation_id = $1", historyConversation.ID).Scan(&deletedMessageCount); err != nil {
		t.Fatal(err)
	}
	if deletedMessageCount != 0 {
		t.Fatal("expected conversation deletion to cascade to messages")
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
		t.Fatalf("migrate down provider connections: %v", err)
	}
	if err := goose.Down(db, "../../migrations"); err != nil {
		t.Fatalf("migrate down sessions: %v", err)
	}
	if err := goose.Down(db, "../../migrations"); err != nil {
		t.Fatalf("migrate down foundation: %v", err)
	}
	down = false
	assertTables(0)
}

type fakeGatewayAdapter struct {
	apiKey      string
	completeErr error
}

func (a *fakeGatewayAdapter) ID() string { return "openai" }
func (a *fakeGatewayAdapter) Complete(_ context.Context, apiKey string, request gateway.CompletionRequest) (gateway.CompletionResponse, error) {
	a.apiKey = apiKey
	if a.completeErr != nil {
		return gateway.CompletionResponse{}, a.completeErr
	}
	return gateway.CompletionResponse{Model: request.Model, AssistantMessage: gateway.Message{Role: "assistant", Content: "integration response"}}, nil
}

func (a *fakeGatewayAdapter) Stream(_ context.Context, apiKey string, request gateway.CompletionRequest, emit func(gateway.StreamEvent) error) error {
	a.apiKey = apiKey
	if err := emit(gateway.StreamEvent{Type: gateway.StreamMessageStart}); err != nil {
		return err
	}
	if err := emit(gateway.StreamEvent{Type: gateway.StreamContentDelta, Text: "integration stream"}); err != nil {
		return err
	}
	return emit(gateway.StreamEvent{Type: gateway.StreamMessageEnd, FinishReason: "stop"})
}

func pgxPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	return pgxpool.New(ctx, databaseURL)
}
