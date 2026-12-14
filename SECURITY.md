# AI Hub Security

## Пароли и аккаунты

- Пароли хешируются Argon2id с уникальной 16-byte криптографической солью: memory `65536 KiB` (64 MiB), `3` iterations, `4` lanes, `32-byte` derived key, version 19. Хэш хранится в явном encoded формате с алгоритмом, параметрами, солью и derived key. Параметры должны быть заново benchmark-ованы перед production.
- Пароли не обрезаются и не логируются; принимается максимум 128 bytes, минимум 12 bytes. В доменной user-модели и API password hash отсутствует; хэш передаётся только между auth service и persistence boundary.
- Проверка Argon2id сравнивает derived keys constant-time. Неверный пароль и неизвестный email дают одну generic credential error в service layer.
- HTTPS обязателен. Ошибка входа не раскрывает, существует ли email.
- Регистрация/вход имеют rate limit по IP и нормализованному аккаунту; progressive delay и временная блокировка после серии неудач. Не блокировать аккаунт навсегда только по внешним попыткам.
- Статус BLOCKED проверяется при входе и на каждом аутентифицированном запросе. Админские блокировки логируются и применяются к активным сессиям путём отзыва.

Phase 3.3 uses HS256 access JWTs with a required environment secret of at least 32 bytes. Issuer and audience are validated, the signing algorithm is allowlisted, and access tokens expire after 15 minutes. The JWT subject is the user UUID and its ID claim is the session UUID.

Refresh tokens contain 256 bits of `crypto/rand` output encoded with URL-safe Base64. PostgreSQL stores only their SHA-256 digest. Refresh sessions expire after 30 days, are bound to a user, and rotate atomically under row locking. Reusing an old token revokes its entire session family. Logout revokes the current session from the authenticated access-token identity.

Phase 3.4 profile and account endpoints derive the user ID exclusively from the validated JWT context. Profile updates allow only username/email, retain the registration validation rules, normalize email consistently, and rely on PostgreSQL unique indexes for final uniqueness enforcement. Password changes verify the existing Argon2id hash, replace it with a new hash, revoke every other refresh session, and preserve only the current session. Account deletion immediately cascades through persistent sessions and user-owned rows; an already-issued access JWT can still pass stateless signature validation until its short expiry.

Phase 3.5 provider API keys are encrypted with AES-256-GCM before persistence. `PROVIDER_ENCRYPTION_KEY` is required at startup as Base64 encoding of exactly 32 bytes and is independent from `JWT_SECRET`; the service never generates or rotates it automatically. Each encryption gets a fresh cryptographically random 12-byte nonce. Tampered ciphertext, invalid nonce, and wrong-key decryption are rejected. Only a non-secret masked hint is returned; plaintext keys, ciphertext, nonces, and encryption keys are never logged or returned.

## JWT и refresh

- Короткий access JWT (например, 10–15 минут), подписанный серверным асимметричным ключом или сильным HMAC secret вне БД. Проверять issuer, audience, exp, iat и алгоритм.
- JWT содержит только subject, session id, issued/expiry и при необходимости версии токенов. Не включать секреты и лишние персональные данные.
- Refresh token — криптографически случайный opaque value с достаточной энтропией. Хранить в sessions только hash (SHA-256 подходит для высокоэнтропийного случайного токена); отправлять по TLS.
- При refresh атомарно проверить активную сессию, отозвать старый токен и выдать новый. Повторное предъявление использованного токена считается reuse: отозвать всю family и потребовать повторный вход. Ротация выполняется одной транзакцией.
- Logout отзывает сессию; смена пароля/блокировка может отозвать все сессии пользователя.

## API-ключи пользователей

