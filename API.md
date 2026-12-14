# AI Hub REST API (предварительная спецификация)

Base URL: `/api/v1`. JSON UTF-8. Защищённые запросы передают `Authorization: Bearer <access_token>`. Все admin routes требуют активный аккаунт и роль ADMIN, проверяемую backend при каждом запросе. UUID в примерах условные.

Все успешные ответы используют единый envelope `{"data": <payload>, "meta": <optional>}`; для списков payload имеет вид `{"items":[...],"nextCursor":...}`. Во всех примерах успешных ответов показан полный envelope: `{"data": <payload>, "meta": {}}`; `meta` может быть пустым объектом, а пагинация и retry hints передаются в нём. Ошибки едины: `{"error":{"code":"...","message":"...","requestId":"..."}}`; validation details могут содержать безопасные имена полей. Общие ошибки: 400 invalid_request, 401 unauthenticated/token_expired, 403 forbidden/account_blocked, 404 not_found, 409 conflict, 429 rate_limited, 500 internal_error, 502 provider_error, 503 provider_unavailable, 504 provider_timeout. Endpoint-specific отличия перечислены ниже. Секреты никогда не возвращаются.

## Authentication

### Phase 3.2 registration

`POST /auth/register` is public and creates a user with no authenticated session. Registration itself does not issue tokens; login/session issuance is described in Phase 3.3 below.

Request:

```json
{"username":"testuser","email":"test@example.com","password":"SecurePassword123!"}
```

Successful response (`201 Created`):

```json
{"data":{"user":{"id":"uuid","username":"testuser","email":"test@example.com","createdAt":"2026-12-14T12:00:00Z"}},"meta":{}}
```

Errors: `400 invalid_request` for malformed JSON or invalid fields, `409 conflict` for a duplicate username/email, and `500 internal_error` for persistence failures. The response never contains the password or `password_hash`.

### Phase 3.3 authentication

`POST /auth/login` accepts `{"email":"test@example.com","password":"SecurePassword123!"}` and returns `200` with `accessToken`, `refreshToken`, `expiresIn` (seconds), and the public user. Invalid credentials return `401 invalid_credentials` without revealing whether the email exists.

`POST /auth/refresh` accepts `{"refresh_token":"..."}` and returns a new access/refresh token pair. Every successful refresh revokes the presented refresh token and creates a replacement session. Reused, revoked, expired, malformed, or unknown refresh tokens return `401 invalid_refresh_token`.

`POST /auth/logout` requires `Authorization: Bearer <accessToken>` and returns `{"data":{"ok":true},"meta":{}}`. It revokes the session identified by the access JWT. Logout intentionally does not accept a refresh token; if the access token has expired, the client must refresh first or wait for the session expiration policy.

`GET /auth/me` requires a valid Bearer access token and returns the authenticated public user. Access JWTs last 15 minutes; refresh sessions last 30 days. JWTs contain user subject, session ID, issuer, audience, issued-at, and expiration claims.

### Phase 3.4 user profile

`GET /users/me` requires a Bearer access JWT and returns `{"data":{"id":"uuid","username":"ismlint","email":"user@example.com","createdAt":"timestamp"},"meta":{}}`. The user ID comes only from the authenticated request context.

`PATCH /users/me` accepts a partial body containing only `username` and/or `email`, for example `{"email":"NEW@EXAMPLE.COM"}`. Username rules remain 3–32 ASCII letters/numbers/underscore; email is normalized to lowercase and validated. Empty updates or unknown fields return `400 invalid_request`; duplicate username/email returns `409 conflict`.

`PATCH /users/me/password` accepts `{"current_password":"OldPassword123!","new_password":"NewSecurePassword456!"}`. The existing Argon2id policy applies. A wrong current password returns generic `401 invalid_credentials`; invalid new input returns `400 invalid_request`. On success, all other refresh sessions are revoked while the current session remains active.

`DELETE /users/me` requires a Bearer access JWT and returns `{"data":{"ok":true},"meta":{}}`. No user ID is accepted. PostgreSQL cascades deletion to sessions and user-owned records. Persistent sessions are immediately removed; an already-issued access JWT remains cryptographically valid only until its normal 15-minute expiry.

