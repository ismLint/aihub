package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/ismlint/aihub/backend/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepositories struct {
	Users         UserRepository
	Sessions      SessionRepository
	Connections   ProviderConnectionRepository
	Conversations ConversationRepository
	Messages      MessageRepository
}

func NewPostgresRepositories(pool *pgxpool.Pool) PostgresRepositories {
	return PostgresRepositories{
		Users:         postgresUsers{pool: pool},
		Sessions:      postgresSessions{pool: pool},
		Connections:   postgresConnections{pool: pool},
		Conversations: postgresConversations{pool: pool},
		Messages:      postgresMessages{pool: pool},
	}
}

type postgresSessions struct{ pool *pgxpool.Pool }

func (r postgresSessions) Create(ctx context.Context, session Session) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO sessions (id, user_id, family_id, refresh_token_hash, expires_at) VALUES ($1, $2, $3, $4, $5)`, session.ID, session.UserID, session.FamilyID, session.RefreshTokenHash, session.ExpiresAt)
	if err != nil {
		return fmt.Errorf("create session: %w", mapDatabaseError(err))
	}
	return nil
}

func (r postgresSessions) Rotate(ctx context.Context, oldHash []byte, replacement Session) (uuid.UUID, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return uuid.Nil, fmt.Errorf("begin session rotation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var userID uuid.UUID
	var familyID uuid.UUID
	var expiresAt time.Time
	var revokedAt pgtype.Timestamptz
	err = tx.QueryRow(ctx, `SELECT user_id, family_id, expires_at, revoked_at FROM sessions WHERE refresh_token_hash = $1 FOR UPDATE`, oldHash).Scan(&userID, &familyID, &expiresAt, &revokedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, ErrInvalidSession
		}
		return uuid.Nil, fmt.Errorf("lock session for rotation: %w", err)
	}
	if revokedAt.Valid || !expiresAt.After(time.Now()) {
		_, _ = tx.Exec(ctx, `UPDATE sessions SET revoked_at = COALESCE(revoked_at, CURRENT_TIMESTAMP) WHERE family_id = $1`, familyID)
		return uuid.Nil, ErrInvalidSession
	}
	now := time.Now()
	if _, err := tx.Exec(ctx, `UPDATE sessions SET revoked_at = $1, last_used_at = $1 WHERE refresh_token_hash = $2`, now, oldHash); err != nil {
		return uuid.Nil, fmt.Errorf("revoke rotated session: %w", err)
	}
	replacement.UserID = userID
	replacement.FamilyID = familyID
	if _, err := tx.Exec(ctx, `INSERT INTO sessions (id, user_id, family_id, refresh_token_hash, expires_at) VALUES ($1, $2, $3, $4, $5)`, replacement.ID, replacement.UserID, replacement.FamilyID, replacement.RefreshTokenHash, replacement.ExpiresAt); err != nil {
		return uuid.Nil, fmt.Errorf("create rotated session: %w", mapDatabaseError(err))
	}
	if err := tx.Commit(ctx); err != nil {
		return uuid.Nil, fmt.Errorf("commit session rotation: %w", err)
	}
	return userID, nil
}

func (r postgresSessions) Revoke(ctx context.Context, sessionID, userID uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `UPDATE sessions SET revoked_at = COALESCE(revoked_at, CURRENT_TIMESTAMP), last_used_at = CURRENT_TIMESTAMP WHERE id = $1 AND user_id = $2`, sessionID, userID)
	if err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}
	return nil
}

func (r postgresSessions) RevokeOtherSessions(ctx context.Context, userID, exceptSessionID uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `UPDATE sessions SET revoked_at = COALESCE(revoked_at, CURRENT_TIMESTAMP), last_used_at = CURRENT_TIMESTAMP WHERE user_id = $1 AND id <> $2 AND revoked_at IS NULL`, userID, exceptSessionID)
	if err != nil {
		return fmt.Errorf("revoke other sessions: %w", err)
	}
	return nil
}

func mapDatabaseError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrConflict
	}
	return err
}

type postgresUsers struct{ pool *pgxpool.Pool }

func (r postgresUsers) Create(ctx context.Context, user domain.User, passwordHash string) (domain.User, error) {
	if user.ID == uuid.Nil {
		user.ID = uuid.New()
	}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO users (id, username, email, password_hash)
		VALUES ($1, $2, $3, $4)
		RETURNING created_at, updated_at`, user.ID, user.Username, user.Email, passwordHash).
		Scan(&user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return domain.User{}, fmt.Errorf("create user: %w", mapDatabaseError(err))
	}
	return user, nil
}

