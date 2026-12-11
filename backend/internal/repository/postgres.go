package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/ismlint/aihub/backend/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepositories struct {
	Users         UserRepository
	Connections   ProviderConnectionRepository
	Conversations ConversationRepository
	Messages      MessageRepository
}

func NewPostgresRepositories(pool *pgxpool.Pool) PostgresRepositories {
	return PostgresRepositories{
		Users:         postgresUsers{pool: pool},
		Connections:   postgresConnections{pool: pool},
		Conversations: postgresConversations{pool: pool},
		Messages:      postgresMessages{pool: pool},
	}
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

func (r postgresUsers) Create(ctx context.Context, user domain.User) (domain.User, error) {
	if user.ID == uuid.Nil {
		user.ID = uuid.New()
	}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO users (id, username, email, password_hash)
		VALUES ($1, $2, $3, $4)
		RETURNING created_at, updated_at`, user.ID, user.Username, user.Email, user.PasswordHash).
		Scan(&user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return domain.User{}, fmt.Errorf("create user: %w", mapDatabaseError(err))
	}
	return user, nil
}

func (r postgresUsers) GetByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	var user domain.User
	err := r.pool.QueryRow(ctx, `SELECT id, username, email, password_hash, created_at, updated_at FROM users WHERE id = $1`, id).
		Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return domain.User{}, fmt.Errorf("get user: %w", mapDatabaseError(err))
	}
	return user, nil
}

type postgresConnections struct{ pool *pgxpool.Pool }

func (r postgresConnections) Create(ctx context.Context, connection domain.ProviderConnection) (domain.ProviderConnection, error) {
	if connection.ID == uuid.Nil {
		connection.ID = uuid.New()
	}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO provider_connections
		(id, user_id, provider, name, encrypted_api_key, api_key_nonce, key_version)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING created_at, updated_at`, connection.ID, connection.UserID, connection.Provider,
		connection.Name, connection.EncryptedAPIKey, connection.APIKeyNonce, nullableString(connection.KeyVersion)).
		Scan(&connection.CreatedAt, &connection.UpdatedAt)
	if err != nil {
		return domain.ProviderConnection{}, fmt.Errorf("create provider connection: %w", mapDatabaseError(err))
	}
	return connection, nil
}

func (r postgresConnections) GetByID(ctx context.Context, userID, id uuid.UUID) (domain.ProviderConnection, error) {
	var connection domain.ProviderConnection
	var keyVersion pgtype.Text
	err := r.pool.QueryRow(ctx, `SELECT id, user_id, provider, name, encrypted_api_key, api_key_nonce, key_version, created_at, updated_at FROM provider_connections WHERE user_id = $1 AND id = $2`, userID, id).
		Scan(&connection.ID, &connection.UserID, &connection.Provider, &connection.Name, &connection.EncryptedAPIKey, &connection.APIKeyNonce, &keyVersion, &connection.CreatedAt, &connection.UpdatedAt)
	if err != nil {
		return domain.ProviderConnection{}, fmt.Errorf("get provider connection: %w", mapDatabaseError(err))
	}
	if keyVersion.Valid {
		connection.KeyVersion = keyVersion.String
	}
	return connection, nil
}

func (r postgresConnections) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.ProviderConnection, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, user_id, provider, name, encrypted_api_key, api_key_nonce, key_version, created_at, updated_at FROM provider_connections WHERE user_id = $1 ORDER BY created_at, id`, userID)
	if err != nil {
		return nil, fmt.Errorf("list provider connections: %w", err)
	}
	defer rows.Close()
	connections := make([]domain.ProviderConnection, 0)
	for rows.Next() {
		var connection domain.ProviderConnection
		var keyVersion pgtype.Text
		if err := rows.Scan(&connection.ID, &connection.UserID, &connection.Provider, &connection.Name, &connection.EncryptedAPIKey, &connection.APIKeyNonce, &keyVersion, &connection.CreatedAt, &connection.UpdatedAt); err != nil {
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

func nullableString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
