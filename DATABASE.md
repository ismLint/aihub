# AI Hub Database

## Общие правила

PostgreSQL — источник истины для глобального каталога и пользовательских данных. Все даты — `timestamptz` UTC; PK — UUID; внешние ключи и индексы обязательны. Email хранится в нормализованном виде и уникален. Точные SQL-типы и ограничения будут закреплены миграциями на следующем этапе.

### Глобальные данные платформы

`roles`, `providers`, `models` и административные системные события — общеплатформенные. Роль назначается пользователю через `user_roles`. Каталог содержит только доступные для продукта provider/model descriptors, а не пользовательские секреты.

### Данные пользователя

`users`, `sessions`, `user_roles`, `user_provider_credentials`, `conversations`, `messages`, `user_settings` принадлежат конкретному аккаунту. Все выборки/изменения проверяют owner_id из аутентифицированного principal; переданный клиентом UUID не является доказательством владения.

## Таблицы

| Таблица | Основные поля и назначение |
|---|---|
| users | id, email (unique normalized), password_hash, status (ACTIVE/BLOCKED/PENDING), created_at, updated_at, blocked_at |
| roles | id, code (USER/ADMIN unique), name |
| user_roles | user_id, role_id, granted_by nullable, created_at; unique(user_id, role_id) |
| sessions | id, user_id, refresh_token_hash unique, family_id, expires_at, created_at, last_used_at, revoked_at, replaced_by nullable, device_label nullable |
| providers | id, code unique (openai/gemini/anthropic/deepseek), display_name, adapter_key, enabled, config_json (только несекретные параметры), created_at, updated_at |
| models | id, provider_id, external_model_id, display_name, enabled, capabilities_json, limits_json, sort_order; unique(provider_id, external_model_id) |
| user_provider_credentials | id, user_id, provider_id, ciphertext, nonce, key_version, key_fingerprint nullable, display_name nullable, status, last_validated_at, created_at, updated_at, deleted_at; unique active credential policy per user/provider (если продукт поддерживает только одно подключение) |
| conversations | id, user_id, title, credential_id nullable, provider_id, model_id, created_at, updated_at, archived_at |
| messages | id, conversation_id, sequence_no, role (SYSTEM/USER/ASSISTANT), content_text, status, provider_request_id nullable, finish_reason nullable, usage_json nullable, error_code nullable, created_at; unique(conversation_id, sequence_no) |
| user_settings | user_id PK, settings_json, updated_at |
| audit_logs | id, actor_user_id nullable, action, target_type, target_id nullable, outcome, request_id, metadata_json (allowlisted, no secrets), created_at |

`sessions` вместо отдельной таблицы refresh_tokens связывает refresh-токен с устройством/сессией и позволяет отзывать сессию или семейство токенов. Храним только hash refresh token; исходное значение доступно только клиенту при выдаче.

Credentials используют AES-256-GCM: ciphertext включает зашифрованные байты, nonce хранится отдельно (12 байт), key_version указывает версию внешнего мастер-ключа. GCM tag хранится вместе с ciphertext. AAD включает credential id, user id, provider id и key_version, защищая контекст от перестановки шифротекста. Fingerprint, если нужен для распознавания повторно добавленного ключа, должен быть HMAC с отдельным серверным ключом, а не обычным хешем, и не позволяет восстановить секрет.

### Мультимодальность в будущем

Сейчас `messages.content_text` — только текст. Перед включением мультимодальности следует добавить `message_parts` с порядком и типом (TEXT/IMAGE/FILE), ссылкой на object storage, MIME type, размером и checksum. Бинарные файлы в PostgreSQL не помещать. Вложения должны иметь owner-scoped object key и отдельные правила удаления/retention. До этого API отклоняет вложения.

## Связи и индексы

- users 1:N sessions, credentials, conversations; users M:N roles.
- providers 1:N models и credentials.
- conversations 1:N messages; conversation принадлежит одному user.
- conversations ссылается на provider/model; credential nullable, чтобы сохранить историю после удаления ключа. Удаление credential не должно каскадно удалять переписку.
- Индексы: sessions(user_id, revoked_at, expires_at), credentials(user_id, provider_id), conversations(user_id, updated_at DESC), messages(conversation_id, sequence_no), audit_logs(created_at DESC), audit_logs(actor_user_id, created_at DESC).
- Для удалений определить явную политику: user account удаляется/анонимизируется по процессу retention; provider/model, используемые историей, деактивируются, не физически удаляются.

Аудит хранит минимальные метаданные. Полный текст сообщений и секреты в audit_logs не помещать.
