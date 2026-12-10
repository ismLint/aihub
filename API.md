# AI Hub REST API (предварительная спецификация)

Base URL: `/api/v1`. JSON UTF-8. Защищённые запросы передают `Authorization: Bearer <access_token>`. Все admin routes требуют активный аккаунт и роль ADMIN, проверяемую backend при каждом запросе. UUID в примерах условные.

Все успешные ответы используют единый envelope `{"data": <payload>, "meta": <optional>}`; для списков payload имеет вид `{"items":[...],"nextCursor":...}`. Во всех примерах успешных ответов показан полный envelope: `{"data": <payload>, "meta": {}}`; `meta` может быть пустым объектом, а пагинация и retry hints передаются в нём. Ошибки едины: `{"error":{"code":"...","message":"...","requestId":"..."}}`; validation details могут содержать безопасные имена полей. Общие ошибки: 400 invalid_request, 401 unauthenticated/token_expired, 403 forbidden/account_blocked, 404 not_found, 409 conflict, 429 rate_limited, 500 internal_error, 502 provider_error, 503 provider_unavailable, 504 provider_timeout. Endpoint-specific отличия перечислены ниже. Секреты никогда не возвращаются.

## Authentication

| Method / URL | Назначение, авторизация | Пример запроса → ответа | Возможные ошибки |
|---|---|---|---|
| POST /auth/register | Создать USER со статусом PENDING и выслать подтверждение email; публичный, без рабочей сессии до подтверждения | `{"email":"a@b.test","password":"..."}` → `{"data":{"user":{"id":"uuid","email":"a@b.test","status":"PENDING"},"verification":{"sent":true}},"meta":{}}` | 400, 409 email_taken, 429 |
| POST /auth/login | Вход; публичный; только ACTIVE account получает tokens | `{"email":"a@b.test","password":"..."}` → `{"data":{"user":{"id":"uuid","status":"ACTIVE"},"tokens":{"accessToken":"…","expiresIn":900,"refreshToken":"…"}},"meta":{}}` | 400, 401 invalid_credentials/email_not_verified, 403 account_blocked, 429 |
| POST /auth/refresh | Ротация refresh token; публичный, требует refresh token в body | `{"refreshToken":"…"}` → `{"data":{"accessToken":"…","expiresIn":900,"refreshToken":"new…"},"meta":{}}` | 400, 401 invalid_refresh_token/reuse_detected, 403 account_blocked |
| POST /auth/logout | Отозвать текущую сессию; публичный с refresh token | `{"refreshToken":"…"}` → `{"data":{"ok":true},"meta":{}}` | 400, 401 invalid_refresh_token |
| POST /auth/password/forgot | Запросить письмо для восстановления; публичный, одинаковый ответ для известного/неизвестного email | `{"email":"a@b.test"}` → `{"data":{"accepted":true},"meta":{}}` | 400, 429 |
| POST /auth/password/reset | Сменить пароль по одноразовому reset token из письма; публичный | `{"token":"…","newPassword":"…"}` → `{"data":{"ok":true},"meta":{}}` | 400, 401 invalid_or_expired_token, 429 |
| POST /auth/password/change | Сменить пароль текущего пользователя; USER/ADMIN, требует текущий пароль | `{"currentPassword":"…","newPassword":"…"}` → `{"data":{"ok":true},"meta":{}}` | 400, 401, 403, 429 |
| POST /auth/email/verify | Подтвердить email по одноразовому коду/токену; публичный | `{"token":"…"}` → `{"data":{"status":"ACTIVE"},"meta":{}}` | 400, 401 invalid_or_expired_token, 409 already_verified, 429 |
| POST /auth/email/resend | Повторно запросить письмо; публичный и не раскрывающий существование email | `{"email":"a@b.test"}` → `{"data":{"accepted":true},"meta":{}}` | 400, 429 |

## Users

| Method / URL | Назначение, авторизация | Пример запроса → ответа | Возможные ошибки |
|---|---|---|---|
| GET /users/me | Текущий user и роли; USER/ADMIN | — → `{"data":{"id":"uuid","email":"a@b.test","roles":["USER"],"status":"ACTIVE"},"meta":{}}` | 401, 403 |
| DELETE /users/me | Запросить удаление аккаунта и связанных данных согласно retention; USER/ADMIN | `{"password":"..."}` → `{"data":{"status":"deletion_scheduled"},"meta":{}}` | 400, 401, 409 deletion_unavailable, 429 |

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
| GET /conversations | Список только своих диалогов; USER/ADMIN | query `?cursor=…&limit=30` → `{"data":{"items":[{"id":"uuid","title":"…","updatedAt":"…"}],"nextCursor":null},"meta":{}}` | 400, 401 |
| POST /conversations | Создать пустой диалог; USER/ADMIN | `{"providerId":"uuid","modelId":"uuid","credentialId":"uuid","title":"Draft"}` → `{"data":{"id":"uuid","title":"Draft","createdAt":"…"},"meta":{}}` | 400, 401, 404, 422 provider_model_credential_mismatch |
| GET /conversations/{conversationId} | Детали своего диалога и пагинация сообщений; USER/ADMIN | query `?messagesCursor=…&limit=50` → `{"data":{"id":"uuid","messages":[{"id":"uuid","role":"USER","text":"Hello"}],"nextCursor":null},"meta":{}}` | 401, 404 |
| PATCH /conversations/{conversationId} | Переименовать/архивировать свой диалог; USER/ADMIN | `{"title":"Project"}` → `{"data":{"id":"uuid","title":"Project"},"meta":{}}` | 400, 401, 404 |
| DELETE /conversations/{conversationId} | Удалить свой диалог и сообщения; USER/ADMIN | — → `{"data":{"ok":true},"meta":{}}` | 401, 404 |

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
