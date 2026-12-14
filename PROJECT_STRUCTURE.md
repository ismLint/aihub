# AI Hub Repository Structure

Один Git-репозиторий; Android и backend логически разделены. Текущее содержимое проекта сохраняется. Предлагаемая целевая структура:

```text
aihub/
├── android/                         # Java Android Studio project
│   ├── app/
│   │   ├── src/main/java/<package>/
│   │   │   ├── app/                 # Application, navigation, DI/bootstrap
│   │   │   ├── core/                # network, auth, errors, secure storage
│   │   │   ├── data/                # Retrofit DTOs, repositories, mappers
│   │   │   ├── domain/              # models, repository contracts, use cases
│   │   │   └── feature/             # auth, chat, history, credentials, admin
│   │   ├── src/main/res/
│   │   │   ├── layout/              # XML layouts
│   │   │   ├── values/              # strings, themes, colors
│   │   │   └── navigation/          # navigation resources if used
│   │   └── src/test/                # local JVM tests
│   ├── build.gradle
│   └── settings.gradle
├── backend/                         # Go modular monolith
│   ├── cmd/api/main.go              # composition root and HTTP startup
│   ├── internal/
│   │   ├── auth/
│   │   ├── crypto/                  # AES-256-GCM secret encryption
│   │   ├── password/                 # Argon2id hashing and verification
│   │   ├── validation/               # user registration input validation
│   │   ├── users/
│   │   ├── catalog/
│   │   ├── credentials/
│   │   ├── chat/
│   │   ├── conversations/
│   │   ├── providers/                # common contract + adapters
│   │   ├── admin/
│   │   ├── audit/
│   │   └── platform/                 # config, pgx, http, errors, logging
│   ├── migrations/                   # Goose SQL migrations (Phase 3.1 initial schema)
│   ├── tests/integration/            # PostgreSQL integration tests (integration tag)
│   ├── go.mod
│   └── README.md
├── docs/                             # optional future detailed design records
├── ARCHITECTURE.md
├── DATABASE.md
├── API.md
├── SECURITY.md
├── PROJECT_STRUCTURE.md
├── ROADMAP.md
├── DECISIONS.md
├── .gitignore
└── README.md
```

В текущей заготовке Android Gradle project расположен в корне (`src/`, `build.gradle`). Поэтому перенос его внутрь `android/` — организационное изменение, а не часть документационной фазы: перед переносом проверить Android Studio project settings, CI и существующие инструкции. Альтернатива — оставить Android Gradle project в корне и создать только `backend/`; это минимизирует миграционные изменения, но корень будет менее явно разделять платформы. Рекомендуется зафиксировать перенос как отдельную задачу до начала реализации, не выполнять автоматически.

## Назначение корневых документов

- ARCHITECTURE.md — границы модулей и основные потоки.
- DATABASE.md — сущности и владение данными.
- API.md — предварительный REST контракт.
- SECURITY.md — модель безопасности и эксплуатационные требования.
- PROJECT_STRUCTURE.md — целевое дерево проекта.

Phase 3.2–3.5 implements `internal/auth` (registration, credential verification, JWT issuance/validation, session lifecycle, and refresh rotation), `internal/users` (profile, password change, and account deletion rules), `internal/credentials` (provider allowlist, encrypted connection lifecycle, and public metadata), `internal/crypto` (AES-256-GCM), `internal/password` (Argon2id), and `internal/validation`. `internal/middleware/auth.go` validates Bearer access JWTs and places trusted user/session identity in request context. Auth, user, and provider handlers contain only HTTP decoding, status mapping, and public response shaping.
- ROADMAP.md — последовательность релизных этапов.
- DECISIONS.md — принятые решения и открытые вопросы.

Phase 3.6 adds `internal/gateway/` for unified completion validation, credential lookup, provider selection and normalized responses, and `internal/providers/` for independently testable OpenAI, Gemini, Anthropic and DeepSeek HTTP adapters. Phase 3.7 extends the same modules with typed streaming events, provider-specific stream parsers, and the SSE handler in `internal/handler/`.

Phase 3.8 adds `internal/conversations/` for owner-scoped conversation/message business rules and public models, and `internal/chat/` for the shared persistence orchestration around synchronous and streaming gateway calls. SQL remains in `internal/repository/`; HTTP routing remains in `internal/handler/`.
