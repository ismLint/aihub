# AI Hub Roadmap

Этапы независимы по проверяемому результату, однако следующий зависит от согласованного API/данных предыдущего.

| Этап | Результат | Критерий готовности |
|---|---|---|
| 0. Архитектурная фиксация | Согласованные документы, решения и MVP scope | Приняты API, retention и правила credentials |
| 1. Backend foundation | Modular monolith, HTTP middleware, pgx, config/logging, PostgreSQL schema | Сервис стартует конфигурируемо, ошибки и request ID единообразны |
| 2. Identity and access | Регистрация/вход, роли USER/ADMIN, сессии, refresh rotation, блокировка | Повторное использование refresh отзывается; заблокированный user не вызывает API |
| 3.2. Registration foundation | Регистрация, Argon2id password storage/verification, validation, HTTP contract | `POST /api/v1/auth/register` persists a public user without issuing a session; covered by unit/HTTP/integration tests |
| 3.3. JWT and sessions | Login, HS256 access JWT, persistent refresh sessions, rotation, logout, protected `/auth/me` | Access JWT claims are validated; refresh reuse is rejected/family-revoked; PostgreSQL integration tests pass |
| 3.4. User profile API | Authenticated profile read/update, password change, account deletion | User ID comes from JWT context; password change revokes other sessions; account deletion uses existing cascades |
| 3.5. AI provider management | Encrypted user-owned provider connections for OpenAI, Gemini, Anthropic, and DeepSeek | AES-256-GCM credentials are persisted safely; no provider API calls are made |
| 3.6. AI Gateway initial implementation | Authenticated non-streaming unified completions through owned provider connections and four adapters | Provider-specific requests are normalized, bounded, context-aware, and credential-safe; no retries |
| 3.7. Streaming responses | Authenticated SSE completions with typed normalized events through all four provider adapters | Events are incremental and ordered; cancellation, provider errors, and credentials are handled safely |
| 3.8. Conversation history and persistence | Owner-scoped conversation/message APIs and persistence for synchronous and SSE completions | Existing schema is reused; successful assistant responses are persisted without partial-message duplication |
| 3. Global catalog | Четыре provider adapters и каталог моделей | Каталог фильтрует недоступные модели; адаптеры переводят ошибки в общие категории |
| 4. Credentials | AES-256-GCM через внешний key manager, add/replace/delete/validate | Ключ не возвращается и не попадает в логи; проверка безопасно сообщает статус |
| 5. Text chat and history | Диалоги, текстовые сообщения, идемпотентность, пагинация | Вызов провайдера, обработка ошибок и сохранение истории согласованы |
| 6. Android user MVP | Auth, profile, provider setup, model picker, text chat, history | XML/Material UI работает с API и корректно обновляет access token |
| 7. In-app administration | ADMIN screens: users, status, stats, catalog, events | Сервер отвергает admin запрос от USER независимо от UI |
| 8. Production readiness | Rate limits, backups, observability, deletion/retention, deployment | Восстановление проверено, secrets management и operational runbook готовы |
| 9. Future capabilities | Attachments/images, ads, дополнительные providers | Каждая возможность получает отдельные API/DB/retention/security решения |

## Предлагаемая граница MVP

MVP: email/password, USER/ADMIN, четыре встроенных provider adapters, пользователи сами хранят ключи, текстовый чат, серверная история, in-app admin. В первой итерации синхронный и SSE completion endpoints; не включать файлы/изображения, рекламу, соцлогин, пользовательские роли и микросервисы.

## Этапы acceptance и зависимости

Сначала зафиксировать оставшиеся вопросы в DECISIONS.md. Backend и Android можно разрабатывать параллельно после фиксации DTO/API и ошибок. Контрактные примеры в API.md должны обновляться вместе с изменениями. Миграции БД, исходники и настройки окружения не входят в Phase 0.1.
