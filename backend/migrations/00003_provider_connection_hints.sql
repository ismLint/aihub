-- +goose Up

ALTER TABLE provider_connections
    ADD COLUMN api_key_hint TEXT NOT NULL DEFAULT '••••';

ALTER TABLE provider_connections
    ADD CONSTRAINT provider_connections_api_key_hint_length CHECK (char_length(api_key_hint) <= 64);

-- +goose Down

ALTER TABLE provider_connections
    DROP CONSTRAINT IF EXISTS provider_connections_api_key_hint_length;
ALTER TABLE provider_connections
    DROP COLUMN IF EXISTS api_key_hint;
