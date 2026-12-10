# AI Hub REST API (предварительная спецификация)

Base URL: `/api/v1`. JSON UTF-8. Защищённые запросы передают `Authorization: Bearer <access_token>`. Все admin routes требуют активный аккаунт и роль ADMIN, проверяемую backend при каждом запросе. UUID в примерах условные.

Успешные ответы используют указанный ниже ресурс или `{"data": ...}`. Ошибки едины: `{"error":{"code":"...","message":"...","requestId":"..."}}`; validation details могут содержать безопасные имена полей. Общие ошибки: 400 invalid_request, 401 unauthenticated/token_expired, 403 forbidden/account_blocked, 404 not_found, 409 conflict, 429 rate_limited, 500 internal_error, 502 provider_error, 503 provider_unavailable, 504 provider_timeout. Endpoint-specific отличия перечислены ниже. Секреты никогда не возвращаются.

## Authentication

| Method / URL | Назначение, авторизация | Пример запроса → ответа | Возможные ошибки |
|---|---|---|---|
| POST /auth/register | Создать USER; публичный | `{"email":"a@b.test","password":"..."}` → `{"user":{"id":"uuid","email":"a@b.test"},"tokens":{"accessToken":"…","expiresIn":900,"refreshToken":"…"}}` | 400, 409 email_taken, 429 |
| POST /auth/login | Вход; публичный | `{"email":"a@b.test","password":"..."}` → тот же tokens объект + user | 400, 401 invalid_credentials, 429 |
| POST /auth/refresh | Ротация refresh token; публичный, требует refresh token в body | `{"refreshToken":"…"}` → `{"accessToken":"…","expiresIn":900,"refreshToken":"new…"}` | 400, 401 invalid_refresh_token/reuse_detected, 403 account_blocked |
| POST /auth/logout | Отозвать текущую сессию; публичный с refresh token | `{"refreshToken":"…"}` → `{"ok":true}` | 400, 401 invalid_refresh_token |

## Users

| Method / URL | Назначение, авторизация | Пример запроса → ответа | Возможные ошибки |
|---|---|---|---|
| GET /users/me | Текущий user и роли; USER/ADMIN | — → `{"id":"uuid","email":"a@b.test","roles":["USER"],"status":"ACTIVE"}` | 401, 403 |
| DELETE /users/me | Запросить удаление аккаунта и связанных данных согласно retention; USER/ADMIN | `{"password":"..."}` → `{"status":"deletion_scheduled"}` | 400, 401, 409 deletion_unavailable, 429 |

## Profile

| Method / URL | Назначение, авторизация | Пример запроса → ответа | Возможные ошибки |
|---|---|---|---|
| GET /profile | Получить профиль; USER/ADMIN | — → `{"email":"a@b.test","createdAt":"2026-01-01T00:00:00Z"}` | 401 |
| PATCH /profile | Изменить разрешённые поля профиля; USER/ADMIN | `{"displayName":"Alex"}` → `{"displayName":"Alex","email":"a@b.test"}` | 400, 401, 409 |
| GET /profile/settings | Прочитать настройки; USER/ADMIN | — → `{"data":{"theme":"system"}}` | 401 |
| PATCH /profile/settings | Изменить allowlisted настройки; USER/ADMIN | `{"theme":"dark"}` → `{"data":{"theme":"dark"}}` | 400, 401 |

## Providers

| Method / URL | Назначение, авторизация | Пример запроса → ответа | Возможные ошибки |
|---|---|---|---|
| GET /providers | Список включённых провайдеров; USER/ADMIN | — → `{"items":[{"id":"uuid","code":"openai","name":"OpenAI"}]}` | 401 |
| GET /providers/{providerId} | Описание включённого провайдера; USER/ADMIN | — → `{"id":"uuid","code":"openai","name":"OpenAI","capabilities":["text"]}` | 401, 404 |

## Credentials

| Method / URL | Назначение, авторизация | Пример запроса → ответа | Возможные ошибки |
|---|---|---|---|
| GET /credentials | Список собственных подключений без секрета; USER/ADMIN | — → `{"items":[{"id":"uuid","providerId":"uuid","status":"VALID","keyHint":"••••abcd"}]}` | 401 |
| POST /credentials | Добавить и проверить ключ; USER/ADMIN | `{"providerId":"uuid","apiKey":"secret","label":"Work"}` → `{"id":"uuid","status":"VALID","keyHint":"••••abcd"}` | 400, 401, 404 provider_unavailable, 409 duplicate, 422 invalid_credential, 429, 502, 504 |
| PUT /credentials/{credentialId} | Заменить ключ, повторно проверить; USER/ADMIN | `{"apiKey":"new-secret"}` → `{"id":"uuid","status":"VALID","keyHint":"••••wxyz"}` | 400, 401, 404, 422 invalid_credential, 429, 502, 504 |
| POST /credentials/{credentialId}/validate | Проверить сохранённое подключение; USER/ADMIN | `{}` → `{"status":"VALID","checkedAt":"…"}` | 401, 404, 422 invalid_credential, 429, 502, 504 |
| DELETE /credentials/{credentialId} | Удалить/криптографически уничтожить ключ; USER/ADMIN | — → `{"ok":true}` | 401, 404 |

