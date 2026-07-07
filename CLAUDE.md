# AromaType — CLAUDE.md

Project context and implementation spec for AI coding assistants.

---

## Part 1 — What already exists

### Stack
- **Backend**: Go 1.25, Gin, pgx v5, PostgreSQL 16
- **Frontend**: React 18, TypeScript, Vite 5 (Telegram Mini App)
- **Infra**: Docker Compose, Caddy 2 reverse proxy

### Existing route map
```
GET  /api/v1/health                       — public
GET  /api/v1/perfumes                     — public
GET  /api/v1/perfumes/:id                 — public
POST /api/v1/survey                       — public (LLM recommendation)
GET  /api/v1/cart                         — Telegram auth (X-Telegram-Init-Data)
POST /api/v1/cart                         — Telegram auth
POST /api/v1/cart/:id/increment           — Telegram auth
POST /api/v1/cart/:id/decrement           — Telegram auth
DELETE /api/v1/cart/:id                   — Telegram auth
GET  /api/v1/favorites                    — Telegram auth
POST /api/v1/favorites                    — Telegram auth
DELETE /api/v1/favorites/:id              — Telegram auth
POST /admin/perfumes                      — Bearer token
POST /admin/perfumes/bulk                 — Bearer token
GET  /admin/perfumes                      — Bearer token
DELETE /admin/perfumes/:id                — Bearer token
```

### Existing layer structure (dependency direction: inward)
```
transport/http  →  usecase  →  domain
                ↓
          infrastructure (postgres, llm, telegram)
```

### Key facts about the current codebase
- All errors to the client are `{ "detail": "..." }` — match this in all new code.
- Cart and favourites repos accept `telegramID int64` and resolve to `users.id`
  internally via `upsertUser` (INSERT ... ON CONFLICT DO UPDATE).
- `users` table: `id SERIAL PK`, `telegram_id BIGINT UNIQUE NOT NULL`.
- `telegram.Verifier` verifies **Mini App initData** (HMAC-SHA256 with "WebAppData" key).
  The Login Widget uses a different algorithm — do NOT reuse this verifier.
- Config is loaded from env in `internal/config/config.go` via `Load()`.
- All middleware uses Gin's `gin.HandlerFunc` — never `net/http.Handler`.
- The DB pool and config are the only global state; everything else is injected.
- Do NOT use ORMs or `lib/pq`. Use `pgx/v5` only — same as existing code.

---

## Part 2 — What to build (web marketplace backend)

### Context
AromaType is growing a web marketplace alongside the Telegram Mini App.
The TMA is the AI parfumer (survey → recommendations).
The web site is the shop (browse catalogue, cart, favourites, purchase).
Auth on the web is **Telegram-only** — no email/password.
Both frontends share the same backend and the same user data.

### What NOT to do
- Do not touch any existing handlers, middleware, usecases, or repositories.
- Do not add email or password auth.
- Do not add a Telegram account linking endpoint (users are always Telegram users).
- Do not add a payment provider implementation yet — leave a stub interface.

---

## Step 0 — Pre-read audit

Before writing any code, read these files and confirm you understand them:
- `backend/internal/transport/http/router.go`
- `backend/internal/transport/http/middleware.go`
- `backend/internal/usecase/ports.go`
- `backend/internal/config/config.go`
- `backend/cmd/api/main.go`
- `backend/internal/infrastructure/postgres/user_repository.go`
- `backend/internal/infrastructure/postgres/cart_repository.go`
- `docker-compose.yml`
- `prod-compose.yml`

---

## Step 1 — Migrations

### 1.1 Mount migrations directory (not just 001_init.sql)

In **both** `docker-compose.yml` and `prod-compose.yml`, replace the `db` service volume line:
```yaml
# Remove this:
- ./backend/migrations/001_init.sql:/docker-entrypoint-initdb.d/001_init.sql

# Replace with this:
- ./backend/migrations:/docker-entrypoint-initdb.d
```
Postgres runs all `.sql` files in `docker-entrypoint-initdb.d/` alphabetically on first start.

### 1.2 Create `backend/migrations/002_orders.sql`

```sql
CREATE TABLE IF NOT EXISTS orders (
    id           SERIAL PRIMARY KEY,
    user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    perfume_id   INTEGER REFERENCES perfumes(id) ON DELETE SET NULL,
    status       TEXT NOT NULL DEFAULT 'pending',
                 -- pending | paid | failed | refunded
    amount_cents INTEGER NOT NULL,
    currency     TEXT NOT NULL DEFAULT 'RUB',
    provider     TEXT,
                 -- 'stripe' | 'yookassa' — NULL until payment provider is chosen
    provider_ref TEXT UNIQUE,
                 -- payment intent or order ID from the provider
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS orders_user_id_idx ON orders(user_id);
CREATE INDEX IF NOT EXISTS orders_status_idx  ON orders(status);
```

---

## Step 2 — Config

In `backend/internal/config/config.go`:

Add two fields to the `Config` struct:
```go
JWTSecret  string  // required — fatal at startup if empty
WebOrigin  string  // optional — warn at startup if empty
```

In `Load()`:
```go
JWTSecret: os.Getenv("JWT_SECRET"),
WebOrigin: os.Getenv("WEB_ORIGIN"),
```

After building `cfg` in `Load()`, add validation:
```go
if cfg.JWTSecret == "" {
    log.Fatal("JWT_SECRET не задан")
}
if cfg.WebOrigin == "" {
    log.Println("WARNING: WEB_ORIGIN не задан, CORS будет разрешён только для localhost")
}
```

In `.env.example`, add:
```
# Web marketplace
JWT_SECRET=<random 32+ char string>   # generate: openssl rand -hex 32
WEB_ORIGIN=                           # https://yoursite.com (leave empty for local dev)
```

---

## Step 3 — Telegram Login Widget verifier

Create `backend/internal/infrastructure/telegram/web_verifier.go`.