func (r postgresUsers) GetByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	var user domain.User
	err := r.pool.QueryRow(ctx, `SELECT id, username, email, created_at, updated_at FROM users WHERE id = $1`, id).
		Scan(&user.ID, &user.Username, &user.Email, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return domain.User{}, fmt.Errorf("get user: %w", mapDatabaseError(err))
	}
	return user, nil
}

func (r postgresUsers) GetByEmail(ctx context.Context, email string) (UserCredential, error) {
	var credential UserCredential
	err := r.pool.QueryRow(ctx, `SELECT id, username, email, password_hash, created_at, updated_at FROM users WHERE lower(email) = lower($1)`, email).
		Scan(&credential.User.ID, &credential.User.Username, &credential.User.Email, &credential.PasswordHash, &credential.User.CreatedAt, &credential.User.UpdatedAt)
	if err != nil {
		return UserCredential{}, fmt.Errorf("get user by email: %w", mapDatabaseError(err))
	}
	return credential, nil
}

func (r postgresUsers) GetCredentialByID(ctx context.Context, id uuid.UUID) (UserCredential, error) {
	var credential UserCredential
	err := r.pool.QueryRow(ctx, `SELECT id, username, email, password_hash, created_at, updated_at FROM users WHERE id = $1`, id).
		Scan(&credential.User.ID, &credential.User.Username, &credential.User.Email, &credential.PasswordHash, &credential.User.CreatedAt, &credential.User.UpdatedAt)
	if err != nil {
		return UserCredential{}, fmt.Errorf("get user credential: %w", mapDatabaseError(err))
	}
	return credential, nil
}

func (r postgresUsers) UpdateProfile(ctx context.Context, id uuid.UUID, username, email *string) (domain.User, error) {
	var user domain.User
	err := r.pool.QueryRow(ctx, `UPDATE users SET username = COALESCE($2, username), email = COALESCE($3, email), updated_at = CURRENT_TIMESTAMP WHERE id = $1 RETURNING id, username, email, created_at, updated_at`, id, username, email).
		Scan(&user.ID, &user.Username, &user.Email, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return domain.User{}, fmt.Errorf("update user profile: %w", mapDatabaseError(err))
	}
	return user, nil
}

