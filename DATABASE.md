# AI Hub Database

## Phase 3.1–3.5 schema

Migration `backend/migrations/00001_initial_schema.sql` is the first implemented database boundary. It creates only the four foundation tables needed by the current backend:

```text
users 1 ──── N provider_connections
users 1 ──── N conversations 1 ──── N messages
provider_connections 1 ──── N conversations (nullable during foundation phase)
```

### Implemented tables

| Table | Columns and rules |
|---|---|
| `users` | `id UUID PK`, `username TEXT NOT NULL`, `email TEXT NOT NULL`, `password_hash TEXT NOT NULL`, `created_at/updated_at TIMESTAMPTZ NOT NULL`; case-insensitive unique indexes on username and email |
| `provider_connections` | `id UUID PK`, `user_id UUID NOT NULL FK users`, `provider TEXT NOT NULL`, `name TEXT NOT NULL`, `encrypted_api_key BYTEA`, `api_key_nonce BYTEA`, `key_version TEXT`, `api_key_hint TEXT`, timestamps; unique `(user_id, provider, name)` allows multiple named connections for one provider |
| `conversations` | `id UUID PK`, `user_id UUID NOT NULL FK users`, nullable `provider_connection_id UUID` with composite owner FK `(provider_connection_id,user_id)`, `title TEXT NOT NULL`, timestamps; title length <= 200; index `(user_id, updated_at DESC)` |
| `messages` | `id UUID PK`, `conversation_id UUID NOT NULL FK conversations`, `role TEXT` restricted to `system/user/assistant`, non-empty `content TEXT`, `created_at TIMESTAMPTZ`; index `(conversation_id, created_at, id)` |

All foreign keys use `ON DELETE CASCADE` for user-owned children and conversation messages. The composite owner FK prevents attaching another user's connection to a conversation; deleting a connection uses `ON DELETE SET NULL (provider_connection_id)` so chat history remains readable. Provider ciphertext metadata is either all absent or all present; a nonce, when present, must be 12 bytes. This migration does not encrypt anything and accepts no plaintext API key column.

The provider connection link is nullable only because authentication, catalog and credential lifecycle are not implemented in Phase 3.1. Later conversation creation must require a valid owner-scoped connection, as specified by `ARCHITECTURE.md` and `SECURITY.md`.

### Migration order

Apply migrations in filename order with `go run ./cmd/migrate -direction up`. Roll back the latest migration with `go run ./cmd/migrate -direction down`. The initial migration creates users first and drops messages, conversations, provider connections, then users on rollback. No previously applied migration was changed.

The remaining tables described below (roles, catalog, credential lifecycle fields, idempotency, settings and audit/outbox tables) are target architecture and are intentionally deferred to later phases; they are not silently created by these migrations.

Migration `backend/migrations/00002_sessions.sql` now creates the Phase 3.3 `sessions` table. Each login creates a user-bound session containing only a SHA-256 hash of a 256-bit refresh token. `family_id` links rotated tokens so replay of a revoked token revokes the remaining active family. Refresh rotation locks the old row with `SELECT ... FOR UPDATE`, marks it revoked, and inserts the replacement in one transaction. User deletion cascades to sessions.

Phase 3.4 requires no schema migration. Existing `users.updated_at` is updated by profile and password changes; existing foreign keys already cascade account deletion to sessions, provider connections, conversations, and messages. Password changes revoke all sessions except the authenticated current session through a repository update scoped by `user_id`.

Migration `backend/migrations/00003_provider_connection_hints.sql` adds `api_key_hint`, a non-secret display hint stored alongside encrypted credentials. It avoids decrypting API keys during list/detail operations. No default-connection column is introduced; default selection remains deferred.

Phase 3.8 не требует новой миграции: существующие `conversations` и `messages` уже содержат owner FK, каскадное удаление и индексы для пагинации. Репозиторий использует owner-scoped запросы, сортировку `(updated_at, id)` для диалогов и `(created_at, id)` для сообщений, а `ON DELETE CASCADE` удаляет сообщения вместе с диалогом.

`sessions` columns are `id`, `user_id`, `family_id`, `refresh_token_hash` (unique 32-byte digest), `expires_at`, `created_at`, nullable `last_used_at`, and nullable `revoked_at`. Indexes cover user lookup, family replay revocation, and active expiry cleanup.

## Общие правила

PostgreSQL — источник истины для глобального каталога и пользовательских данных. Все даты — `timestamptz` UTC; PK — UUID; внешние ключи и индексы обязательны. Email хранится в нормализованном виде и уникален. Точные SQL-типы и ограничения будут закреплены миграциями на следующем этапе.

### Глобальные данные платформы

`roles`, `providers`, `models` и административные системные события — общеплатформенные. Роль назначается пользователю через `user_roles`. Каталог содержит только доступные для продукта provider/model descriptors, а не пользовательские секреты.

### Данные пользователя

`users`, `sessions`, `auth_tokens`, `user_roles`, `user_provider_credentials`, `conversations`, `messages`, `idempotency_records`, `user_settings` принадлежат конкретному аккаунту. `email_outbox` — внутренняя очередь доставки auth-писем с user scope. Все выборки/изменения проверяют owner_id из аутентифицированного principal; переданный клиентом UUID не является доказательством владения.