- AES-256-GCM с уникальным криптографически случайным 96-бит nonce для каждой операции шифрования одним ключом. Не переиспользовать nonce с тем же ключом.
- Envelope encryption: data encryption key (DEK) шифрует секреты, внешний KMS/secret manager хранит/оборачивает DEK (KEK). Мастер-ключ не находится в PostgreSQL, Android-клиенте, репозитории или логах. Версионировать ключи и описать план ротации.
- В БД хранить ciphertext, nonce, key_version; tag входит в ciphertext. Использовать AAD с владельцем, provider и credential id.
- Расшифровывать только на время upstream-вызова; минимизировать lifetime и копии секрета. Проверка ключа выполняется сервером без возврата upstream response body.
- API никогда не возвращает исходный ключ. При ошибке не возвращать чувствительные заголовки/body провайдера. При замене — сначала проверить новый ключ, затем атомарно заменить сохранённое значение. Удаление уничтожает ciphertext и очищает временные данные.
- Не логировать Authorization, request/response bodies чата по умолчанию, API ключи, пароли, refresh/access токены, ciphertext или заголовки поставщика.

## AI Gateway

The gateway performs an owner-scoped lookup using the authenticated user ID, decrypts the provider credential only in memory immediately before the outbound request, and never persists or logs it. Gemini credentials are sent through the `x-goog-api-key` header and never through a URL query parameter. Provider URLs are fixed server configuration, not client input; adapter base URL overrides exist only for tests. Calls use request context cancellation, bounded HTTP timeouts and bounded response reads; cancellation, deadlines and provider unavailability are classified separately. Streaming forwards only typed normalized events, never provider SSE payloads. Automatic retries are not implemented. Only a validated, bounded upstream `Retry-After` delay is forwarded to clients.

## Авторизация и изоляция данных

- Backend получает user id и роли из проверенного access token/session, а не из тела запроса.
- USER-запросы к conversation/credential проверяют owner_id на каждом чтении и изменении. Не допускать IDOR. Для bulk операций проверять все строки.
- Admin middleware проверяет активную сессию, статус аккаунта, роль ADMIN и разрешение на действие при каждом запросе. Скрытие вкладки в Android не является контролем доступа.
- Административные действия (block/unblock, каталог) требуют audit log с actor, target, request ID, outcome и reason, но без секретного содержимого. Не позволять отключить/понизить последнего администратора без отдельного bootstrap процесса.

## Rate limiting и внешние вызовы

Rate limit применяется по IP для анонимных маршрутов и по user/session для авторизованных; отдельно ограничить регистрацию, login, refresh, validate credential и chat. Ограничения на размер JSON, длину текста/контекста, число сообщений и timeout внешнего вызова. В production планируется квота пользователя и защита от неожиданного потребления средств. Ошибки 429 содержат безопасный Retry-After.

## Логи и ответы ошибок

Структурированные логи включают timestamp, severity, request_id, route template, actor id (внутренний UUID), latency и категорию ошибки. Секреты удаляются до логирования; allowlist полей лучше blocklist. Не писать промпт и ответ в логи по умолчанию. События аудита ограничить доступом ADMIN. Ошибка клиенту содержит стабильный code и requestId, а stack trace/upstream payload остаются серверными и очищенными.

Android: токены держать в хранилище, защищённом Android Keystore; отключить лишний body logging в release, исключить секретные экраны из backup по решению продукта, не сохранять введённый API key после отправки. Не полагаться на certificate pinning как единственную защиту: ротация сертификатов должна быть безопасной.

## Операционная защита

Секреты окружения управляются secret manager, минимальные DB права у приложения, TLS до PostgreSQL при удалённом соединении, шифрованные резервные копии, проверяемое восстановление и аудит доступа. Ключ шифрования и бэкапы контролируются раздельно.
## Phase 3.8 conversation history

Conversation and message queries are scoped by the authenticated user. A foreign or missing conversation is reported as `404`, avoiding an ownership oracle. The client cannot supply `user_id` as an authorization source. Completion history writes use the same owner check; user content is saved before provider execution, while assistant content is saved only after a successful complete response or completed stream. Provider failures and request cancellation never mark a partial assistant response as complete.