func (r postgresUsers) UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string) error {
	result, err := r.pool.Exec(ctx, `UPDATE users SET password_hash = $2, updated_at = CURRENT_TIMESTAMP WHERE id = $1`, id, passwordHash)
	if err != nil {
		return fmt.Errorf("update user password: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r postgresUsers) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

type postgresConnections struct{ pool *pgxpool.Pool }

func (r postgresConnections) Create(ctx context.Context, connection domain.ProviderConnection) (domain.ProviderConnection, error) {
	if connection.ID == uuid.Nil {
		connection.ID = uuid.New()
	}
	if connection.APIKeyHint == "" {
		connection.APIKeyHint = "••••"
	}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO provider_connections
		(id, user_id, provider, name, encrypted_api_key, api_key_nonce, key_version, api_key_hint)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING created_at, updated_at`, connection.ID, connection.UserID, connection.Provider,
		connection.Name, connection.EncryptedAPIKey, connection.APIKeyNonce, nullableString(connection.KeyVersion), connection.APIKeyHint).
		Scan(&connection.CreatedAt, &connection.UpdatedAt)
	if err != nil {
		return domain.ProviderConnection{}, fmt.Errorf("create provider connection: %w", mapDatabaseError(err))
	}
	return connection, nil
}

func (r postgresConnections) GetByID(ctx context.Context, userID, id uuid.UUID) (domain.ProviderConnection, error) {
	var connection domain.ProviderConnection
	var keyVersion pgtype.Text
	err := r.pool.QueryRow(ctx, `SELECT id, user_id, provider, name, encrypted_api_key, api_key_nonce, key_version, api_key_hint, created_at, updated_at FROM provider_connections WHERE user_id = $1 AND id = $2`, userID, id).
		Scan(&connection.ID, &connection.UserID, &connection.Provider, &connection.Name, &connection.EncryptedAPIKey, &connection.APIKeyNonce, &keyVersion, &connection.APIKeyHint, &connection.CreatedAt, &connection.UpdatedAt)
	if err != nil {
		return domain.ProviderConnection{}, fmt.Errorf("get provider connection: %w", mapDatabaseError(err))
	}
	if keyVersion.Valid {
		connection.KeyVersion = keyVersion.String
	}
	return connection, nil
}

func (r postgresConnections) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.ProviderConnection, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, user_id, provider, name, encrypted_api_key, api_key_nonce, key_version, api_key_hint, created_at, updated_at FROM provider_connections WHERE user_id = $1 ORDER BY created_at, id`, userID)
	if err != nil {
		return nil, fmt.Errorf("list provider connections: %w", err)
	}
	defer rows.Close()
	connections := make([]domain.ProviderConnection, 0)
	for rows.Next() {
		var connection domain.ProviderConnection
		var keyVersion pgtype.Text
		if err := rows.Scan(&connection.ID, &connection.UserID, &connection.Provider, &connection.Name, &connection.EncryptedAPIKey, &connection.APIKeyNonce, &keyVersion, &connection.APIKeyHint, &connection.CreatedAt, &connection.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan provider connection: %w", err)
		}
		if keyVersion.Valid {
			connection.KeyVersion = keyVersion.String
		}
		connections = append(connections, connection)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate provider connections: %w", err)
	}
	return connections, nil
}

func (r postgresConnections) Update(ctx context.Context, userID, id uuid.UUID, name *string, credential *EncryptedCredential) (domain.ProviderConnection, error) {
	var connection domain.ProviderConnection
	var keyVersion pgtype.Text
	var err error
	if credential == nil {
		err = r.pool.QueryRow(ctx, `UPDATE provider_connections SET name = COALESCE($3, name), updated_at = CURRENT_TIMESTAMP WHERE user_id = $1 AND id = $2 RETURNING id, user_id, provider, name, encrypted_api_key, api_key_nonce, key_version, api_key_hint, created_at, updated_at`, userID, id, name).
			Scan(&connection.ID, &connection.UserID, &connection.Provider, &connection.Name, &connection.EncryptedAPIKey, &connection.APIKeyNonce, &keyVersion, &connection.APIKeyHint, &connection.CreatedAt, &connection.UpdatedAt)
	} else {
		err = r.pool.QueryRow(ctx, `UPDATE provider_connections SET name = COALESCE($3, name), encrypted_api_key = $4, api_key_nonce = $5, key_version = $6, api_key_hint = $7, updated_at = CURRENT_TIMESTAMP WHERE user_id = $1 AND id = $2 RETURNING id, user_id, provider, name, encrypted_api_key, api_key_nonce, key_version, api_key_hint, created_at, updated_at`, userID, id, name, credential.Ciphertext, credential.Nonce, credential.KeyVersion, credential.Hint).
			Scan(&connection.ID, &connection.UserID, &connection.Provider, &connection.Name, &connection.EncryptedAPIKey, &connection.APIKeyNonce, &keyVersion, &connection.APIKeyHint, &connection.CreatedAt, &connection.UpdatedAt)
	}
	if err != nil {
		return domain.ProviderConnection{}, fmt.Errorf("update provider connection: %w", mapDatabaseError(err))
	}
	if keyVersion.Valid {
		connection.KeyVersion = keyVersion.String
	}
	return connection, nil
}

func (r postgresConnections) Delete(ctx context.Context, userID, id uuid.UUID) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM provider_connections WHERE user_id = $1 AND id = $2`, userID, id)
	if err != nil {
		return fmt.Errorf("delete provider connection: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

type postgresConversations struct{ pool *pgxpool.Pool }

func (r postgresConversations) Create(ctx context.Context, conversation domain.Conversation) (domain.Conversation, error) {
	if conversation.ID == uuid.Nil {
		conversation.ID = uuid.New()
	}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO conversations (id, user_id, provider_connection_id, title)
		VALUES ($1, $2, $3, $4)
		RETURNING created_at, updated_at`, conversation.ID, conversation.UserID, conversation.ProviderConnectionID, conversation.Title).
		Scan(&conversation.CreatedAt, &conversation.UpdatedAt)
	if err != nil {
		return domain.Conversation{}, fmt.Errorf("create conversation: %w", mapDatabaseError(err))
	}
	return conversation, nil
}

func (r postgresConversations) GetByID(ctx context.Context, userID, id uuid.UUID) (domain.Conversation, error) {
	var conversation domain.Conversation
	err := r.pool.QueryRow(ctx, `SELECT id, user_id, provider_connection_id, title, created_at, updated_at FROM conversations WHERE user_id = $1 AND id = $2`, userID, id).
		Scan(&conversation.ID, &conversation.UserID, &conversation.ProviderConnectionID, &conversation.Title, &conversation.CreatedAt, &conversation.UpdatedAt)
	if err != nil {
		return domain.Conversation{}, fmt.Errorf("get conversation: %w", mapDatabaseError(err))
	}
	return conversation, nil
}