The Login Widget hash algorithm is different from initData:
- `secret_key = SHA-256(bot_token)` as raw bytes (NOT HMAC — raw SHA-256)
- `data_check_string` = fields sorted alphabetically, joined as `key=value\n`, **excluding** the `hash` field
- expected hash = `hex(HMAC-SHA256(data_check_string, secret_key))`

```go
package telegram

import (
    "crypto/hmac"
    "crypto/sha256"
    "encoding/hex"
    "fmt"
    "sort"
    "strings"
    "time"
)

// WebAuthData holds the fields sent by the Telegram Login Widget.
type WebAuthData struct {
    ID        int64
    FirstName string
    LastName  string
    Username  string
    PhotoURL  string
    AuthDate  int64
}

// VerifyWebLogin verifies Telegram Login Widget data.
// fields is the raw map received from the client (all string values as sent by Telegram).
// Returns parsed WebAuthData on success, error if signature is invalid or data is stale (> 24h).
func VerifyWebLogin(fields map[string]string, botToken string) (WebAuthData, error) {
    hash, ok := fields["hash"]
    if !ok {
        return WebAuthData{}, fmt.Errorf("hash отсутствует")
    }

    // Build data_check_string: sorted key=value pairs, excluding hash
    keys := make([]string, 0, len(fields)-1)
    for k := range fields {
        if k != "hash" {
            keys = append(keys, k)
        }
    }
    sort.Strings(keys)

    parts := make([]string, 0, len(keys))
    for _, k := range keys {
        parts = append(parts, k+"="+fields[k])
    }
    dataCheckString := strings.Join(parts, "\n")

    // secret_key = SHA-256(bot_token) as raw bytes
    h := sha256.New()
    h.Write([]byte(botToken))
    secretKey := h.Sum(nil)

    // expected = HMAC-SHA256(data_check_string, secret_key)
    mac := hmac.New(sha256.New, secretKey)
    mac.Write([]byte(dataCheckString))
    expected := hex.EncodeToString(mac.Sum(nil))

    if !hmac.Equal([]byte(expected), []byte(hash)) {
        return WebAuthData{}, fmt.Errorf("неверная подпись")
    }

    // Check freshness — reject data older than 24 hours
    var authDate int64
    fmt.Sscan(fields["auth_date"], &authDate)
    if time.Now().Unix()-authDate > 86400 {
        return WebAuthData{}, fmt.Errorf("данные устарели")
    }

    var data WebAuthData
    fmt.Sscan(fields["id"], &data.ID)
    data.FirstName = fields["first_name"]
    data.LastName = fields["last_name"]
    data.Username = fields["username"]
    data.PhotoURL = fields["photo_url"]
    data.AuthDate = authDate
    return data, nil
}
```

---

## Step 4 — JWT service

Create `backend/internal/infrastructure/auth/jwt.go`.

```go
package auth

import (
    "fmt"
    "time"

    "github.com/golang-jwt/jwt/v5"
)

type Service struct {
    secret []byte
}

func NewService(secret string) *Service {
    return &Service{secret: []byte(secret)}
}

// Issue generates a signed JWT for the given Telegram user ID.
// Claims: sub = telegramID (as string), exp = 24h from now.
func (s *Service) Issue(telegramID int64) (string, error) {
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
        "sub": fmt.Sprintf("%d", telegramID),
        "exp": time.Now().Add(24 * time.Hour).Unix(),
        "iat": time.Now().Unix(),
    })
    return token.SignedString(s.secret)
}

// Verify validates a JWT and returns the telegramID encoded in "sub".
func (s *Service) Verify(tokenStr string) (int64, error) {
    token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
        if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("неожиданный алгоритм подписи")
        }
        return s.secret, nil
    }, jwt.WithExpirationRequired())
    if err != nil {
        return 0, err
    }
    claims, ok := token.Claims.(jwt.MapClaims)
    if !ok {
        return 0, fmt.Errorf("неверный формат claims")
    }
    sub, ok := claims["sub"].(string)
    if !ok {
        return 0, fmt.Errorf("sub отсутствует")
    }
    var id int64
    fmt.Sscan(sub, &id)
    if id == 0 {
        return 0, fmt.Errorf("неверный telegram_id в токене")
    }
    return id, nil
}
```

Add dependency: `go get github.com/golang-jwt/jwt/v5`

---

## Step 5 — Order domain + repository

### 5.1 Create `backend/internal/domain/order.go`

```go
package domain

import "time"

type OrderStatus string

const (
    OrderStatusPending  OrderStatus = "pending"
    OrderStatusPaid     OrderStatus = "paid"
    OrderStatusFailed   OrderStatus = "failed"
    OrderStatusRefunded OrderStatus = "refunded"
)

type Order struct {
    ID          int
    UserID      int
    PerfumeID   int
    Status      OrderStatus
    AmountCents int
    Currency    string
    Provider    string
    ProviderRef string
    CreatedAt   time.Time
    UpdatedAt   time.Time
}
```

Add to `backend/internal/domain/errors.go`:
```go
ErrOrderNotFound = errors.New("order not found")
```

### 5.2 Add `OrderRepository` interface to `backend/internal/usecase/ports.go`

```go
type OrderRepository interface {
    Create(ctx context.Context, telegramID int64, perfumeID, amountCents int, currency string) (domain.Order, error)
    GetByID(ctx context.Context, id int) (domain.Order, error)
    UpdateStatus(ctx context.Context, id int, status domain.OrderStatus, providerRef string) error
}

// PaymentProvider is a stub interface — implement when provider is chosen.
type PaymentProvider interface {
    // CreatePayment returns a client token/redirect URL and a provider reference ID.
    CreatePayment(ctx context.Context, amountCents int64, currency, description string) (clientToken string, providerRef string, err error)
}
```

### 5.3 Create `backend/internal/infrastructure/postgres/order_repository.go`