| Method / URL | Назначение, авторизация | Пример запроса → ответа | Возможные ошибки |
|---|---|---|---|
| POST /auth/register | Создать пользователя; публичный, без рабочей сессии | `{"username":"testuser","email":"a@b.test","password":"..."}` → публичный user envelope из Phase 3.2 выше | 400 invalid_request, 409 conflict, 500 internal_error |
| POST /auth/login | Вход; публичный; создаёт persistent session и пару токенов | `{"email":"a@b.test","password":"..."}` → `{"data":{"user":{"id":"uuid","email":"a@b.test"},"accessToken":"…","expiresIn":900,"refreshToken":"…"},"meta":{}}` | 400, 401 invalid_credentials, 500 internal_error |
| POST /auth/refresh | Ротация refresh token; публичный, требует refresh token в body | `{"refresh_token":"…"}` → `{"data":{"accessToken":"…","expiresIn":900,"refreshToken":"new…"},"meta":{}}` | 400, 401 invalid_refresh_token, 500 internal_error |
| POST /auth/logout | Отозвать текущую сессию; требует Bearer access JWT | — → `{"data":{"ok":true},"meta":{}}` | 401 unauthenticated, 500 internal_error |
| GET /auth/me | Получить текущего пользователя; требует Bearer access JWT | — → публичный user envelope | 401 unauthenticated, 500 internal_error |
| POST /auth/password/forgot | Запросить письмо для восстановления; публичный, одинаковый ответ для известного/неизвестного email | `{"email":"a@b.test"}` → `{"data":{"accepted":true},"meta":{}}` | 400, 429 |
| POST /auth/password/reset | Сменить пароль по одноразовому reset token из письма; публичный | `{"token":"…","newPassword":"…"}` → `{"data":{"ok":true},"meta":{}}` | 400, 401 invalid_or_expired_token, 429 |
| POST /auth/password/change | Сменить пароль текущего пользователя; USER/ADMIN, требует текущий пароль | `{"currentPassword":"…","newPassword":"…"}` → `{"data":{"ok":true},"meta":{}}` | 400, 401, 403, 429 |
| POST /auth/email/verify | Подтвердить email по одноразовому коду/токену; публичный | `{"token":"…"}` → `{"data":{"status":"ACTIVE"},"meta":{}}` | 400, 401 invalid_or_expired_token, 409 already_verified, 429 |
| POST /auth/email/resend | Повторно запросить письмо; публичный и не раскрывающий существование email | `{"email":"a@b.test"}` → `{"data":{"accepted":true},"meta":{}}` | 400, 429 |

## Users

| Method / URL | Назначение, авторизация | Пример запроса → ответа | Возможные ошибки |
|---|---|---|---|
| GET /users/me | Публичный профиль текущего user; требует Bearer JWT | — → `{"data":{"id":"uuid","username":"testuser","email":"a@b.test","createdAt":"…"},"meta":{}}` | 401, 404, 500 |
| PATCH /users/me | Частично изменить username/email; требует Bearer JWT | `{"email":"new@example.com"}` → обновлённый public user | 400, 401, 409 conflict, 500 |
| PATCH /users/me/password | Сменить пароль; требует Bearer JWT | `{"current_password":"…","new_password":"…"}` → `{"data":{"ok":true},"meta":{}}` | 400, 401 invalid_credentials, 500 |
| DELETE /users/me | Немедленно удалить текущий аккаунт; требует Bearer JWT | — → `{"data":{"ok":true},"meta":{}}` | 401, 500 |

## Profile

| Method / URL | Назначение, авторизация | Пример запроса → ответа | Возможные ошибки |
|---|---|---|---|
| GET /profile | Получить профиль; USER/ADMIN | — → `{"data":{"email":"a@b.test","createdAt":"2026-01-01T00:00:00Z"},"meta":{}}` | 401 |
| PATCH /profile | Изменить разрешённые поля профиля; USER/ADMIN | `{"displayName":"Alex"}` → `{"data":{"displayName":"Alex","email":"a@b.test"},"meta":{}}` | 400, 401, 409 |
| GET /profile/settings | Прочитать настройки; USER/ADMIN | — → `{"data":{"theme":"system"},"meta":{}}` | 401 |
| PATCH /profile/settings | Изменить allowlisted настройки; USER/ADMIN | `{"theme":"dark"}` → `{"data":{"theme":"dark"},"meta":{}}` | 400, 401 |