func (r postgresConversations) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.Conversation, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, user_id, provider_connection_id, title, created_at, updated_at FROM conversations WHERE user_id = $1 ORDER BY updated_at DESC, id`, userID)
	if err != nil {
		return nil, fmt.Errorf("list conversations: %w", err)
	}
	defer rows.Close()
	conversations := make([]domain.Conversation, 0)
	for rows.Next() {
		var conversation domain.Conversation
		if err := rows.Scan(&conversation.ID, &conversation.UserID, &conversation.ProviderConnectionID, &conversation.Title, &conversation.CreatedAt, &conversation.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan conversation: %w", err)
		}
		conversations = append(conversations, conversation)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate conversations: %w", err)
	}
	return conversations, nil
}

func (r postgresConversations) ListByUserPage(ctx context.Context, userID uuid.UUID, limit, offset int) (ConversationPage, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, user_id, provider_connection_id, title, created_at, updated_at FROM conversations WHERE user_id = $1 ORDER BY updated_at DESC, id LIMIT $2 OFFSET $3`, userID, limit+1, offset)
	if err != nil {
		return ConversationPage{}, fmt.Errorf("list conversation page: %w", err)
	}
	defer rows.Close()
	items := make([]domain.Conversation, 0, limit)
	for rows.Next() {
		var conversation domain.Conversation
		if err := rows.Scan(&conversation.ID, &conversation.UserID, &conversation.ProviderConnectionID, &conversation.Title, &conversation.CreatedAt, &conversation.UpdatedAt); err != nil {
			return ConversationPage{}, fmt.Errorf("scan conversation page: %w", err)
		}
		items = append(items, conversation)
	}
	if err := rows.Err(); err != nil {
		return ConversationPage{}, fmt.Errorf("iterate conversation page: %w", err)
	}
	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	return ConversationPage{Items: items, HasMore: hasMore}, nil
}

func (r postgresConversations) Delete(ctx context.Context, userID, id uuid.UUID) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM conversations WHERE user_id = $1 AND id = $2`, userID, id)
	if err != nil {
		return fmt.Errorf("delete conversation: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r postgresConversations) Touch(ctx context.Context, userID, id uuid.UUID) error {
	result, err := r.pool.Exec(ctx, `UPDATE conversations SET updated_at = CURRENT_TIMESTAMP WHERE user_id = $1 AND id = $2`, userID, id)
	if err != nil {
		return fmt.Errorf("touch conversation: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

type postgresMessages struct{ pool *pgxpool.Pool }

func (r postgresMessages) Create(ctx context.Context, message domain.Message) (domain.Message, error) {
	if message.ID == uuid.Nil {
		message.ID = uuid.New()
	}
	err := r.pool.QueryRow(ctx, `INSERT INTO messages (id, conversation_id, role, content) VALUES ($1, $2, $3, $4) RETURNING created_at`, message.ID, message.ConversationID, message.Role, message.Content).Scan(&message.CreatedAt)
	if err != nil {
		return domain.Message{}, fmt.Errorf("create message: %w", mapDatabaseError(err))
	}
	return message, nil
}

func (r postgresMessages) ListByConversation(ctx context.Context, conversationID uuid.UUID) ([]domain.Message, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, conversation_id, role, content, created_at FROM messages WHERE conversation_id = $1 ORDER BY created_at, id`, conversationID)
	if err != nil {
		return nil, fmt.Errorf("list messages: %w", err)
	}
	defer rows.Close()
	messages := make([]domain.Message, 0)
	for rows.Next() {
		var message domain.Message
		if err := rows.Scan(&message.ID, &message.ConversationID, &message.Role, &message.Content, &message.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan message: %w", err)
		}
		messages = append(messages, message)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate messages: %w", err)
	}
	return messages, nil
}

func (r postgresMessages) ListByConversationPage(ctx context.Context, conversationID uuid.UUID, limit, offset int) (MessagePage, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, conversation_id, role, content, created_at FROM messages WHERE conversation_id = $1 ORDER BY created_at, id LIMIT $2 OFFSET $3`, conversationID, limit+1, offset)
	if err != nil {
		return MessagePage{}, fmt.Errorf("list message page: %w", err)
	}
	defer rows.Close()
	items := make([]domain.Message, 0, limit)
	for rows.Next() {
		var message domain.Message
		if err := rows.Scan(&message.ID, &message.ConversationID, &message.Role, &message.Content, &message.CreatedAt); err != nil {
			return MessagePage{}, fmt.Errorf("scan message page: %w", err)
		}
		items = append(items, message)
	}
	if err := rows.Err(); err != nil {
		return MessagePage{}, fmt.Errorf("iterate message page: %w", err)
	}
	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	return MessagePage{Items: items, HasMore: hasMore}, nil
}

func nullableString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