```go
package postgres

import (
    "context"
    "fmt"

    "github.com/jackc/pgx/v5/pgxpool"

    "aromatype/internal/domain"
)

type OrderRepository struct {
    pool *pgxpool.Pool
}

func NewOrderRepository(pool *pgxpool.Pool) *OrderRepository {
    return &OrderRepository{pool: pool}
}

// Create resolves telegramID → users.id (upsert), then inserts the order.
func (r *OrderRepository) Create(ctx context.Context, telegramID int64, perfumeID, amountCents int, currency string) (domain.Order, error) {
    userID, err := upsertUser(ctx, r.pool, telegramID)
    if err != nil {
        return domain.Order{}, err
    }
    var o domain.Order
    err = r.pool.QueryRow(ctx, `
        INSERT INTO orders (user_id, perfume_id, amount_cents, currency)
        VALUES ($1, $2, $3, $4)
        RETURNING id, user_id, perfume_id, status, amount_cents, currency, created_at, updated_at`,
        userID, perfumeID, amountCents, currency,
    ).Scan(&o.ID, &o.UserID, &o.PerfumeID, &o.Status, &o.AmountCents, &o.Currency, &o.CreatedAt, &o.UpdatedAt)
    if err != nil {
        return domain.Order{}, fmt.Errorf("Create order: %w", err)
    }
    return o, nil
}

func (r *OrderRepository) GetByID(ctx context.Context, id int) (domain.Order, error) {
    var o domain.Order
    err := r.pool.QueryRow(ctx, `
        SELECT id, user_id, perfume_id, status, amount_cents, currency, provider, provider_ref, created_at, updated_at
        FROM orders WHERE id = $1`, id,
    ).Scan(&o.ID, &o.UserID, &o.PerfumeID, &o.Status, &o.AmountCents, &o.Currency, &o.Provider, &o.ProviderRef, &o.CreatedAt, &o.UpdatedAt)
    if err != nil {
        return domain.Order{}, fmt.Errorf("GetByID order: %w", err)
    }
    return o, nil
}

func (r *OrderRepository) UpdateStatus(ctx context.Context, id int, status domain.OrderStatus, providerRef string) error {
    _, err := r.pool.Exec(ctx, `
        UPDATE orders SET status=$1, provider_ref=$2, updated_at=NOW() WHERE id=$3`,
        string(status), providerRef, id,
    )
    return err
}
```

---

## Step 6 — Order usecase

Create `backend/internal/usecase/order_service.go`.

```go
package usecase

import (
    "context"

    "aromatype/internal/domain"
)

type OrderService struct {
    orders  OrderRepository
    payment PaymentProvider // may be nil until provider is wired
}

func NewOrderService(orders OrderRepository, payment PaymentProvider) *OrderService {
    return &OrderService{orders: orders, payment: payment}
}

// CreateOrder inserts a pending order.
// Payment is intentionally NOT called here until a provider is wired.
func (s *OrderService) CreateOrder(ctx context.Context, telegramID int64, perfumeID, amountCents int, currency string) (domain.Order, error) {
    if amountCents <= 0 {
        return domain.Order{}, domain.ErrIncompleteSurvey // reuse for "bad input"
    }
    return s.orders.Create(ctx, telegramID, perfumeID, amountCents, currency)
}
```

---

## Step 7 — JWT middleware

Create `backend/internal/transport/http/web_middleware.go`.

```go
package http

import (
    "net/http"
    "strings"

    "github.com/gin-gonic/gin"

    "aromatype/internal/infrastructure/auth"
)

const ctxWebTelegramID = "web_telegram_id"

// RequireWebAuth validates the JWT in "Authorization: Bearer <token>".
// On success, sets web_telegram_id (int64) in the Gin context.
func RequireWebAuth(jwtSvc *auth.Service) gin.HandlerFunc {
    return func(c *gin.Context) {
        header := c.GetHeader("Authorization")
        if !strings.HasPrefix(header, "Bearer ") {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"detail": "Не авторизован"})
            return
        }
        token := strings.TrimPrefix(header, "Bearer ")
        telegramID, err := jwtSvc.Verify(token)
        if err != nil {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"detail": "Не авторизован"})
            return
        }
        c.Set(ctxWebTelegramID, telegramID)
        c.Next()
    }
}

func webTelegramID(c *gin.Context) int64 {
    v, _ := c.Get(ctxWebTelegramID)
    id, _ := v.(int64)
    return id
}
```

---

## Step 8 — Web auth handler

Create `backend/internal/transport/http/web_auth_handler.go`.

```go
package http

// WebAuthHandler handles Telegram Login Widget auth for the web frontend.
type WebAuthHandler struct {
    botToken string
    jwt      *auth.Service  // from infrastructure/auth
}

func NewWebAuthHandler(botToken string, jwt *auth.Service) *WebAuthHandler {
    return &WebAuthHandler{botToken: botToken, jwt: jwt}
}
```

**POST /api/web/auth/telegram** (public — no auth)

Request body (all fields as strings, exactly as sent by the Telegram Login Widget):
```json
{
  "id": "123456789",
  "first_name": "Matvey",
  "auth_date": "1718648400",
  "hash": "abc123..."
}
```
All values are strings because the Login Widget sends them as URL query parameters.

Handler logic:
1. Bind JSON into `map[string]string`
2. Call `telegram.VerifyWebLogin(fields, h.botToken)` — return 401 on error
3. Call `h.jwt.Issue(webAuthData.ID)` — return 500 on error
4. Return `{ "token": <jwt>, "telegram_id": <id> }`

---

## Step 9 — Order handler

Create `backend/internal/transport/http/order_handler.go`.

```go
type OrderHandler struct {
    orders *usecase.OrderService
}

func NewOrderHandler(orders *usecase.OrderService) *OrderHandler {
    return &OrderHandler{orders: orders}
}
```

**POST /api/web/orders** (protected — RequireWebAuth)

Request body:
```json
{ "perfume_id": 12, "amount_cents": 9900, "currency": "RUB" }
```

