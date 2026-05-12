# AI Assistant Catalog

Fullstack-приложение каталога AI-ассистентов из `task.md`: Go backend, PostgreSQL, React SPA, JWT-авторизация, мок LLM по умолчанию и Docker Compose запуск.

## Запуск

```bash
docker-compose up --build
```

После старта:

- Backend: http://localhost:8080
- Frontend: http://localhost:3000
- Healthcheck: http://localhost:8080/_info

Все переменные окружения имеют дефолты в `docker-compose.yaml`. Для локальной разработки можно скопировать `.env.example` в `.env`.

## Тестовый вход

На `/login` доступен `dummyLogin` по ролям:

- `admin`: фиксированный UUID `00000000-0000-4000-8000-000000000001`
- `user`: фиксированный UUID `00000000-0000-4000-8000-000000000002`

Также реализованы дополнительные `/auth/register` и `/auth/login` по email/паролю. Пароль хранится не в открытом виде, а как PBKDF2-SHA256 hash с солью.

## Тесты и coverage

Backend:

```bash
cd backend
go test ./...
go test -p=1 "-coverpkg=./..." "-coverprofile=coverage.out" ./...
go tool cover -func coverage.out
```

Текущий общий backend coverage: `80.9%` statements. Покрыты ключевые HTTP/service сценарии: admin создаёт категорию и ассистента, user запускает ассистента, фильтрация по `categoryId`, запрет запуска неактивного ассистента, сохранение failed-run при ошибке LLM, auth/register/login, favorites, ratings, streaming, config/domain/LLM helpers, in-memory repository и PostgreSQL repository через `sqlmock`.

Frontend:

```bash
cd frontend
npm install
npm test
npm run coverage
npm run lint
npm run build
```

Текущий frontend component coverage: `80%` statements. Покрыты `Pagination`, `RunTable`, `StatusBadge`.

## Архитектура backend

Backend разделён по слоям:

- `cmd/api`: точка входа, конфиг, миграции, сборка зависимостей.
- `internal/httpapi`: REST API, JWT middleware, CORS, mapping ошибок в HTTP.
- `internal/service`: бизнес-логика auth/categories/assistants/runs.
- `internal/repository/postgres`: PostgreSQL репозитории и миграции.
- `internal/repository/memory`: быстрый in-memory store для тестов.
- `internal/llm`: интерфейс LLM, deterministic mock и OpenAI-compatible provider.
- `internal/domain`: доменные модели, ошибки, UUID helpers.

HTTP-слой валидирует формат запроса и права через централизованный JWT middleware. Бизнес-ограничения находятся в service-слое: проверка роли admin, существование категории, обязательный system prompt, запрет запуска inactive ассистента, скрытие system prompt для обычного пользователя.

## Схема БД и индексы

Миграции лежат в `backend/migrations` и применяются автоматически при старте backend.

Основные таблицы:

- `users`: email, role, password_hash, created_at.
- `categories`: name, description.
- `assistants`: category_id FK, model, system_prompt, user_prompt_example, active, tags.
- `assistant_runs`: assistant_id, user_id, user_prompt, output, model, status, error.
- `favorite_assistants`: избранные ассистенты пользователя.
- `run_ratings`: like/dislike оценки запусков.

Индексы добавлены под основные запросы: `assistants(category_id, active)`, `assistants(active, created_at)`, lower-case индексы по `name` и `description`, GIN по `tags`, `assistant_runs(user_id, created_at)`, `assistant_runs(assistant_id, created_at)`, `assistant_runs(status, created_at)`.

Состояние сохраняется в Docker volume `postgres_data`.

## LLM provider

По умолчанию используется `LLM_PROVIDER=mock`. Мок детерминированный и не требует внешних ключей. Backend формирует LLM request из:

```json
{
  "model": "gpt-4o-mini",
  "systemPrompt": "Create a simple home recipe from the user ingredients...",
  "userPrompt": "chicken, lavash, cucumber, tomatoes, sauce",
  "assistantId": "20000000-0000-4000-8000-000000000001"
}
```

Frontend отправляет только `userPrompt`; `systemPrompt` никогда не приходит от пользователя. Обычному пользователю `systemPrompt` не отдаётся в API-ответах, потому что это внутренняя настройка ассистента и часть backend-контракта. Admin видит его для создания и редактирования.

Обработка ошибок LLM:

- prompt с `provider_error` заставляет mock вернуть ошибку;
- prompt с `empty_response` имитирует невалидный пустой ответ;
- prompt с `slow_response` проверяет timeout.

В любом provider failure запуск сначала сохраняется как `pending`, затем переводится в `failed`, а API возвращает понятную ошибку.

OpenAI-compatible provider включается так:

```bash
LLM_PROVIDER=openai
OPENAI_BASE_URL=https://api.openai.com/v1
OPENAI_API_KEY=...
```

Приложение без ключа запускается и проходит проверку на mock provider.

## Frontend

Frontend находится в `frontend`, стек: React 18, Vite, TypeScript, React Router, fetch API client.

Состояние авторизации хранится в `AuthContext` и `localStorage` как единый источник токена/роли. Это проще Redux/Zustand для текущего размера приложения и достаточно прозрачно для protected routes. Тёмная тема хранится в отдельном `ThemeContext` и `localStorage`.

Реализованные страницы:

- `/login`
- `/assistants`
- `/assistants/:id`
- `/runs/my`
- `/admin/categories/new`
- `/admin/assistants/new`
- `/admin/assistants/:id/edit`
- `/admin/runs`
- `/favorites`

Каталог синхронизирует фильтры `categoryId`, `search`, `includeInactive`, `page` с query-параметрами. На страницах с API есть loading/error/empty состояния.

## Дополнительные задания

Выполнено:

- регистрация и вход по email/паролю;
- TypeScript frontend;
- OpenAI-compatible LLM provider за env-флагом;
- streaming endpoint `/assistants/{id}/run-stream` и режим streaming на карточке ассистента;
- адаптивный мобильный и десктопный интерфейс;
- теги ассистентов;
- избранные ассистенты;
- like/dislike оценка ответа;
- тёмная тема с сохранением в `localStorage`;
- OpenAPI/Swagger контракт в `api.yaml`;
- GitHub Actions CI;
- k6 load-test сценарий `loadtest/k6-assistants.js`;
- `.golangci.yaml`, ESLint и Prettier.

## Load test

После запуска приложения:

```bash
k6 run loadtest/k6-assistants.js
```

Сценарий логинится через `/dummyLogin` и нагружает `GET /assistants` с поиском. Целевые threshold в скрипте: failed rate `<1%`, p95 `<500ms`.

## API

OpenAPI 3.0 спецификация находится в `api.yaml`. Основные обязательные endpoint реализованы:

- `POST /dummyLogin`
- `GET/POST /categories`
- `GET/POST /assistants`
- `GET/PUT /assistants/{assistantId}`
- `POST /assistants/{assistantId}/run`
- `GET /runs/my`
- `GET /admin/runs`
- `GET /_info`

Дополнительные endpoint: `/auth/register`, `/auth/login`, `/favorites`, `/assistants/{id}/favorite`, `/runs/{id}/rating`, `/assistants/{id}/run-stream`.