## Providers

| Method / URL | Назначение, авторизация | Пример запроса → ответа | Возможные ошибки |
|---|---|---|---|
| GET /providers | Список включённых провайдеров; USER/ADMIN | — → `{"data":{"items":[{"id":"uuid","code":"openai","name":"OpenAI"}]},"meta":{}}` | 401 |
| GET /providers/{providerId} | Описание включённого провайдера; USER/ADMIN | — → `{"data":{"id":"uuid","code":"openai","name":"OpenAI","capabilities":["text"]},"meta":{}}` | 401, 404 |

## Credentials

### Phase 3.5 provider connections

All provider-connection endpoints require `Authorization: Bearer <accessToken>`. Supported provider identifiers are `openai`, `gemini`, `anthropic`, and `deepseek`. No external provider API calls or validation are performed in this phase.

| Method / URL | Назначение | Пример | Возможные ошибки |
|---|---|---|---|
| POST `/providers/connections` | Создать собственное подключение | `{"provider":"openai","name":"Work","api_key":"sk-example"}` → public connection, `201` | 400 invalid_request/unsupported_provider, 401, 409, 500 |
| GET `/providers/connections` | Список только своих подключений | — → `{"data":{"connections":[...]},"meta":{}}` | 401, 500 |
| GET `/providers/connections/{id}` | Получить metadata своего подключения | — → public connection | 401, 404, 500 |
| PATCH `/providers/connections/{id}` | Изменить name и/или заменить `api_key` | `{"name":"Personal","api_key":"new-key"}` → public connection | 400, 401, 404, 409, 500 |
| DELETE `/providers/connections/{id}` | Удалить своё подключение | — → `{"data":{"ok":true},"meta":{}}` | 401, 404, 500 |

Responses contain only `id`, `provider`, `name`, `apiKeyMasked`, `createdAt`, and `updatedAt`. They never contain plaintext API keys, ciphertext, nonces, or encryption configuration. `apiKeyMasked` is a display hint only; short/unusual keys use the generic `••••` mask. Default connections are deferred because the existing schema has no default state.

The legacy `/credentials` examples below describe the future provider catalog/credential contract and are not Phase 3.5 routes; use `/providers/connections` for the implemented API.

Пользователь может иметь несколько именованных подключений одного provider; label опционален. Повторное подключение разрешено, отдельного ограничения «одно подключение на provider» нет.

| Method / URL | Назначение, авторизация | Пример запроса → ответа | Возможные ошибки |
|---|---|---|---|
| GET /credentials | Список собственных подключений без секрета; USER/ADMIN | — → `{"data":{"items":[{"id":"uuid","providerId":"uuid","status":"VALID","keyHint":"••••abcd"}]},"meta":{}}` | 401 |
| POST /credentials | Добавить и проверить ключ; USER/ADMIN | `{"providerId":"uuid","apiKey":"secret","label":"Work"}` → `{"data":{"id":"uuid","status":"VALID","keyHint":"••••abcd"},"meta":{}}` | 400, 401, 404 provider_unavailable, 409 duplicate, 422 invalid_credential, 429, 502, 504 |
| PUT /credentials/{credentialId} | Заменить ключ, повторно проверить; USER/ADMIN | `{"apiKey":"new-secret"}` → `{"data":{"id":"uuid","status":"VALID","keyHint":"••••wxyz"},"meta":{}}` | 400, 401, 404, 422 invalid_credential, 429, 502, 504 |
| POST /credentials/{credentialId}/validate | Проверить сохранённое подключение; USER/ADMIN | `{}` → `{"data":{"status":"VALID","checkedAt":"…"},"meta":{}}` | 401, 404, 422 invalid_credential, 429, 502, 504 |
| DELETE /credentials/{credentialId} | Удалить подключение и очистить секретные поля текущей записи; USER/ADMIN | — → `{"data":{"ok":true},"meta":{}}` | 401, 404 |