Handler logic:
1. Extract `telegramID` from context via `webTelegramID(c)`
2. Bind and validate JSON body (`amount_cents` > 0, `currency` non-empty)
3. Call `h.orders.CreateOrder(ctx, telegramID, req.PerfumeID, req.AmountCents, req.Currency)`
4. Return `{ "order_id": <id>, "status": "pending" }`

**POST /api/web/payments/webhook** (public — provider calls this)

Handler logic:
1. Read raw body (do not decode yet)
2. Log: `"webhook received, provider: <provider header>, body length: N"`
3. Return 200 `{ "ok": true }`
(Full implementation added when payment provider is chosen)

---

## Step 10 — Update CORS middleware

In `backend/internal/transport/http/middleware.go`, update `CORS()` to read `WEB_ORIGIN`:

```go
func CORS(webOrigin string) gin.HandlerFunc {
    return func(c *gin.Context) {
        origin := c.Request.Header.Get("Origin")
        allowed := "http://localhost:3000"
        if webOrigin != "" && origin == webOrigin {
            allowed = webOrigin
        } else if origin == "http://localhost:3000" || origin == "http://localhost:5173" {
            allowed = origin
        }
        c.Header("Access-Control-Allow-Origin", allowed)
        c.Header("Access-Control-Allow-Methods", "GET, POST, DELETE, PATCH, OPTIONS")
        c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Telegram-Init-Data")
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }
        c.Next()
    }
}
```

`CORS` now takes a `webOrigin string` argument. Update every call site (`NewRouter`) to pass it.

---

## Step 11 — Update router

In `backend/internal/transport/http/router.go`:

Add new handler fields to `Handlers`:
```go
WebAuth  *WebAuthHandler
Order    *OrderHandler
JWTSvc   *auth.Service
WebOrigin string
```

In `NewRouter`, change `r.Use(CORS())` to `r.Use(CORS(h.WebOrigin))`.

Register new routes:
```go
web := r.Group("/api/web")
{
    web.POST("/auth/telegram", h.WebAuth.Login)
    web.POST("/payments/webhook", h.Order.Webhook)

    protected := web.Group("")
    protected.Use(RequireWebAuth(h.JWTSvc))
    {
        // Cart — same usecase as TMA, different auth
        protected.GET("/cart",                h.Cart.Get)         // reuse existing handler
        protected.POST("/cart",               h.Cart.Add)
        protected.POST("/cart/:id/increment", h.Cart.Increment)
        protected.POST("/cart/:id/decrement", h.Cart.Decrement)
        protected.DELETE("/cart/:id",         h.Cart.Remove)

        // Favourites — same usecase as TMA, different auth
        protected.GET("/favorites",           h.Favorite.Get)     // reuse existing handler
        protected.POST("/favorites",          h.Favorite.Add)
        protected.DELETE("/favorites/:id",    h.Favorite.Remove)

        // Orders
        protected.POST("/orders",             h.Order.CreateOrder)
    }
}
```

Note: the existing cart/favourite handlers read `telegramID` from context using
`telegramID(c *gin.Context) int64` which reads `ctx["telegram_id"]`.
The web middleware sets `ctx["web_telegram_id"]`.
These are DIFFERENT keys — the existing handlers will return 0 for web requests.

To fix this without touching existing handlers: update the existing `telegramID(c)`
helper to fall back to `web_telegram_id` if `telegram_id` is absent:
```go
func telegramID(c *gin.Context) int64 {
    if v, ok := c.Get(ctxTelegramID); ok {
        if id, ok := v.(int64); ok && id != 0 {
            return id
        }
    }
    if v, ok := c.Get(ctxWebTelegramID); ok {
        if id, ok := v.(int64); ok {
            return id
        }
    }
    return 0
}
```

---

## Step 12 — Update main.go

Add to `Config` loading and service wiring:

```go
// New infrastructure
jwtSvc  := auth.NewService(cfg.JWTSecret)
orderRepo := postgres.NewOrderRepository(pool)

// New usecases
orderService := usecase.NewOrderService(orderRepo, nil) // nil = no payment provider yet

// New handlers
webAuthHandler := transport.NewWebAuthHandler(cfg.TelegramBotToken, jwtSvc)
orderHandler   := transport.NewOrderHandler(orderService)
```

Update `transport.Handlers{}` to include:
```go
WebAuth:   webAuthHandler,
Order:     orderHandler,
JWTSvc:    jwtSvc,
WebOrigin: cfg.WebOrigin,
```

---

## Step 13 — Smoke tests

Create `backend/internal/transport/http/web_auth_handler_test.go`.

Use `net/http/httptest` and `github.com/gin-gonic/gin` test mode.

Cover (in order of importance):
1. `POST /api/web/auth/telegram` — valid Telegram widget data → 200 + token
2. `POST /api/web/auth/telegram` — tampered hash → 401
3. `POST /api/web/auth/telegram` — stale `auth_date` (> 24h ago) → 401
4. Protected route with valid JWT → 200, `web_telegram_id` set in context
5. Protected route with no token → 401
6. Protected route with expired token → 401

For test 1, generate a valid test payload using the same algorithm as the verifier.

---

## Rules

- No ORMs. Use `pgx/v5` only.
- No global state except pool + config initialised in `main.go`.
- All responses: `Content-Type: application/json`.
- All errors: `{ "detail": "human readable message" }`.
- Never expose internal errors or stack traces to the client. Log them server-side.
- Do not touch existing handlers, usecases, or repositories.
- Do not add email/password auth.
- Payment provider: `PaymentProvider` interface is the only placeholder — do not
  import Stripe or YooKassa packages.

---

## Part 3 — Assignment 4: Quality Requirements, Integration Tests & CI

### Goals

1. Define three measurable quality requirements (ISO/IEC 25010) covering latency,
   availability, and security.
2. Write automated integration tests that hit real HTTP endpoints backed by a real
   Postgres database — no mocks.
3. Add latency QRTs (Quality Requirement Tests) that fail the test run when p95
   response time exceeds the threshold.
