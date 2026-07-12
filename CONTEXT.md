# AromaType — полный контекст проекта (handoff)

> Этот файл — точка входа для нового чата. Описывает **фактическое** состояние кода (не планы).
> Работаем с **целым проектом**, а не MVP. Акцент — бэкенд (роль: бэкенд-разработчик), фронт описан для контекста.

---

## 1. О проекте

**AromaType** — Telegram Mini App для персонального подбора парфюма.

**Пользовательский flow:**
1. Пользователь открывает Mini App из Telegram-бота
2. Проходит опрос из **6 вопросов** (gender, occasion, season, mood, intensity, families)
3. Фронт отправляет ответы на бэкенд (`POST /api/v1/survey`)
4. Бэкенд достаёт весь каталог парфюмов из PostgreSQL, отдаёт его + анкету в LLM
5. LLM возвращает текстовый профиль + 3 рекомендации (id + reason)
6. Фронт показывает карточки с названием, брендом, нотами и объяснением «почему подходит»

**Команда:** Software Project, Иннополис, команда 7. Я — Полина Яковлева, бэкенд.
GitLab-репозиторий (не GitHub).

---

## 2. Стек (фактический)

### Бэкенд
| Слой | Технология |
|------|-----------|
| Язык | Go 1.25.5 |
| HTTP-фреймворк | Gin v1.12 |
| БД-драйвер | pgx/v5 + pgxpool (НЕ GORM) |
| БД | PostgreSQL 16 |
| LLM | OpenAI-совместимый API через OpenRouter (кастомный HTTP-клиент, НЕ go-openai SDK) |
| Архитектура | DDD / чистая архитектура (domain → usecase → infrastructure / transport) |

> ⚠️ Старые брифы (`aromatype-backend-brief.md`, frontend-guide) описывают net/http + GORM + go-openai SDK + 5 вопросов. **Это устарело.** Фактический код использует Gin + pgx + кастомный LLM-клиент + DDD + 6 вопросов. Ориентируйся на код, не на брифы.

### Фронт
| Слой | Технология |
|------|-----------|
| UI | React 18 + TypeScript |
| Сборка | Vite |
| Роутинг | react-router-dom v6 |
| TMA SDK | `window.Telegram.WebApp` (скрипт из index.html, НЕ @tma.js/sdk-react) |
| API mock | `src/api/client.ts` — `USE_MOCK = false` (реальный бэк) |

---

## 3. Архитектура бэка (DDD)

```
cmd/api/main.go                          — composition root (сборка зависимостей, запуск Gin)
internal/
  config/config.go                       — загрузка env, сборка DATABASE_URL
  domain/                                 — сущности + бизнес-правила, без зависимостей
    perfume.go                            — Perfume, Gender (const'ы на русском)
    survey.go                             — SurveyInput + Validate(), Recommendation, Profile
    cart.go                               — CartItem
    user.go                               — User
    errors.go                             — доменные ошибки (ErrPerfumeNotFound и т.д.)
  usecase/                                — сервисы + порты (интерфейсы)
    ports.go                              — интерфейсы: PerfumeRepository, CartRepository,
                                            FavoriteRepository, Recommender, AuthVerifier
    recommendation_service.go             — Validate → GetAll → Recommender
    catalog_service.go                    — CRUD парфюмов
    cart_service.go, favorite_service.go  — корзина/избранное
  infrastructure/                         — реализации портов
    postgres/                             — репозитории на pgx (pool.go + *_repository.go)
    llm/client.go                         — OpenAI-совместимый клиент
    telegram/verifier.go                  — верификация initData (HMAC-SHA256)
  transport/http/                         — Gin-слой
    router.go                             — все роуты, группы, middleware
    middleware.go                         — CORS, TelegramAuth, AdminAuth
    dto.go                                — DTO (json-теги)
    mapper.go                             — domain ↔ DTO
    errors.go                             — respondError: доменная ошибка → HTTP-статус
    *_handler.go                          — хендлеры (perfume, recommendation, cart, favorite, admin, health)
```

**Принцип потока зависимостей:** `transport` и `infrastructure` зависят от `usecase` и `domain`; `domain` не зависит ни от чего. Интерфейсы (порты) объявлены в `usecase/ports.go`, реализованы в `infrastructure`. `main.go` всё связывает.

### domain/perfume.go
```go
type Gender string
const (
    GenderMale   Gender = "мужской"
    GenderFemale Gender = "женский"
    GenderUnisex Gender = "унисекс"
)
func (g Gender) IsValid() bool { ... }  // только эти 3 значения

type Perfume struct {
    ID          int
    Name, Brand, ImageURL, Description string
    Gender      Gender
    Price       int
    Accords, NotesTop, NotesMiddle, NotesBase []string
    // НЕТ полей seasons / times_of_day — убраны намеренно
}
```