## Models

| Method / URL | Назначение, авторизация | Пример запроса → ответа | Возможные ошибки |
|---|---|---|---|
| GET /providers/{providerId}/models | Список доступных моделей активного provider; USER/ADMIN | query `?cursor=…&limit=50` → `{"items":[{"id":"uuid","externalId":"model-x","name":"Model X","capabilities":["text"]}],"nextCursor":null}` | 400, 401, 404 |

## Chat

| Method / URL | Назначение, авторизация | Пример запроса → ответа | Возможные ошибки |
|---|---|---|---|
| POST /chat/completions | Отправить текст в существующий диалог; USER/ADMIN; заголовок Idempotency-Key обязателен | `{"conversationId":"uuid","credentialId":"uuid","modelId":"uuid","message":"Hello"}` → `{"userMessage":{"id":"uuid","text":"Hello"},"assistantMessage":{"id":"uuid","text":"Hi","usage":{"inputTokens":3,"outputTokens":2}}}` | 400, 401, 403, 404, 409 idempotency_conflict, 413 context_too_large, 422 model_or_credential_invalid, 429, 502, 503, 504 |

## Conversations

| Method / URL | Назначение, авторизация | Пример запроса → ответа | Возможные ошибки |
|---|---|---|---|
| GET /conversations | Список только своих диалогов; USER/ADMIN | query `?cursor=…&limit=30` → `{"items":[{"id":"uuid","title":"…","updatedAt":"…"}],"nextCursor":null}` | 400, 401 |
| POST /conversations | Создать пустой диалог; USER/ADMIN | `{"providerId":"uuid","modelId":"uuid","credentialId":"uuid","title":"Draft"}` → `{"id":"uuid","title":"Draft","createdAt":"…"}` | 400, 401, 404, 422 model_or_credential_invalid |
| GET /conversations/{conversationId} | Детали своего диалога и пагинация сообщений; USER/ADMIN | query `?messagesCursor=…&limit=50` → `{"id":"uuid","messages":[{"id":"uuid","role":"USER","text":"Hello"}],"nextCursor":null}` | 401, 404 |
| PATCH /conversations/{conversationId} | Переименовать/архивировать свой диалог; USER/ADMIN | `{"title":"Project"}` → `{"id":"uuid","title":"Project"}` | 400, 401, 404 |
| DELETE /conversations/{conversationId} | Удалить свой диалог и сообщения; USER/ADMIN | — → `{"ok":true}` | 401, 404 |

## Administration

Роль ADMIN назначается только доверенным bootstrap/операционной процедурой; публичной регистрации администратора нет. ADMIN API работает в том же backend, но каждый маршрут использует admin middleware/use case authorization и пишет audit event.

| Method / URL | Назначение, авторизация | Пример запроса → ответа | Возможные ошибки |
|---|---|---|---|
| GET /admin/users | Поиск/пагинация пользователей; ADMIN | query `?q=...&status=ACTIVE&cursor=...` → `{"items":[{"id":"uuid","email":"a@b.test","status":"ACTIVE","roles":["USER"]}],"nextCursor":null}` | 401, 403, 400 |
| GET /admin/users/{userId} | Просмотр безопасного профиля и сводки; ADMIN | — → `{"id":"uuid","email":"a@b.test","status":"ACTIVE","createdAt":"…"}` | 401, 403, 404 |
| PATCH /admin/users/{userId}/status | Блокировать/разблокировать; ADMIN | `{"status":"BLOCKED","reason":"abuse"}` → `{"id":"uuid","status":"BLOCKED"}` | 400, 401, 403, 404, 409 last_admin |
| GET /admin/stats | Агрегированная статистика платформы; ADMIN | query `?from=...&to=...` → `{"users":120,"activeUsers":82,"conversations":900,"messages":5200}` | 400, 401, 403 |
| GET /admin/providers | Каталог с состоянием включения; ADMIN | — → `{"items":[{"id":"uuid","code":"openai","enabled":true}]}` | 401, 403 |
| PATCH /admin/providers/{providerId} | Включить/выключить или изменить безопасные метаданные; ADMIN | `{"enabled":false}` → `{"id":"uuid","enabled":false}` | 400, 401, 403, 404, 409 in_use |
| POST /admin/providers/{providerId}/models | Добавить каталоговую модель поддерживаемому adapter; ADMIN | `{"externalId":"model-x","displayName":"Model X","enabled":true,"capabilities":["text"]}` → `{"id":"uuid","externalId":"model-x","enabled":true}` | 400, 401, 403, 404, 409 duplicate |
| PATCH /admin/models/{modelId} | Изменить публичные метаданные/доступность; ADMIN | `{"enabled":false}` → `{"id":"uuid","enabled":false}` | 400, 401, 403, 404 |
| GET /admin/events | Просмотр аудита/событий без секретов; ADMIN | query `?cursor=...&type=...` → `{"items":[{"action":"USER_BLOCKED","createdAt":"…","requestId":"…"}],"nextCursor":null}` | 400, 401, 403 |

Реклама пока не имеет endpoint: добавить отдельный ресурс и API при утверждении требований к размещению, таргетингу и модерации.