## Models

| Method / URL | Назначение, авторизация | Пример запроса → ответа | Возможные ошибки |
|---|---|---|---|
| GET /providers/{providerId}/models | Список доступных моделей активного provider; USER/ADMIN | query `?cursor=…&limit=50` → `{"data":{"items":[{"id":"uuid","externalId":"model-x","name":"Model X","capabilities":["text"]}],"nextCursor":null},"meta":{}}` | 400, 401, 404 |

## Chat

| Method / URL | Назначение, авторизация | Пример запроса → ответа | Возможные ошибки |
|---|---|---|---|
| POST /chat/completions | Отправить текст в существующий диалог; USER/ADMIN; заголовок Idempotency-Key обязателен; подключение берётся только из conversation | `{"conversationId":"uuid","message":"Hello"}` → `{"data":{"userMessage":{"id":"uuid","status":"COMPLETED","text":"Hello"},"assistantMessage":{"id":"uuid","status":"COMPLETED","text":"Hi","usage":{"inputTokens":3,"outputTokens":2}}},"meta":{}}` | 400, 401, 403, 404, 409 idempotency_key_reused, 413 context_too_large, 422 provider_model_credential_mismatch/credential_unavailable, 429, 502, 503, 504 |

## Conversations

| Method / URL | Назначение, авторизация | Пример запроса → ответа | Возможные ошибки |
|---|---|---|---|
| POST /conversations | Создать собственный диалог; Bearer JWT | `{"title":"Draft","provider_connection_id":"uuid"}` → `{"data":{"id":"uuid","title":"Draft","createdAt":"…"},"meta":{}}` | 400, 401, 404 |
| GET /conversations?limit=20&offset=0 | Список собственных диалогов по `updatedAt DESC`; Bearer JWT | `{"data":{"items":[…],"nextOffset":20},"meta":{}}` | 400, 401 |
| GET /conversations/{id} | Детали собственного диалога; Bearer JWT | `{"data":{"id":"uuid","title":"Draft"},"meta":{}}` | 401, 404 |
| GET /conversations/{id}/messages?limit=50&offset=0 | История сообщений по `createdAt ASC`; Bearer JWT | `{"data":{"items":[{"role":"user","content":"Hello"}],"nextOffset":null},"meta":{}}` | 400, 401, 404 |
| DELETE /conversations/{id} | Удалить собственный диалог и сообщения; Bearer JWT | — → `{"data":{"ok":true},"meta":{}}` | 401, 404 |

Для сохранения истории передайте `conversation_id` в запросах completion; он должен принадлежать текущему пользователю и быть связан с тем же `provider_connection_id`. Пользовательское сообщение сохраняется до вызова provider, а ответ assistant — только после успешного обычного ответа или события `message_end` в SSE. При ошибке/отмене provider незавершённый assistant не сохраняется; уже сохранённое пользовательское сообщение остаётся в истории. Запросы без `conversation_id` сохраняют обратную совместимость и историю не изменяют.

## AI Gateway: chat completions

`POST /api/v1/chat/completions` requires a Bearer access token and sends a non-streaming completion through an owned provider connection.

```json
{"provider_connection_id":"uuid","model":"provider-model","messages":[{"role":"user","content":"Hello"}],"temperature":0.7,"max_tokens":1000}
```

Supported providers are `openai`, `gemini`, `anthropic`, and `deepseek`. Requests contain 1–50 messages (roles `system`, `user`, `assistant`), each up to 32 KiB and 128 KiB total; temperature is 0–2 and `max_tokens` is 0–131072. The connection is always resolved for the authenticated user.

Successful response (`200`, standard `data` envelope) contains `requestId`, `provider`, `model`, `assistantMessage`, and available `usage`/`finishReason` metadata. `usage` is omitted when the provider does not return token usage. Finish reason values remain provider-specific in this initial implementation. Errors use stable codes including `invalid_request`, `not_found`, `provider_rate_limited`, `provider_unavailable`, `provider_timeout`, and `provider_malformed_response`; raw provider bodies are never returned. A valid upstream `Retry-After` delay is forwarded for rate limits. Streaming is available at the endpoint below; retries, model discovery, history, and tool calls remain deferred.