### domain/survey.go (АКТУАЛЬНОЕ — 6 полей)
```go
type SurveyInput struct {
    Gender    string
    Occasion  string
    Season    string
    Mood      string
    Intensity string
    Families  []string
}
func (s SurveyInput) Validate() error {
    if s.Gender == "" || s.Occasion == "" || s.Season == "" ||
        s.Mood == "" || s.Intensity == "" || len(s.Families) == 0 {
        return ErrIncompleteSurvey
    }
    return nil
}

type Recommendation struct { Perfume Perfume; Reason string }
type Profile struct { Description string; Recommendations []Recommendation }
```

---

## 4. HTTP API (router.go)

Все роуты под префиксом `/api/v1`. CORS открыт (`*`).

| Метод | Путь | Auth | Назначение |
|-------|------|------|-----------|
| GET | `/api/v1/health` | — | healthcheck |
| GET | `/api/v1/perfumes` | — | список каталога |
| GET | `/api/v1/perfumes/:id` | — | один парфюм |
| POST | `/api/v1/survey` | — | подбор по анкете (главный эндпоинт) |
| GET | `/api/v1/cart` | Telegram | корзина |
| POST | `/api/v1/cart` | Telegram | добавить в корзину |
| POST | `/api/v1/cart/:id/increment` | Telegram | +1 |
| POST | `/api/v1/cart/:id/decrement` | Telegram | −1 |
| DELETE | `/api/v1/cart/:id` | Telegram | убрать из корзины |
| GET | `/api/v1/favorites` | Telegram | избранное |
| POST | `/api/v1/favorites` | Telegram | добавить в избранное |
| DELETE | `/api/v1/favorites/:id` | Telegram | убрать из избранного |
| POST | `/admin/perfumes` | Admin | создать парфюм |
| POST | `/admin/perfumes/bulk` | Admin | массовая загрузка (для наполнения БД) |
| GET | `/admin/perfumes` | Admin | список |
| DELETE | `/admin/perfumes/:id` | Admin | удалить |

### POST /api/v1/survey
**Request:**
```json
{
  "gender": "Женский",
  "occasion": "Романтический вечер",
  "season": "Зима",
  "mood": "Соблазнительный и чувственный",
  "intensity": "Стойкий и насыщенный",
  "families": ["Восточные и пряные", "Цветочные"]
}
```
**Response 200:**
```json
{
  "profile": "...",
  "recommendations": [
    { "perfume": { "id": 12, "name": "...", "brand": "...", ... }, "reason": "..." }
  ]
}
```
**Ошибки:** `{ "detail": "человекочитаемое сообщение" }` (фронт читает поле `detail`).

### Middleware
- **CORS** — открыт для всех (`*`), методы GET/POST/OPTIONS/PATCH/DELETE
- **TelegramAuth** — читает `X-Telegram-Init-Data`, верифицирует через `AuthVerifier`, кладёт `telegram_id` в контекст
- **AdminAuth** — проверяет `Authorization: Bearer <ADMIN_SECRET>`

### errors.go — маппинг доменных ошибок
`ErrIncompleteSurvey` → 400 «Не все поля анкеты заполнены», `ErrPerfumeNotFound` → 404, `ErrUnauthorized` → 401, остальное → 500.

---

## 5. Telegram-верификация (infrastructure/telegram/verifier.go)

Алгоритм по докам Telegram (HMAC-SHA256):
1. Из `initData` вынуть `hash`, удалить из набора
2. Остальные поля отсортировать, склеить через `\n` → `dataCheckString`
3. `secretKey = HMAC_SHA256("WebAppData", botToken)`
4. `expectedHash = HMAC_SHA256(dataCheckString, secretKey)` → сравнить с `hash`

**Dev-режим:** если `TELEGRAM_BOT_TOKEN` пустой — подпись не проверяется, возвращается фиксированный `devUserID = 1`, чтобы корзина/избранное работали локально без Telegram.

`Verify(initData) (int64, error)` — возвращает telegram_id пользователя.

---

## 6. LLM (infrastructure/llm/client.go)

OpenAI-совместимый `POST {baseURL}/chat/completions` с `response_format: json_object`.
Кастомный `http.Client` с таймаутом 30 сек. Bearer-авторизация ключом.