4. Wire everything into CI so every PR to the default branch must pass all tests
   before merge.
5. Publish `docs/quality-requirements.md`, `docs/quality-requirement-tests.md`,
   and `docs/testing.md` as maintained project assets.

### Critical security constraints (always in effect)

- **Never hard-code credentials, IPs, or tokens** in source files.
- The server IP (`APP_HOST`) lives only in `.env`, never in source.
- Do not commit `.env` — only `.env.example`.
- CI secrets are injected via environment variables, not written to files.

---

## Step 14 — Quality requirements document

Create `docs/quality-requirements.md`.

Define exactly three quality requirements, each using a different ISO/IEC 25010
sub-characteristic. Use this template for each:

```
### QR-01 — <title>
- **ID**: QR-01
- **Sub-characteristic**: Performance efficiency / Time behaviour
- **Scenario**: <stimulus> → <response measure>
- **Threshold**: <measurable value>
- **Rationale**: <why this matters for AromaType>
- **Linked QRT**: [QRT-01](../docs/quality-requirement-tests.md#qrt-01)
```

Use these three requirements verbatim:

**QR-01 — API Response Time**
- Sub-characteristic: Performance efficiency / Time behaviour
- Scenario: A single HTTP request to any public or authenticated endpoint under
  no-load conditions must complete in ≤ 200 ms p95 as measured by the integration
  test suite running against a local test database.
- Rationale: Telegram Mini App users abandon interactions that feel slow; 200 ms
  is the threshold below which latency is imperceptible.

**QR-02 — Health Endpoint Availability**
- Sub-characteristic: Reliability / Availability
- Scenario: `GET /api/v1/health` must return HTTP 200 within 1 s whenever the
  database connection pool has at least one available connection. CI must assert
  this after every build.
- Rationale: Caddy uses the health endpoint for routing; a broken health check
  takes down the entire site silently.

**QR-03 — Authentication Enforcement**
- Sub-characteristic: Security / Confidentiality
- Scenario: Any request to a protected web route (`/api/web/cart`, `/api/web/orders`,
  `/api/web/favorites`) without a valid JWT must receive exactly HTTP 401 with body
  `{"detail":"Не авторизован"}` — no resource data in the response.
- Rationale: Cart and order data is personal; unauthenticated reads are a privacy
  violation regardless of whether data exists for that user.

---

## Step 15 — Test infrastructure

Create `backend/integration/main_test.go`.

### 15.1 Database setup

Read `TEST_DATABASE_URL` from the environment. If empty, skip all integration tests
with `t.Skip("TEST_DATABASE_URL not set")` rather than failing.

Apply migrations programmatically in `TestMain`:
```go
func TestMain(m *testing.M) {
    dsn := os.Getenv("TEST_DATABASE_URL")
    if dsn == "" {
        fmt.Println("TEST_DATABASE_URL not set — skipping integration tests")
        os.Exit(0)
    }
    pool, err := pgxpool.New(context.Background(), dsn)
    if err != nil {
        log.Fatalf("pool: %v", err)
    }
    applyMigrations(pool)   // runs 001_init.sql and 002_orders.sql in order
    srv = startTestServer(pool)
    code := m.Run()
    pool.Close()
    os.Exit(code)
}
```

`applyMigrations` reads every `.sql` file from `../../migrations/` in alphabetical
order and executes them with `IF NOT EXISTS` guards — safe to run repeatedly.

### 15.2 Shared test server

`startTestServer(pool)` wires all real handlers (same as `main.go`) and wraps them
in `httptest.NewServer`. Store the result in a package-level `*httptest.Server`.

Required env vars for the test server (read in `TestMain`):
- `JWT_SECRET` — used by `auth.NewService`; default to `"test-secret-32-chars-xxxxxxxxxxxxxxx"` if empty
- `TELEGRAM_BOT_TOKEN` — used by `telegram.VerifyWebLogin`; default to `"0:test"` if empty
- `ADMIN_TOKEN` — used by admin middleware; default to `"test-admin-token"` if empty

### 15.3 Fixture helpers

```go
// seedPerfume inserts a perfume and returns its ID.
func seedPerfume(t *testing.T, pool *pgxpool.Pool) int { ... }

// validJWT returns a signed token for the given telegramID.
func validJWT(telegramID int64) string { ... }

// expiredJWT returns a token signed 48h ago.
func expiredJWT(telegramID int64) string { ... }

// validWidgetFields returns a correctly HMAC-signed Login Widget payload.
// Uses the same algorithm as telegram.VerifyWebLogin.
func validWidgetFields(telegramID int64, botToken string) map[string]string { ... }
```

---

## Step 16 — Integration tests

Create one file per domain in `backend/integration/`:

### 16.1 `health_test.go`
- `TestHealth` — GET /api/v1/health → 200

### 16.2 `perfumes_test.go`
- `TestListPerfumes` — GET /api/v1/perfumes → 200, JSON array, `total` field present
- `TestGetPerfume` — seed one perfume, GET /api/v1/perfumes/:id → 200, correct name
- `TestGetPerfume_NotFound` — GET /api/v1/perfumes/99999 → 404, `{"detail":...}`

### 16.3 `web_auth_test.go`
- `TestWebAuth_Valid` — POST /api/web/auth/telegram with `validWidgetFields` → 200, `token` non-empty
- `TestWebAuth_TamperedHash` — same payload with `hash` changed → 401
- `TestWebAuth_StaleDate` — `auth_date` = `time.Now().Unix() - 90000` → 401
- `TestWebAuth_MissingHash` — payload without `hash` field → 401

### 16.4 `web_cart_test.go`
- `TestWebCart_NoToken` — GET /api/web/cart, no Authorization header → 401
- `TestWebCart_InvalidToken` — Authorization: Bearer garbage → 401
- `TestWebCart_ValidToken` — Authorization: Bearer `validJWT(12345)` → 200, body is JSON
- `TestWebCart_AddAndGet` — POST /api/web/cart + GET /api/web/cart → item appears in list