### Streaming completions

`POST /api/v1/chat/completions/stream` uses the same authenticated request body and provider ownership rules. Before the first SSE event, validation, connection lookup, credential decryption, and upstream connection establishment must succeed; failures use the ordinary JSON error envelope. After streaming starts, failures are sent as an SSE `error` event because the HTTP status is already `200`. The upstream stream is bounded by `PROVIDER_STREAM_TIMEOUT` (default `5m`); the ordinary HTTP write deadline is cleared for the stream and the provider timeout remains the lifecycle bound.

Headers:

```text
Content-Type: text/event-stream; charset=utf-8
Cache-Control: no-cache
X-Accel-Buffering: no
```

Events are ordered as `message_start`, zero or more `content_delta`, then `message_end`. Each event is separated by a blank line:

```text
event: message_start
data: {"requestId":"uuid","provider":"openai","model":"gpt-model"}

event: content_delta
data: {"text":"Hello"}

event: message_end
data: {"finishReason":"stop","usage":{"promptTokens":2,"completionTokens":3,"totalTokens":5}}
```

Errors use `event: error` with `{ "code": "provider_unavailable", "message": "Provider unavailable" }`. Provider payloads and credentials are never forwarded. The server stops the upstream request when the client context is canceled. Usage may be unavailable, and finish reason values remain provider-specific across providers.

## Administration

Роль ADMIN назначается только доверенным bootstrap/операционной процедурой; публичной регистрации администратора нет. ADMIN API работает в том же backend, но каждый маршрут использует admin middleware/use case authorization и пишет audit event.

| Method / URL | Назначение, авторизация | Пример запроса → ответа | Возможные ошибки |
|---|---|---|---|
| GET /admin/users | Поиск/пагинация пользователей; ADMIN | query `?q=...&status=ACTIVE&cursor=...` → `{"data":{"items":[{"id":"uuid","email":"a@b.test","status":"ACTIVE","roles":["USER"]}],"nextCursor":null},"meta":{}}` | 401, 403, 400 |
| GET /admin/users/{userId} | Просмотр безопасного профиля и сводки; ADMIN | — → `{"data":{"id":"uuid","email":"a@b.test","status":"ACTIVE","createdAt":"…"},"meta":{}}` | 401, 403, 404 |
| PATCH /admin/users/{userId}/status | Блокировать/разблокировать; ADMIN | `{"status":"BLOCKED","reason":"abuse"}` → `{"data":{"id":"uuid","status":"BLOCKED"},"meta":{}}` | 400, 401, 403, 404, 409 last_admin |
| GET /admin/stats | Агрегированная статистика платформы; ADMIN | query `?from=...&to=...` → `{"data":{"users":120,"activeUsers":82,"conversations":900,"messages":5200},"meta":{}}` | 400, 401, 403 |
| GET /admin/providers | Каталог с состоянием включения; ADMIN | — → `{"data":{"items":[{"id":"uuid","code":"openai","enabled":true}]},"meta":{}}` | 401, 403 |
| PATCH /admin/providers/{providerId} | Включить/выключить или изменить безопасные метаданные; ADMIN | `{"enabled":false}` → `{"data":{"id":"uuid","enabled":false},"meta":{}}` | 400, 401, 403, 404, 409 in_use |
| POST /admin/providers/{providerId}/models | Добавить каталоговую модель поддерживаемому adapter; ADMIN | `{"externalId":"model-x","displayName":"Model X","enabled":true,"capabilities":["text"]}` → `{"data":{"id":"uuid","externalId":"model-x","enabled":true},"meta":{}}` | 400, 401, 403, 404, 409 duplicate |
| PATCH /admin/models/{modelId} | Изменить публичные метаданные/доступность; ADMIN | `{"enabled":false}` → `{"data":{"id":"uuid","enabled":false},"meta":{}}` | 400, 401, 403, 404 |
| GET /admin/events | Просмотр аудита/событий без секретов; ADMIN | query `?cursor=...&type=...` → `{"data":{"items":[{"action":"USER_BLOCKED","createdAt":"…","requestId":"…"}],"nextCursor":null},"meta":{}}` | 400, 401, 403 |

