# AI Hub Database

## Общие правила

PostgreSQL — источник истины для глобального каталога и пользовательских данных. Все даты — `timestamptz` UTC; PK — UUID; внешние ключи и индексы обязательны. Email хранится в нормализованном виде и уникален. Точные SQL-типы и ограничения будут закреплены миграциями на следующем этапе.

### Глобальные данные платформы

`roles`, `providers`, `models` и административные системные события — общеплатформенные. Роль назначается пользователю через `user_roles`. Каталог содержит только доступные для продукта provider/model descriptors, а не пользовательские секреты.

### Данные пользователя

`users`, `sessions`, `auth_tokens`, `user_roles`, `user_provider_credentials`, `conversations`, `messages`, `idempotency_records`, `user_settings` принадлежат конкретному аккаунту. Все выборки/изменения проверяют owner_id из аутентифицированного principal; переданный клиентом UUID не является доказательством владения.

## Таблицы

| Таблица | Основные поля и назначение |
|---|---|
| users | id, email (unique normalized), password_hash, status (ACTIVE/BLOCKED/PENDING), email_verified_at nullable, created_at, updated_at, blocked_at |
| roles | id, code (USER/ADMIN unique), name |
| auth_tokens | id, user_id, purpose (EMAIL_VERIFY/PASSWORD_RESET), token_hash unique, expires_at, consumed_at nullable, created_at; одноразовые токены подтверждения email и сброса пароля |
| user_roles | user_id, role_id, granted_by nullable, created_at; unique(user_id, role_id) |
| sessions | id, user_id, refresh_token_hash, family_id, expires_at, created_at, last_used_at, revoked_at, replaced_by nullable, device_label nullable; unique(refresh_token_hash), unique(id,user_id,family_id), self-FK (replaced_by,user_id,family_id) → sessions(id,user_id,family_id) |
| providers | id, code unique (openai/gemini/anthropic/deepseek), display_name, adapter_key, enabled, config_json (только несекретные параметры), created_at, updated_at |
| models | id, provider_id, external_model_id, display_name, enabled, capabilities_json, limits_json, sort_order; unique(provider_id, external_model_id) |
| user_provider_credentials | id, user_id, provider_id, ciphertext nullable, nonce nullable, key_version nullable, key_fingerprint nullable, display_name nullable, status, last_validated_at, created_at, updated_at, deleted_at; unique(id,user_id,provider_id); unique active credential policy per user/provider (см. ADR-017) |
| conversations | id, user_id, title, credential_id, provider_id, model_id, created_at, updated_at, archived_at; unique(id,user_id) |
| messages | id, conversation_id, sequence_no, role (SYSTEM/USER/ASSISTANT), content_text, status (PENDING/COMPLETED/FAILED), provider_request_id nullable, finish_reason nullable, usage_json nullable, error_code nullable, created_at; unique(conversation_id, sequence_no), unique(id,conversation_id) |
| idempotency_records | id, user_id, idempotency_key, request_hash, state (IN_PROGRESS/COMPLETED), operation_type, result_conversation_id nullable, result_message_id nullable, response_status nullable, response_json nullable (секреты исключены), created_at, updated_at, expires_at; unique(user_id,idempotency_key); composite FKs (result_message_id,result_conversation_id) → messages(id,conversation_id), (result_conversation_id,user_id) → conversations(id,user_id) |
| user_settings | user_id PK, settings_json, updated_at |
| audit_logs | id, actor_user_id nullable, action, target_type, target_id nullable, outcome, request_id, metadata_json (allowlisted, no secrets), created_at |

`sessions` вместо отдельной таблицы refresh_tokens связывает refresh-токен с устройством/сессией и позволяет отзывать сессию или семейство токенов. Храним только hash refresh token; исходное значение доступно только клиенту при выдаче. `replaced_by` связывает предыдущую сессию/токен с непосредственной заменой в той же `family_id` и у того же `user_id`. При обнаружении уже использованного/revoked токена атомарно отзывается вся семья (все sessions с теми же user_id и family_id); выдача новой пары токенов блокируется. Ограничения: unique hash; unique(id,user_id,family_id) для составной self-FK; индексы `(user_id, family_id)`, `(family_id, revoked_at)`, `(user_id, expires_at)` и partial index активных сессий по user_id.`

Credentials используют AES-256-GCM: ciphertext включает зашифрованные байты, nonce хранится отдельно (12 байт), key_version указывает версию внешнего мастер-ключа. GCM tag хранится вместе с ciphertext. AAD включает credential id, user id, provider id и key_version, защищая контекст от перестановки шифротекста. Fingerprint, если нужен для распознавания повторно добавленного ключа, должен быть HMAC с отдельным серверным ключом, а не обычным хешем, и не позволяет восстановить секрет.

## Idempotency records

Запись создаётся для POST chat с ключом, scope которого — аутентифицированный user. `request_hash` — криптографический хеш канонизированного семантического тела запроса (без заголовков и меняющихся полей); ключ уникален на пользователя. `IN_PROGRESS` возвращает 202 и retry hint при совпадающем hash; другой hash с тем же ключом получает 409. После завершения хранится ссылка на assistant message и достаточно данных/status для воспроизведения исходного успешного или финального ошибочного ответа до `expires_at`. Срок хранения ограничен (например, 24 часа, окончательное значение задаётся конфигурацией). После истечения запись очищается, повтор может создать новую операцию. Индексы: unique(user_id,idempotency_key), index(expires_at) для cleanup. Для `auth_tokens` нужны unique(token_hash) и индекс (user_id,purpose,expires_at); токены не хранятся в открытом виде. При удалении пользователя idempotency records удаляются/анонимизируются вместе с ним.

При reset/change пароля все активные sessions пользователя отзываются. Одноразовые auth_tokens после успешного применения получают consumed_at; просроченные/погашенные токены очищаются по retention. Для users.status: PENDING означает email_verified_at IS NULL, ACTIVE означает подтверждённый и незаблокированный аккаунт; блокировка устанавливает BLOCKED независимо от email_verified_at, а разблокировка возвращает PENDING или ACTIVE в соответствии с email_verified_at.

## Удаление API-ключа и криптографических данных

Удаление credential в транзакции делает credential недоступным для использования, удаляет `ciphertext`, `nonce`, `key_fingerprint`, `key_version` и все связанные с ним вспомогательные криптографические данные; строку можно оставить как tombstone без секретных полей для целостности ссылок в диалогах. Никакой plaintext/DEK не хранится в БД. Буферы расшифрованного секрета очищаются best effort после вызова. Старые резервные копии ciphertext остаются криптографически защищёнными внешним ключом и должны подпадать под политику backup/retention; если требуется немедленное уничтожение из backup, использовать отдельные DEK на credential и уничтожать их в KMS.

## Ограничения целостности

- `models` имеет unique(id, provider_id), а `user_provider_credentials` — unique(id, user_id, provider_id).
- `conversations.model_id, provider_id` составным FK ссылается на `models(id, provider_id)`, поэтому модель принадлежит указанному provider.
- `conversations.credential_id, user_id, provider_id` составным FK ссылается на `user_provider_credentials(id, user_id, provider_id)`, поэтому credential принадлежит владельцу диалога и тому же provider.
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
- Для удалений определить явную политику: user account удаляется/анонимизируется по процессу retention; provider/model, используемые историей, деактивируются, не физически удаляются.

Аудит хранит минимальные метаданные. Полный текст сообщений и секреты в audit_logs не помещать.
