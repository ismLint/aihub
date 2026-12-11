-- +goose Up

CREATE TABLE users (
    id UUID PRIMARY KEY,
    username TEXT NOT NULL,
    email TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT users_username_not_blank CHECK (length(trim(username)) > 0),
    CONSTRAINT users_email_not_blank CHECK (length(trim(email)) > 0),
    CONSTRAINT users_password_hash_not_blank CHECK (length(trim(password_hash)) > 0)
);

CREATE UNIQUE INDEX users_username_lower_unique ON users (lower(username));
CREATE UNIQUE INDEX users_email_lower_unique ON users (lower(email));

CREATE TABLE provider_connections (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider TEXT NOT NULL,
    name TEXT NOT NULL,
    encrypted_api_key BYTEA,
    api_key_nonce BYTEA,
    key_version TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT provider_connections_provider_not_blank CHECK (length(trim(provider)) > 0),
    CONSTRAINT provider_connections_name_not_blank CHECK (length(trim(name)) > 0),
    CONSTRAINT provider_connections_ciphertext_metadata CHECK (
        (encrypted_api_key IS NULL AND api_key_nonce IS NULL AND key_version IS NULL)
        OR (encrypted_api_key IS NOT NULL AND api_key_nonce IS NOT NULL AND key_version IS NOT NULL)
    ),
    CONSTRAINT provider_connections_nonce_length CHECK (api_key_nonce IS NULL OR octet_length(api_key_nonce) = 12),
    CONSTRAINT provider_connections_user_provider_name_unique UNIQUE (user_id, provider, name),
    CONSTRAINT provider_connections_id_user_unique UNIQUE (id, user_id)
);

CREATE INDEX provider_connections_user_provider_idx
    ON provider_connections (user_id, provider);

CREATE TABLE conversations (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider_connection_id UUID,
    title TEXT NOT NULL DEFAULT 'New conversation',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT conversations_title_not_blank CHECK (length(trim(title)) > 0),
    CONSTRAINT conversations_title_length CHECK (char_length(title) <= 200),
    CONSTRAINT conversations_provider_connection_owner_fk
        FOREIGN KEY (provider_connection_id, user_id)
        REFERENCES provider_connections (id, user_id)
        ON DELETE SET NULL (provider_connection_id)
);

CREATE INDEX conversations_user_updated_idx
    ON conversations (user_id, updated_at DESC);
CREATE INDEX conversations_provider_connection_idx
    ON conversations (provider_connection_id);

CREATE TABLE messages (
    id UUID PRIMARY KEY,
    conversation_id UUID NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    role TEXT NOT NULL,
    content TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT messages_role_valid CHECK (role IN ('system', 'user', 'assistant')),
    CONSTRAINT messages_content_not_blank CHECK (length(content) > 0)
);

CREATE INDEX messages_conversation_created_idx
    ON messages (conversation_id, created_at, id);

-- +goose Down

DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS conversations;
DROP TABLE IF EXISTS provider_connections;
DROP TABLE IF EXISTS users;