### 16.5 `web_orders_test.go`
- `TestCreateOrder_Valid` — POST /api/web/orders with valid JWT and seeded perfume → 200,
  `status == "pending"`, `order_id > 0`
- `TestCreateOrder_ZeroAmount` — `amount_cents: 0` → 4xx
- `TestCreateOrder_NoAuth` — no JWT → 401

### 16.6 `web_favorites_test.go`
- `TestFavorites_NoAuth` — GET /api/web/favorites, no token → 401
- `TestFavorites_AddRemoveRoundtrip` — POST + GET + DELETE + GET → consistent state

### 16.7 `admin_test.go`
- `TestAdminCreatePerfume_Valid` — POST /admin/perfumes with valid Bearer → 201
- `TestAdminCreatePerfume_NoAuth` — no Bearer → 401

---

## Step 17 — Latency QRTs

Create `backend/integration/latency_test.go`.

These are the automated QRTs for QR-01.  Each test sends N=50 sequential requests,
measures wall-clock duration per request, sorts them, reads p95, and fails if it
exceeds the threshold.

```go
const (
    latencyN         = 50
    latencyThreshold = 200 * time.Millisecond
)

func measureP95(t *testing.T, method, path, token string) time.Duration {
    t.Helper()
    client := &http.Client{Timeout: 5 * time.Second}
    latencies := make([]time.Duration, latencyN)
    for i := range latencies {
        req, _ := http.NewRequest(method, srv.URL+path, nil)
        if token != "" {
            req.Header.Set("Authorization", "Bearer "+token)
        }
        start := time.Now()
        resp, err := client.Do(req)
        latencies[i] = time.Since(start)
        if err != nil {
            t.Fatalf("request %d failed: %v", i, err)
        }
        resp.Body.Close()
    }
    sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
    return latencies[int(float64(latencyN)*0.95)]
}

func TestLatency_Health(t *testing.T) {
    if p95 := measureP95(t, "GET", "/api/v1/health", ""); p95 > latencyThreshold {
        t.Errorf("QR-01: GET /api/v1/health p95=%v exceeds %v", p95, latencyThreshold)
    }
}

func TestLatency_ListPerfumes(t *testing.T) {
    if p95 := measureP95(t, "GET", "/api/v1/perfumes", ""); p95 > latencyThreshold {
        t.Errorf("QR-01: GET /api/v1/perfumes p95=%v exceeds %v", p95, latencyThreshold)
    }
}

func TestLatency_WebCart_Authenticated(t *testing.T) {
    token := validJWT(99001)
    if p95 := measureP95(t, "GET", "/api/web/cart", token); p95 > latencyThreshold {
        t.Errorf("QR-01: GET /api/web/cart p95=%v exceeds %v", p95, latencyThreshold)
    }
}
```

---

## Step 18 — Testing documentation

Create `docs/testing.md`.

Include:
1. **Strategy** — two layers: unit/smoke tests in `internal/transport/http/` (no DB),
   integration tests in `backend/integration/` (real Postgres).
2. **How to run locally**:
   ```
   # Unit tests (no DB required)
   cd backend && go test ./internal/...

   # Integration tests (requires TEST_DATABASE_URL)
   TEST_DATABASE_URL=postgres://... go test ./integration/... -v -timeout 120s
   ```
3. **Critical modules and coverage targets**:
   | Module | Target |
   |---|---|
   | `internal/transport/http` | ≥ 30% |
   | `internal/infrastructure/auth` | ≥ 30% |
   | `internal/infrastructure/telegram` | ≥ 30% |
   | `internal/usecase` | ≥ 30% |
4. **QRT links** — link to `docs/quality-requirement-tests.md` for QR-01/02/03
   automated evidence.

---

## Step 19 — Quality requirement tests document

Create `docs/quality-requirement-tests.md`.

For each QRT, use this template:

```
### QRT-01 — API Response Time (p95 ≤ 200 ms)
- **Linked QR**: [QR-01](quality-requirements.md#qr-01)
- **Type**: Automated integration test
- **File**: [backend/integration/latency_test.go](../backend/integration/latency_test.go)
- **Test functions**: `TestLatency_Health`, `TestLatency_ListPerfumes`, `TestLatency_WebCart_Authenticated`
- **Evidence**: CI run log showing all three tests pass within threshold
- **How to run**: `TEST_DATABASE_URL=<dsn> go test ./integration/... -run TestLatency -v`

### QRT-02 — Health Endpoint Returns 200
- **Linked QR**: [QR-02](quality-requirements.md#qr-02)
- **Type**: Automated integration test
- **File**: [backend/integration/health_test.go](../backend/integration/health_test.go)
- **Test function**: `TestHealth`
- **Evidence**: CI run log — test passes whenever DB is reachable

### QRT-03 — Protected Routes Reject Unauthenticated Requests
- **Linked QR**: [QR-03](quality-requirements.md#qr-03)
- **Type**: Automated integration test
- **Files**: [backend/integration/web_cart_test.go](../backend/integration/web_cart_test.go),
            [backend/integration/web_orders_test.go](../backend/integration/web_orders_test.go),
            [backend/integration/web_favorites_test.go](../backend/integration/web_favorites_test.go)
- **Test functions**: `TestWebCart_NoToken`, `TestCreateOrder_NoAuth`, `TestFavorites_NoAuth`
- **Evidence**: All three return exactly HTTP 401 with `{"detail":"Не авторизован"}`
```

---

## Step 20 — CI configuration

