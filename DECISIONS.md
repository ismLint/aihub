# AI Hub Architecture Decisions

Статусы: **Принято** — утверждено заказчиком или выбрано в Phase 0.1; **Открыто** — требуется продуктовое уточнение до соответствующего этапа.

| ID | Статус | Решение | Основание / последствия |
|---|---|---|---|
| ADR-001 | Принято | Backend — Go modular monolith, net/http, PostgreSQL/pgx | Простая эксплуатация при чётких внутренних границах; сервисы выделяются только при необходимости |
| ADR-002 | Принято | Android — Java, XML, Material Components; REST через Retrofit/OkHttp | Соответствует заданному стеку |
| ADR-003 | Принято | Android обращается только к AI Hub backend | Централизованные auth, лимиты, защита ключей и единая история |
| ADR-004 | Принято | Первая версия включает OpenAI, Gemini, Anthropic Claude, DeepSeek через общий adapter contract | Новый provider добавляется реализацией адаптера и записью каталога |
| ADR-005 | Принято | API keys зашифрованы AES-256-GCM, ключевой материал хранится вне PostgreSQL; plaintext клиенту не возвращается | Минимизирует ущерб от утечки DB; необходима ротация ключей |
| ADR-006 | Принято | Роли USER и ADMIN; admin UI внутри Android, авторизация строго на backend | UI-фильтр только UX; каждое admin действие проверяется сервером и аудитируется |
| ADR-007 | Принято | Только текстовые сообщения в первой версии | Мультимодальные content parts и файловое хранилище откладываются |
| ADR-008 | Выбрано | Refresh token — opaque random token, в БД только hash, rotation per session, reuse revokes family | Проще отозвать и обнаружить кражу, чем долгоживущий refresh JWT |
| ADR-009 | Выбрано | Access token — короткоживущий JWT; roles/status проверяются актуально согласно выбранной стратегии | JWT удобен для API; важно не полагаться на устаревшие claims после блокировки |
| ADR-010 | Выбрано | Каталог provider/model глобальный; пользовательский credential и история — tenant-owned | Чёткое разделение платформенных и личных данных |
| ADR-011 | Выбрано | Модели активируются администратором в каталоге; код адаптера регистрируется статически при старте | DB не исполняет код и не может произвольно подключить endpoint/plugin |
| ADR-012 | Выбрано | REST JSON, cursor pagination, Idempotency-Key для отправки сообщения; синхронный ответ для первого MVP | Минимальная сложность; streaming добавляется позднее, если UX требует |
| ADR-013 | Выбрано | API error envelope со стабильным code и requestId; логи структурированные и redact-by-allowlist | Единая диагностика без утечки секретов |
| ADR-014 | Открыто | Размещение Android Gradle project: перенос текущей root-проектации в android/ или оставить в корне с backend/ рядом | В репозитории уже есть root Gradle/Android skeleton. Перенос структурно чище, но требует отдельно обновить Android Studio/CI пути |
| ADR-015 | Открыто | Нужен ли displayName профиля и изменение email в MVP | Определить поля и подтверждение email до API implementation |
| ADR-016 | Открыто | Политика удаления/экспорта, срок хранения и резервных копий переписки | Требует продуктового и юридического решения; влияет на DELETE /users/me и retention |
| ADR-017 | Принято | У пользователя может быть несколько именованных подключений одного provider; label опционален. Повторное подключение допускается, а диалог навсегда закрепляется за выбранным credential ID | Поддерживает личные/рабочие ключи и явный выбор; credential ID, user и provider обеспечиваются составными FK; уникальности по активным credential на provider нет |
| ADR-018 | Открыто | Production secret manager/KMS и deployment provider | Определить среду до настройки envelope encryption |
| ADR-019 | Открыто | Нужны ли SSE streaming, отмена генерации и сохранение частичного ответа в MVP | Синхронный API проще; UX чата может требовать потоковую выдачу |
| ADR-020 | Открыто | Лимиты тарифов/квот и ответственность за расход средств от личных ключей | Нужны значения max request/context, concurrency и abuse controls |
| ADR-021 | Открыто | Условия назначения ADMIN и политика защиты последнего администратора | Админ роль только через bootstrap/операционный процесс; требуется согласовать аудит и break-glass |
| ADR-022 | Открыто | Требования к MFA | Email verification и password reset входят в MVP; MFA требует отдельного продуктового решения |
| ADR-023 | Принято | Email verification и password reset доставляются через PostgreSQL transactional outbox: создание/ротация одноразового token и outbox event атомарны; worker повторяет временно неудачную отправку с backoff, не раскрывая token в логах | Не теряем письмо между фиксацией auth-состояния и вызовом SMTP; доставка at-least-once, сообщения имеют дедупликационный event ID; отдельная outbox таблица нужна |
| ADR-024 | Принято | Chat idempotency state IN_PROGRESS завершается в COMPLETED при успешной генерации либо любом фиксируемом финальном результате, включая ошибку провайдера, отмену и истечение lease; повтор не запускает AI заново | Messages остаются историей результата: user COMPLETED, assistant COMPLETED или FAILED; зависшие PENDING операции reconcile-ятся в FAILED без повторного вызова provider |
| ADR-025 | Принято | Удаление API credential очищает секретные поля из текущей PostgreSQL строки и делает credential недоступным; общий внешний master key не даёт обещать гарантированное уничтожение ciphertext в уже созданных backup | Backup ciphertext остаётся защищённым ключом и живёт по backup retention; немедленное криптографическое уничтожение backup потребовало бы отдельного DEK на credential и KMS lifecycle |
| ADR-026 | Принято | Access token — HS256 JWT на 15 минут; refresh token — 256-bit opaque value, в БД только SHA-256 hash, session rotation выполняется транзакционно; replay отзывается на уровне refresh family | JWT configuration is explicit and startup-validated; row locking prevents concurrent refresh reuse |
| ADR-027 | Принято | При смене пароля текущая refresh session сохраняется, все остальные sessions пользователя отзываются; удаление аккаунта немедленное и каскадное | Не обрываем текущий запрос после успешной смены пароля; persistent credentials немедленно удаляются, а stateless access JWT живёт до короткого exp |
| ADR-028 | Принято | Provider API keys шифруются AES-256-GCM ключом `PROVIDER_ENCRYPTION_KEY` (Base64, 32 bytes), в API возвращается только mask; default connection откладывается | Existing `provider_connections` has no default state; adding a non-secret `api_key_hint` avoids decrypting credentials for list/detail |
| ADR-029 | Принято | Phase 3.6 uses fixed server-side provider adapters and a synchronous unified completion API; no client-supplied upstream URLs, automatic retries, or model discovery | Prevents SSRF and retry side effects while keeping provider-specific wire formats isolated and testable |
| ADR-030 | Принято | Phase 3.7 adds a separate SSE endpoint over the existing gateway; adapters emit typed normalized events, and the server emits JSON `error` events after HTTP streaming starts | HTTP status cannot change after SSE begins; raw provider events and credentials remain internal; client cancellation cancels the upstream request |
| ADR-031 | Принято | Phase 3.8 saves the authenticated user's message before provider execution, but persists an assistant message only after a successful non-streaming response or `message_end` stream event | Provider failure/cancellation leaves the user message for audit/history and never presents a partial assistant response as complete; requests without `conversation_id` remain backward-compatible and do not persist history |

## Несогласованность/вопросы

Прямого противоречия между утверждёнными требованиями нет. Требование «административная панель — часть Android» означает встроенные экраны приложения; backend admin API остаётся обязательной серверной границей. Админ не получает секреты пользователей. Открытые продуктовые/операционные решения перечислены ADR-014—022 и не должны молча считаться утверждёнными.