## Таблицы

| Таблица | Основные поля и назначение |
|---|---|
| users | id, email (unique normalized), password_hash, status (ACTIVE/BLOCKED/PENDING), email_verified_at nullable, created_at, updated_at, blocked_at |
| roles | id, code (USER/ADMIN unique), name |
| auth_tokens | id, user_id, purpose (EMAIL_VERIFY/PASSWORD_RESET), token_hash unique, expires_at, consumed_at nullable, created_at; одноразовые токены подтверждения email и сброса пароля |
| email_outbox | id, user_id, auth_token_id, event_type, encrypted_delivery_payload, status (PENDING/PROCESSING/SENT/DEAD), attempts, available_at, lease_until nullable, last_error_code nullable, created_at, sent_at nullable; durable transactional outbox для verification/reset писем |
| user_roles | user_id, role_id, granted_by nullable, created_at; unique(user_id, role_id) |
| sessions | Implemented Phase 3.3 fields: id, user_id, family_id, refresh_token_hash, expires_at, created_at, last_used_at, revoked_at; unique(refresh_token_hash). `replaced_by` and `device_label` remain future extensions. |
| providers | id, code unique (openai/gemini/anthropic/deepseek), display_name, adapter_key, enabled, config_json (только несекретные параметры), created_at, updated_at |
| models | id, provider_id, external_model_id, display_name, enabled, capabilities_json, limits_json, sort_order; unique(provider_id, external_model_id) |
| user_provider_credentials | id, user_id, provider_id, ciphertext nullable, nonce nullable, key_version nullable, key_fingerprint nullable, display_name nullable, status, last_validated_at, created_at, updated_at, deleted_at; unique(id,user_id,provider_id); несколько именованных подключений на provider разрешены для одного пользователя (ADR-017), уникальности per provider нет |
| conversations | id, user_id, title, credential_id, provider_id, model_id, created_at, updated_at, archived_at; unique(id,user_id) |
| messages | id, conversation_id, sequence_no, role (SYSTEM/USER/ASSISTANT), content_text, status (PENDING/COMPLETED/FAILED), provider_request_id nullable, finish_reason nullable, usage_json nullable, error_code nullable, created_at; unique(conversation_id, sequence_no), unique(id,conversation_id) |
| idempotency_records | id, user_id, idempotency_key, request_hash, state (IN_PROGRESS/COMPLETED), operation_type, result_conversation_id nullable, result_message_id nullable, response_status nullable, response_json nullable (секреты исключены), lease_until nullable, created_at, updated_at, expires_at; unique(user_id,idempotency_key); composite FKs (result_message_id,result_conversation_id) → messages(id,conversation_id), (result_conversation_id,user_id) → conversations(id,user_id) |
| user_settings | user_id PK, settings_json, updated_at |
| audit_logs | id, actor_user_id nullable, action, target_type, target_id nullable, outcome, request_id, metadata_json (allowlisted, no secrets), created_at |

`sessions` вместо отдельной таблицы refresh_tokens связывает refresh-токен с сессией и позволяет отзывать сессию или семейство токенов. Храним только hash refresh token; исходное значение доступно только клиенту при выдаче. При обнаружении уже использованного/revoked токена атомарно отзывается вся семья (все sessions с тем же `family_id`); выдача новой пары токенов блокируется. Индексы и partial expiry index описаны выше.

Provider connections use AES-256-GCM: ciphertext includes the authentication tag, nonce is stored separately (12 bytes), `key_version` identifies the encryption format, and `api_key_hint` contains only a safe last-four display hint or generic mask. The encryption key is not stored in PostgreSQL.

Phase 3.6 introduces no database migration. The gateway reuses these existing owner-scoped provider connection rows and decrypts credentials only for the outbound request; no provider request/response data or plaintext key is persisted.

## Надёжная доставка auth-писем

Регистрация/resend verification и password reset атомарно записывают auth token и `email_outbox` event в одной PostgreSQL транзакции. Outbox хранит защищённый delivery payload (включая исходный одноразовый token, поскольку из hash ссылку восстановить нельзя); payload шифруется отдельным ключом доставки вне БД и удаляется после доставки/истечения. Worker захватывает события с lease, отправляет через email transport, повторяет временные сбои с backoff, а после ограниченного числа попыток помечает DEAD и поднимает операционный сигнал. Доставка at-least-once; event ID позволяет подавлять дубли, а endpoint атомарно допускает только первое применение token. В логах нет адреса/ссылки/token сверх необходимых allowlisted метаданных. Отдельная таблица нужна: без неё нельзя атомарно зафиксировать состояние приложения и намерение отправить письмо.

## Idempotency records