**Логика:** `recommendation_service` достаёт **весь** каталог (`GetAll`) и отдаёт в `Recommender.Recommend(survey, candidates)`. Клиент строит user-message с анкетой + полным каталогом, LLM возвращает `{profile, recommendations:[{id, reason}]}`. Затем `assembleProfile` матчит id обратно на парфюмы из каталога (id, которых нет в каталоге, отбрасываются).

**systemPrompt (актуальный):** учитывать пол пользователя (Gender) и ароматические семейства (Families), аккорды/ноты под настроение-повод-сезон, разнообразие брендов; profile ≤150 симв (2 предл.), reason ≤200 симв (2 предл.); ответ строго JSON.

**buildUserMessage (актуальный):**
```
Анкета пользователя:
Пол: {Gender}
Повод: {Occasion}
Сезон: {Season}
Образ: {Mood}
Интенсивность: {Intensity}
Любимые семейства: {Families через ", "}

КАТАЛОГ:
id=N | Название — Бренд | пол: ... | аккорды: ... | ноты: ...
```

---

## 7. База данных (PostgreSQL 16)

Миграция `migrations/001_init.sql` (подключается в docker-compose как init-скрипт):

```sql
perfumes(id SERIAL PK, name, brand, image_url, description, gender TEXT, price INT,
         accords TEXT[], notes_top TEXT[], notes_middle TEXT[], notes_base TEXT[])
users(id SERIAL PK, telegram_id BIGINT UNIQUE NOT NULL)
cart_items(user_id FK→users, perfume_id FK→perfumes, quantity INT DEFAULT 1 CHECK >0, PK(user_id,perfume_id))
favorites(user_id FK→users, perfume_id FK→perfumes, PK(user_id,perfume_id))
```

- Все данные в БД на **русском языке** (пол, аккорды, ноты)
- pgx нативно мапит Postgres `TEXT[]` ↔ Go `[]string`
- **Локально в БД 154 парфюма** (контейнер `aromatype-db-1`, порт 5432)
- Наполнение БД — через `POST /admin/perfumes/bulk` (массив парфюмов, Bearer ADMIN_SECRET)

---

## 8. Конфигурация (config/config.go)

Всё через env. `Load()` читает:

| Env | Дефолт | Назначение |
|-----|--------|-----------|
| `PORT` | 8080 | порт сервера |
| `DATABASE_URL` | — | если задан, берётся целиком |
| `DB_HOST` | localhost | (если нет DATABASE_URL) |
| `DB_PORT` | 5432 | |
| `DB_USER` | postgres | |
| `DB_PASSWORD` | — | |
| `DB_NAME` | aromatype | |
| `LLM_API_KEY` | — | ключ OpenRouter |
| `LLM_BASE_URL` | https://api.openai.com/v1 | (по факту OpenRouter) |
| `LLM_MODEL` | gpt-4o-mini | (по факту `openai/gpt-4o-mini`) |
| `TELEGRAM_BOT_TOKEN` | — | пусто = dev-режим без верификации |
| `ADMIN_SECRET` | — | пусто = админ-ручки отдают 503 |

**Локальный запуск:** через `.vscode/launch.json` (конфиг "Run server", F5) — env прописаны там.
**Прод:** через `.env` (в `.gitignore`), читается docker-compose.

---

## 9. Docker / деплой

### docker-compose.yml (3 сервиса)
- **db** — postgres:16-alpine, порт 5432, volume `postgres_data`, init-скрипт = миграция, healthcheck
- **server** — Go-бэк из `Dockerfile`, env из `.env`, ждёт healthy db (порт не expose наружу)
- **caddy** — из `Dockerfile.frontend`, порты 80/443/443udp, volume `caddy_data`

### Dockerfile (бэк)
Multi-stage: `golang:1.25-alpine` (build `./cmd/api`) → `alpine:latest` (бинарь + `migrations/`), EXPOSE 8080.

### Dockerfile.frontend
`node:20-alpine` (npm ci + build) → `caddy:2-alpine` (dist в `/srv` + Caddyfile).

### Caddyfile
```
aromatype.duckdns.org {
    handle /api/*   { reverse_proxy server:8080 }
    handle /admin/* { reverse_proxy server:8080 }
    handle { root * /srv; try_files {path} /index.html; file_server }
}
```

### VM университета
- IP `10.93.26.174`, DuckDNS `aromatype.duckdns.org` → этот IP
- **Первый деплой:**
  ```bash
  ssh user@10.93.26.174
  git clone <gitlab-url> aromatype && cd aromatype
  cp .env.example .env && nano .env   # заполнить LLM_API_KEY, TELEGRAM_BOT_TOKEN, ADMIN_SECRET
  docker compose up --build -d
  # наполнить БД: POST /admin/perfumes/bulk с Bearer ADMIN_SECRET
  ```