## Правила совместимости и владения

Перед созданием диалога backend проверяет: provider включён; model существует, включена и принадлежит именно этому provider; provider имеет зарегистрированный adapter; credential принадлежит текущему user, активна и относится к этому provider. Несовпадение комбинации — 422 `provider_model_credential_mismatch` (чужой/несуществующий resource возвращается как 404, чтобы не раскрывать его существование).

На каждом запросе к диалогу backend проверяет owner по user id из access token. Чужой conversation возвращает 404. При отправке chat model/provider берутся из закреплённого диалога; переданные клиентом альтернативные IDs запрещены/не принимаются. Credential закрепляется при создании conversation. Если он был удалён или признан invalid, вернуть 422 `credential_unavailable`; автоматического fallback на другой ключ нет. Чтобы сменить модель, provider или key, клиент создаёт новый диалог.

## Idempotency для chat

Ключ уникален в пределах пользователя. Backend вычисляет hash канонического семантического тела запроса и резервирует запись вместе с PENDING messages короткой транзакцией; сетевой вызов провайдера идёт после commit и без открытой транзакции.

- Повтор с тем же ключом и тем же hash при IN_PROGRESS получает 202 `{"data":{"status":"IN_PROGRESS"},"meta":{"retryAfterSeconds":2}}`; клиент может повторить запрос.
- Тот же ключ с отличающимся hash получает 409 `idempotency_key_reused`.
- Повтор после COMPLETED возвращает сохранённый первоначальный status и тот же response envelope/result; второй вызов AI не выполняется. Ошибки провайдера после резервирования, отмена и истечение lease являются финальными результатами: user message COMPLETED, assistant placeholder FAILED с безопасным error_code, idempotency record COMPLETED с исходным status/error envelope. Ошибки до резервирования (auth/валидация/rate limit) записи не создают.
- Финальный отказ после начала операции также фиксируется и воспроизводится как завершённый результат: тот же HTTP status и error envelope либо сохранённый результат с assistant message FAILED. Ошибки до резервирования операции (валидация/auth/rate limit) не сохраняют idempotency record.
- Записи сохраняются до `expires_at` (плановое значение 24 часа), затем могут быть очищены; после истечения повтор считается новой операцией. Ключ не является средством авторизации.

## Email verification

Создание пользователя/токена (или resend/reset токена) и записи `email_outbox` выполняется атомарно в PostgreSQL. Отдельный worker читает непереданные события с блокировкой/lease, отправляет письмо через настроенный email transport и помечает доставку; временные сбои повторяются с backoff, постоянные ошибки переходят в dead-letter статус для операционного разбора. Повторная доставка возможна, письмо/ссылка одноразовые, token хранится в `auth_tokens` только как hash; материал для ссылки хранится в outbox в защищённом виде и очищается после доставки/истечения. Ответ API не ждёт отправки и не сообщает о наличии аккаунта.

Статус PENDING означает, что адрес email не подтверждён. Регистрация создаёт пользователя без access/refresh tokens и отправляет одноразовую ссылку/код. До подтверждения login/refresh и защищённые операции запрещены. Блокировка переводит пользователя в BLOCKED независимо от подтверждения; после разблокировки backend возвращает его в PENDING, если email_verified_at отсутствует, иначе в ACTIVE. Reset/change password и verification tokens одноразовые, хранятся на сервере только в виде hash с ограниченным сроком действия. Ответ forgot/resend не раскрывает, зарегистрирован ли email. После успешной верификации статус становится ACTIVE. BLOCKED остаётся отдельным состоянием и не снимается подтверждением email. В admin PATCH со статусом ACTIVE смысл — разблокировать: backend выбирает PENDING, если email ещё не подтверждён, или ACTIVE, если email_verified_at установлен.

Реклама пока не имеет endpoint: добавить отдельный ресурс и API при утверждении требований к размещению, таргетингу и модерации.