Запись создаётся для POST chat с ключом, scope которого — аутентифицированный user. `request_hash` — криптографический хеш канонизированного семантического тела запроса (conversationId и message); ключ уникален на пользователя. `IN_PROGRESS` возвращает 202 и retry hint при совпадающем hash; другой hash с тем же ключом получает 409. Успех, финальная ошибка провайдера и отмена переводят запись в `COMPLETED`, храня ссылку на assistant message и исходный envelope/status. Для всех таких исходов user message становится `COMPLETED`; assistant становится `COMPLETED` при успехе и `FAILED` при ошибке/отмене. Начальная транзакция фиксирует оба сообщения как `PENDING` и idempotency record как `IN_PROGRESS` до сетевого вызова. Если процесс завис/упал, lease позволяет reconciliation worker пометить user `COMPLETED`, assistant `FAILED` с `operation_timeout`, а idempotency record — `COMPLETED` с воспроизводимым ошибочным ответом; provider автоматически повторно не вызывается. При client cancellation результат, если уже получен, сохраняется как success; иначе фиксируется как failed через bounded background context. Переходы согласованно фиксируются одной короткой транзакцией. Срок хранения ограничен (планово 24 часа, задаётся конфигурацией); после истечения повтор может создать новую операцию. Индексы: unique(user_id,idempotency_key), index(expires_at) для cleanup. Для `auth_tokens` нужны unique(token_hash) и индекс (user_id,purpose,expires_at); токены не хранятся в открытом виде. При удалении пользователя idempotency records удаляются/анонимизируются вместе с ним.

При reset/change пароля все активные sessions пользователя отзываются. Одноразовые auth_tokens после успешного применения получают consumed_at; просроченные/погашенные токены очищаются по retention. Для users.status: PENDING означает email_verified_at IS NULL, ACTIVE означает подтверждённый и незаблокированный аккаунт; блокировка устанавливает BLOCKED независимо от email_verified_at, а разблокировка возвращает PENDING или ACTIVE в соответствии с email_verified_at.

## Удаление API-ключа и криптографических данных

Удаление credential в транзакции делает credential недоступным для использования и очищает `ciphertext`, `nonce`, `key_fingerprint`, `key_version`; строка остаётся tombstone для ссылочной целостности диалогов. Буферы расшифрованного секрета очищаются best effort после вызова. При общем внешнем мастер-ключе старые backup могут сохранять ciphertext, который остаётся расшифровываемым при наличии этого ключа: политика не обещает гарантированное уничтожение ciphertext или секрета из backup. Для такого обещания нужна отдельная DEK на credential и подтверждённое уничтожение DEK в KMS, чего MVP не предусматривает.

## Ограничения целостности

- `models` имеет unique(id, provider_id), а `user_provider_credentials` — unique(id, user_id, provider_id).
- `conversations.model_id, provider_id` составным FK ссылается на `models(id, provider_id)`, поэтому модель принадлежит указанному provider.
- `conversations.credential_id, user_id, provider_id` составным FK ссылается на `user_provider_credentials(id, user_id, provider_id)`, поэтому credential принадлежит владельцу диалога и тому же provider.
- `conversations` также имеет составной FK `(model_id,provider_id)`; `credential_id` не nullable для создаваемого диалога. Для сохранения истории credential hard delete запрещён, а удаление ключа — soft delete/tombstone.
- `conversations.id,user_id` unique; `messages` имеет unique(id,conversation_id). `idempotency_records` хранит `result_message_id` и `result_conversation_id` с составными FK к messages и conversations, чтобы закрепить результат за тем же user-owned conversation. При резервировании обе ссылки NULL; после создания placeholder они заполняются в той же короткой транзакции. CHECK требует, чтобы оба поля были одновременно NULL или одновременно заданы.
- Составные FK дополняют, но не заменяют авторизацию owner на каждом API-запросе.

### Мультимодальность в будущем

Сейчас `messages.content_text` — только текст. Перед включением мультимодальности следует добавить `message_parts` с порядком и типом (TEXT/IMAGE/FILE), ссылкой на object storage, MIME type, размером и checksum. Бинарные файлы в PostgreSQL не помещать. Вложения должны иметь owner-scoped object key и отдельные правила удаления/retention. До этого API отклоняет вложения.

## Связи и индексы

- users 1:N sessions, credentials, conversations; users M:N roles.
- providers 1:N models и credentials.
- conversations 1:N messages; conversation принадлежит одному user.
- conversations ссылается на provider/model и credential с составными FK. При удалении ключа секретные поля зануляются, а tombstone сохраняет credential id/provider/user для ссылочной целостности и истории; credential нельзя использовать для новых запросов.
- Индексы: sessions(user_id, revoked_at, expires_at), credentials(user_id, provider_id), conversations(user_id, updated_at DESC), messages(conversation_id, sequence_no), audit_logs(created_at DESC), audit_logs(actor_user_id, created_at DESC).
- `email_outbox`: индексы `(status,available_at)` для worker и `(user_id,created_at)`; FK user_id → users, auth_token_id → auth_tokens с удалением/очисткой в согласованной retention транзакции. `idempotency_records.lease_until` индексируется для поиска зависших IN_PROGRESS.
- Для удалений определить явную политику: user account удаляется/анонимизируется по процессу retention; provider/model, используемые историей, деактивируются, не физически удаляются.

Аудит хранит минимальные метаданные. Полный текст сообщений и секреты в audit_logs не помещать.