Create or update `.github/workflows/ci.yml` (or the project's existing CI file).

The CI pipeline must have two jobs:

### Job: `unit-tests`
```yaml
unit-tests:
  runs-on: ubuntu-latest
  steps:
    - uses: actions/checkout@v4
    - uses: actions/setup-go@v5
      with: { go-version: '1.25' }
    - run: go test ./internal/... -v -coverprofile=coverage.out
      working-directory: backend
    - run: go tool cover -func=coverage.out
      working-directory: backend
```

### Job: `integration-tests`
```yaml
integration-tests:
  runs-on: ubuntu-latest
  services:
    postgres:
      image: postgres:16
      env:
        POSTGRES_DB: aromatype_test
        POSTGRES_USER: app
        POSTGRES_PASSWORD: testpass
      options: >-
        --health-cmd pg_isready
        --health-interval 5s
        --health-timeout 5s
        --health-retries 5
      ports:
        - 5432:5432
  steps:
    - uses: actions/checkout@v4
    - uses: actions/setup-go@v5
      with: { go-version: '1.25' }
    - name: Run integration tests
      working-directory: backend
      env:
        TEST_DATABASE_URL: postgres://app:testpass@localhost:5432/aromatype_test
        JWT_SECRET: ${{ secrets.JWT_SECRET_TEST }}
        TELEGRAM_BOT_TOKEN: ${{ secrets.TELEGRAM_BOT_TOKEN_TEST }}
        ADMIN_TOKEN: ${{ secrets.ADMIN_TOKEN_TEST }}
      run: go test ./integration/... -v -timeout 120s
```

**Never put actual secret values in the workflow YAML.** All secrets must be in
GitHub repository secrets, referenced only as `${{ secrets.NAME }}`.

If `JWT_SECRET_TEST`, `TELEGRAM_BOT_TOKEN_TEST`, or `ADMIN_TOKEN_TEST` are not set
in CI, the test infrastructure falls back to safe defaults (see Step 15.2) — the
tests still run but use deterministic test values.

---

## Part 3 Rules

- Integration tests live in `backend/integration/` — separate from unit/smoke tests.
- Never mock the database in integration tests.
- Latency thresholds (200 ms) are wall-clock p95, not mean. Do not lower them in CI
  just to make tests pass — fix the slow code instead.
- All three QRTs must remain passing. Do not comment them out or skip them.
- `docs/quality-requirements.md`, `docs/quality-requirement-tests.md`, and
  `docs/testing.md` are maintained project assets — update them if behaviour changes.

---

## Part 4 — Assignment 5: Architecture Documentation, ADRs, Development Process & MVP v2

### Goals

1. Deliver a dynamic view (sequence diagram) for the survey → recommendation flow.
2. Add at least two more ADRs (total ≥ 3) and link them to quality requirements.
3. Document the team's development process and git workflow in `docs/development-process.md`.
4. Keep all Assignment 4 CI, testing, and QRT gates passing.
5. Ship MVP v2: the next customer-facing increment with at least one customer-feedback improvement.
6. Publish a hosted documentation site and link it from README.

### What already exists (do not recreate)

- `docs/architecture/README.md` — has Static View and Deployment View sections
- `docs/architecture/static-view/component-diagram.puml` + `.svg`
- `docs/architecture/deployment-view/deployment-diagram.puml` + `.svg`
- `docs/architecture/adr/0002-telegram-auth.md`
- `docs/architecture/dynamic-view/recommend-flow.puml` + `.svg` ✅ (created in Part 4 setup)
- Dynamic View section in `docs/architecture/README.md` ✅ (created in Part 4 setup)

### Critical constraints

- Never hard-code credentials, IPs, or tokens.
- Do not lower or skip any Assignment 4 QRT thresholds.
- All new docs live under `docs/` and are maintained assets — not one-time evidence.

---

## Step 21 — Additional ADRs

Create at least two more ADRs in `docs/architecture/adr/`.

File naming: `NNNN-short-title.md` (e.g. `0003-llm-provider.md`, `0004-jwt-web-auth.md`).

Each ADR must follow this template:

```markdown
# ADR-NNN — Title

- **Status**: Accepted
- **Date**: YYYY-MM-DD
- **Addresses**: QR-XX

## Context

<Why this decision was needed. What problem or constraint drove it.>

## Decision

<What was decided. Be specific.>

## Consequences

**Positive:**
- <benefit>

**Negative / risks:**
- <trade-off or risk>

## Alternatives considered

| Alternative | Why rejected |
|---|---|
| ... | ... |
```

Required ADRs to create (use these as minimum — add more if relevant):

**ADR-003 — OpenRouter as LLM Provider**
- Addresses: QR-01 (latency risk from external call), QR-02 (availability)
- Context: Survey flow requires an LLM call; choice of provider affects latency, cost, and fallback options.
- Decision: Use OpenRouter with `gpt-4o-mini`. No fallback provider yet — documented as known risk.
- Consequences: LLM call is on the critical survey path; a provider outage blocks survey completion.

**ADR-004 — JWT for Web Marketplace Authentication**
- Addresses: QR-03 (security / confidentiality)
- Context: Web frontend cannot use Telegram initData (no WebApp context); needs stateless auth.
- Decision: Issue HS256 JWT (24h expiry) after Telegram Login Widget verification.
- Consequences: Stateless — no session store needed. Risk: token theft; mitigated by HTTPS-only.

After creating ADRs, update `docs/quality-requirements.md` to add a "Related ADR" link to each QR.
Also add ADR links to the ADR table in `docs/architecture/README.md`.

---

## Step 22 — Development process documentation

Create `docs/development-process.md`.

Required sections:

### 22.1 Git workflow

Explain the branch strategy:
- `main` is the protected default branch — direct pushes blocked, MR required
- Feature branches: `feature/<short-name>` or descriptive names like `integrationTests`
- Hotfix branches: `fix/<short-name>`
- MR requires at least one review before merge

Include a Mermaid gitGraph diagram:

```markdown
```mermaid
gitGraph
   commit id: "init"
   branch feature/web-shop
   checkout feature/web-shop
   commit id: "web auth handler"
   commit id: "order handler"
   checkout main
   merge feature/web-shop id: "Merge web-shop"
   branch fix/null-scan
   checkout fix/null-scan
   commit id: "fix nullable columns"
   checkout main
   merge fix/null-scan id: "Merge fix"
   branch integrationTests
   checkout integrationTests
   commit id: "add integration tests"
   checkout main
   merge integrationTests id: "Merge tests"
` `` `
```

### 22.2 Issue-linked workflow

- Every MR must reference a GitLab issue (`Closes #N` or `Related to #N`)
- Reviewer must be a different team member from the implementer
- Acceptance criteria verified before merge

### 22.3 Configuration management

- Secrets live in `.env` only — never committed
- `.env.example` lists all required variables with descriptions
- CI secrets injected via GitLab CI/CD variables, not written to files
- `APP_HOST` (server IP) is in `.env` only — never in source

### 22.4 Release process

- SemVer tags prefixed with `v` (e.g. `v0.2.0`)
- Tag points to a commit on `main`
- `CHANGELOG.md` updated — move `[Unreleased]` entries to a dated section
- GitLab release created with link to demo video and deployment instructions

---

## Step 23 — MVP v2 product changes

MVP v2 must include at least one improvement from customer feedback on MVP v1.
Implement whatever is in the Sprint 3 backlog. Examples of likely scope:

- Order history page (`GET /api/web/orders` already exists — just needs frontend)
- Better error states in the web shop (empty states, retry buttons)
- Improved survey UX in TMA (progress bar, back navigation)
- Any other accepted customer feedback PBI

Rules:
- Keep all existing routes working — do not break TMA or web shop.
- Update `CHANGELOG.md` for every user-visible change.
- Deploy to the server after merging to main.

---

## Step 24 — Week 5 report structure

Create `reports/week5/` with these files:

```
reports/week5/
  README.md                    ← canonical public report (index of all links)
  sprint-review-summary.md     ← Sprint Review summary
  sprint-review-transcript.md  ← if recording permitted
  sprint-review-notes.md       ← if recording refused
  retrospective.md
  reflection.md
  llm-report.md
  images/                      ← screenshots (CI, milestone, release, etc.)
```

`reports/week5/README.md` must include all 42 items listed in the Assignment 5 report checklist.
Key items: Sprint Goal, MVP v2 summary, customer feedback table, architecture summary,
CI status, links to all docs, demo video, UAT results summary, contribution table,
embedded screenshots.

---

## Step 25 — UAT scenarios

Add at least two new UAT scenarios to `docs/user-acceptance-tests.md` covering
MVP v2 functionality. Follow the existing scenario format with stable IDs
(UAT-NN), steps, expected result, and link to the relevant PBI.

---

## Part 4 Rules

- All Assignment 4 QRT thresholds (200 ms, health 200, 401 on unauth) remain enforced.
- Architecture docs (`docs/architecture/`) are maintained assets — update when architecture changes.
- ADRs are immutable once Accepted — create a new superseding ADR instead of editing.
- `docs/development-process.md` must match actual team workflow, not an idealised description.
- Never commit `.env`, private credentials, UAT recordings, or Sprint Review recordings to the repo.

---

## Part 5 — Payment integration (supersedes the Part 2 payment stub rule)

**The `PaymentProvider` interface is no longer a placeholder.** Part 2 originally said
"do not add a payment provider implementation yet — leave a stub interface" and forbade
importing Stripe/YooKassa packages. That rule is superseded: YooKassa is now integrated
in test mode via its plain REST API (`net/http` + `encoding/json`, no SDK — the "no SDK"
half of the old rule still applies). See
[ADR-005](docs/architecture/adr/0005-yookassa-payment-provider.md) for the full decision
record.

### Flow — two endpoints, not one

Order creation and payment are separate steps:
1. `POST /api/web/orders` — unchanged, creates an order in `pending` status.
2. `POST /api/web/orders/:id/pay` — new. Looks up the order (must belong to the caller
   and be `pending`), calls YooKassa to create a payment, stores `provider`/`provider_ref`
   on the order row, and returns `{ "confirmation_url": "..." }`. The frontend redirects
   the browser there. This step is safely retryable — the client can call it again for
   the same order if the first attempt failed or the payment session expired.
3. YooKassa sends `POST /api/web/payments/webhook` (public) with `{event, object:{id}}`.
   The handler does **not** trust the body — it re-fetches the payment status from
   YooKassa's `GET /v3/payments/{id}` before touching the database, then maps
   `succeeded → paid` / `canceled → failed` on the order matched by `provider_ref`.
4. YooKassa redirects the browser to `return_url` (`{WEB_ORIGIN or http://localhost:5173}/orders`),
   which re-fetches order state from the backend rather than assuming success from the
   redirect itself.

### Key files

- `backend/internal/infrastructure/payment/yookassa.go` — `YooKassaProvider`, implements
  `CreatePayment` and `GetPayment`
- `backend/internal/infrastructure/payment/stub.go` — fallback when
  `YOOKASSA_SHOP_ID`/`YOOKASSA_SECRET_KEY` are unset; every call returns an error
- `backend/internal/usecase/order_service.go` — `Pay` and `ConfirmPayment`
- `backend/internal/transport/http/order_handler.go` — `Pay` and `Webhook` handlers
- `.env.example` — `YOOKASSA_SHOP_ID`, `YOOKASSA_SECRET_KEY` (get test values from a
  YooKassa personal account; test cards are published in YooKassa's docs, e.g.
  `5555 5555 5555 4444` with any future expiry/CVC)

### Rules

- No YooKassa/Stripe SDK — plain REST via `net/http`, matching the existing
  `internal/infrastructure/llm` client pattern.
- Never trust a webhook body's status field directly — always re-fetch from the provider
  before mutating order state (see ADR-005's rationale: YooKassa does not sign webhooks).
- `YOOKASSA_SHOP_ID` / `YOOKASSA_SECRET_KEY` live in `.env` only, never committed — same
  pattern as `TELEGRAM_BOT_TOKEN` and `LLM_API_KEY`.
- Missing YooKassa credentials must not crash startup — fall back to `StubProvider` and
  log a warning, same as the existing `WEB_ORIGIN` warning pattern.