- **Обновление:** `git pull origin main && docker compose up --build -d`

### CI (.gitlab-ci.yml)
Сейчас только фронт: stage `build` на node:20-alpine (`npm ci && npm run build`, артефакт `dist/`). Бэк в CI не собирается.

---

## 10. Фронт (для контекста)

### Структура src/
```
src/
  api/
    client.ts          — fetch-обёртка, USE_MOCK=false, BASE_URL=/api/v1, таймаут 30с,
                         шлёт X-Telegram-Init-Data, читает detail/error/message из ошибок
    survey.ts          — submitSurvey(answers) → POST /survey
    mocks/survey.ts    — мок-ответ (для USE_MOCK=true)
  components/          — Loader, ProgressBar, PerfumeCard, SurveyCard
  constants/survey.ts  — STEPS[] (6 вопросов), INITIAL_ANSWERS
  hooks/useTelegram.ts — useMainButton / useBackButton / useTelegram
  pages/               — Welcome, Survey, Loading, Results
  types/api.ts         — SurveyAnswers, SurveyDraft, Perfume, Recommendation, SurveyResponse, ApiError
  types/telegram.d.ts  — типы window.Telegram.WebApp
  App.tsx, main.tsx, styles.css
```

### Поток: `/ (Welcome) → /survey → /loading → /results`

### Квиз — 6 вопросов (constants/survey.ts)
```
1. gender    — Женский / Мужской / Не важно
2. occasion  — 5 вариантов (повседневный, романтический, особое событие, спорт, деловая)
3. season    — Весна / Лето / Осень / Зима / Универсальное
4. mood      — 5 вариантов (свежий, соблазнительный, уютный, яркий, природный)
5. intensity — 4 варианта (едва уловимый … чтобы все оборачивались)
6. families  — 8 вариантов, MULTI-SELECT (цветочные, древесные, цитрусовые, восточные…)
```

`types/api.ts` соответствует контракту бэка (gender, occasion, season, mood, intensity, families: string[]).

---

## 11. Git — состояние веток

| Ветка | Назначение | Статус |
|-------|-----------|--------|
| `main` | продакшн | нужно влить feature/quiz-update |
| `feature/clean-architecture` | бэкенд DDD | закоммичена |
| `feature/connect-frontend-to-backend` | фронт ↔ бэк | закоммичена |
| `feature/quiz-update` | новый квиз (фронт) + бэк-изменения смёржены | **запушена, протестирована локально, работает** |
| `feature/quiz-backend` | бэк-изменения под новый квиз | закоммичена, смёржена в quiz-update |

### Сделано в последних сессиях
- Бэк переведён со старого квиза (`Lifestyle`) на новый: `Gender` + `Families` (multi-select).
  Затронуты 4 файла: `domain/survey.go`, `transport/http/dto.go`,
  `transport/http/recommendation_handler.go`, `infrastructure/llm/client.go`.
- Обновлены systemPrompt и buildUserMessage в LLM-клиенте.
- Фронт: новый 6-шаговый квиз с мультиселектом families закоммичен.
- `feature/quiz-backend` смёржена в `feature/quiz-update`.
- `go build ./...` проходит, `grep Lifestyle` пусто.
- Локально протестировано через браузер: квиз → loading → 3 карточки. Работает.

### Следующие шаги
1. GitLab: Merge Request `feature/quiz-update` → `main`, влить
2. VM: склонировать репо, заполнить `.env`, `docker compose up --build -d`, наполнить БД через `/admin/perfumes/bulk`

---

## 12. Важные правила работы

- **Не добавлять комментарии в код** без необходимости
- **Не трогать фронт** без явной просьбы
- Фронт и бэк — в **разных git-ветках**
- Данные в БД — на **русском** языке; константы `Gender` в Go тоже русские
- **Не добавлять** поля `seasons` / `times_of_day` — убраны намеренно
- Тестировать API в PowerShell через `curl.exe -d "@body.json"` (кириллица в `-d "..."` ломает кодировку; `body.json` и `.env` в `.gitignore`)
- После переключения веток / мёржа — **перезапускать бэкенд** (Stop + F5 в VS Code), иначе работает старый бинарь
- Ориентироваться на **фактический код**, а не на устаревшие брифы (GORM/net/http/go-openai/5 вопросов — устарело)
- README.md в репо устарел (описывает «v0», 5 вопросов, .js-файлы) — игнорировать, работаем с целым проектом
