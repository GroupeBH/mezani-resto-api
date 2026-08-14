# MEZANI Resto API

Backend API for the MEZANI restauration module, built with Go, Gin, PostgreSQL and GORM.

## Scope

The API now covers the public ordering flows and the authenticated restaurant workspace:

- restaurant menu consultation
- menu management and availability
- table booking creation and workspace planning
- idempotent online/POS order creation and kitchen status transitions
- cash sessions, mixed CDF/USD payments and configurable CDF-per-USD rate
- cash, M-Pesa, Airtel Money, Orange Money, card and bank-transfer tenders
- customer debts and repayments
- stock in local sale units (bottle, crate, glass, dose, portion, etc.)
- losses, breakage, corrections and auditable reasons
- daily operational summary and audit journal

Restaurant identity, staff, roles and registration codes are persisted in PostgreSQL. Menu, booking, order and local-operation repositories currently have in-memory implementations, so they must be replaced by PostgreSQL repositories before a multi-instance production deployment. Payment-provider execution, fiscal invoicing and automatic recipe-based stock deduction also remain integration work.

## Architecture

The project uses the same pragmatic, feature-oriented layout as `afya-api`. A business feature is one Go package, with files named by responsibility instead of nested technical layers:

```text
cmd/api                          executable entrypoint
cmd/migrate                      SQL migration runner using the GORM connection
internal/app                     composition root and route wiring
internal/config                  environment configuration
internal/bookings                booking feature
internal/localops                Kinshasa cash, sales, stock, debt and audit feature
internal/menu                    menu feature
internal/orders                  order and realtime feature
internal/payments                payment feature
internal/restaurants             restaurant feature and GORM repository
internal/platform                small shared technical helpers
internal/shared                  cross-module business primitives
pkg/database                     GORM/PostgreSQL connection
docs/api                         OpenAPI contracts
```

Typical module:

```text
internal/<feature>/
  model.go
  repository.go                only when persistence or cache is needed
  service.go
  handler.go
  routes.go
```

`internal/app/router.go` creates repositories, services and handlers explicitly, then registers the routes. There are no module factories or one-struct-per-use-case layers. Repository interfaces remain only where they support a real alternative implementation, such as GORM versus the in-memory development repository.

Current modules:

```text
restaurants     SaaS establishments, roles and enabled activities
bookings        table booking use case
localops        local currencies, cash, mixed tenders, debt, stock and audit
menu            menu listing with an in-memory repository adapter
orders          order creation and order status use cases
payments        payment processing entrypoint
```

Detailed module rules are documented in [docs/architecture/clean-modules.md](docs/architecture/clean-modules.md).

## Requirements

- Go 1.25+
- PostgreSQL 16+

## Run locally

```powershell
Copy-Item .env.example .env
go mod tidy
go run ./cmd/migrate
go run ./cmd/api
```

Schema changes are added as paired `.up.sql` and `.down.sql` files under `migrations/`. GORM is used for application queries and transactions; `AutoMigrate` is intentionally not used so production schema changes remain versioned and reviewable.

Default server URL:

```text
http://localhost:8080
```

Health check:

```text
GET /healthz
```

The app loads `.env` automatically in local development. For your local database, set:

```env
DATABASE_URL=postgres://postgres:postgres@localhost:5432/mezanidb?sslmode=disable
```

Adjust the username/password to match your PostgreSQL installation.

## API key and restaurant JWT behavior

Customer/integration routes accept either `X-API-Key` or a restaurant access JWT. This lets the browser workspace use its scoped JWT without exposing an API key in a `NEXT_PUBLIC_*` variable.

- `API_KEYS` empty: requests are allowed, useful for local development.
- `API_KEYS=key1,key2`: requests must include a valid API key or a valid restaurant JWT matching `:restaurant_id`.

## Admin auth behavior

Back-office routes accept `Authorization: Bearer <token>` when `ADMIN_TOKENS` is configured.

- `ADMIN_TOKENS` empty: admin requests are allowed, useful for local development.
- `ADMIN_TOKENS=token1,token2`: admin requests must include one of those bearer tokens.
- The restaurant workspace uses short-lived JWTs and role guards; static admin tokens remain only for the separate SaaS administration audience.

## Platform owner auth behavior

MEZANI system-owner routes accept `Authorization: Bearer <token>` when `PLATFORM_ADMIN_TOKENS` is configured.

- `PLATFORM_ADMIN_TOKENS` empty: platform requests are allowed, useful for local development.
- `PLATFORM_ADMIN_TOKENS=token1,token2`: platform requests must include one of those bearer tokens.
- Target production auth: separate OAuth2/JWT audience for MEZANI platform owners.

## Restaurant workspace auth

Restaurant managers register with a one-time code generated by the platform owner API. Registration and login return an access token and a refresh token signed with `JWT_SECRET`.

```env
JWT_SECRET=change-me
JWT_ISSUER=mezani-resto-api
JWT_ACCESS_TOKEN_TTL=15m
JWT_REFRESH_TOKEN_TTL=168h
RESTAURANT_REGISTRATION_CODE_TTL=15m
```

- `POST /api/v1/platform/restaurants/:restaurant_id/auth/registration-codes`: creates a one-time registration code for the restaurant manager.
- `POST /api/v1/restaurants/:restaurant_id/auth/register`: registers the manager with `code`, `email`, `username`, `phone` and `password`, then returns JWT tokens.
- `POST /api/v1/restaurants/:restaurant_id/auth/login`: logs a restaurant user in with `phone` and `password`, then returns JWT tokens.
- `POST /api/v1/restaurants/auth/refresh`: exchanges a restaurant refresh token for fresh tokens.
- `GET /api/v1/restaurants/:restaurant_id/grades`: authenticated restaurant manager route for listing available staff grades/posts.
- `POST /api/v1/restaurants/:restaurant_id/users`: authenticated restaurant manager route for adding users with `phone`, `password`, `first_name`, `last_name`, a controlled grade/post (`grade_id`, `grade` or `position`) and a role (`role` or `role_id`). The response includes JWT tokens for the created user.

Default workspace roles include manager/admin, cashier, waiter, kitchen, bartender and stockkeeper. Route middleware always checks that the restaurant in the token matches the restaurant in the URL.

## Redis

Redis can be enabled for cache and realtime features:

```env
REDIS_ENABLED=true
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
REDIS_DB=0
REDIS_KEY_PREFIX=mezani:resto
REDIS_CACHE_TTL=5m
```

Current Redis-backed features:

- menu cache through `internal/menu/repository.go`
- order realtime events through Redis Pub/Sub
- Server-Sent Events endpoint for clients

## Customer routes

```text
GET  /api/v1/restaurants
GET  /api/v1/restaurants/:restaurant_id
GET  /api/v1/restaurants/:restaurant_id/menu
POST /api/v1/restaurants/:restaurant_id/table_bookings
POST /api/v1/restaurants/:restaurant_id/orders
GET  /api/v1/restaurants/:restaurant_id/orders/:order_id/status
GET  /api/v1/restaurants/:restaurant_id/orders/:order_id/events
POST /api/v1/payments/process
```

## Admin routes

```text
GET   /api/v1/admin/restaurants
GET   /api/v1/admin/restaurants/:restaurant_id
GET   /api/v1/admin/restaurants/:restaurant_id/roles
GET   /api/v1/admin/restaurants/:restaurant_id/grades
GET   /api/v1/admin/restaurants/:restaurant_id/activities
GET   /api/v1/admin/restaurants/:restaurant_id/staff
POST  /api/v1/admin/restaurants/:restaurant_id/staff
PATCH /api/v1/admin/restaurants/:restaurant_id/orders/:order_id/status
```

## Establishment workspace routes

All routes below require an account JWT backed by an active establishment membership, or a deprecated restaurant-scoped JWT during the migration window. Role checks still apply.

```text
GET/PUT /api/v1/restaurants/:restaurant_id/local-settings
GET      /api/v1/restaurants/:restaurant_id/cash-sessions
POST     /api/v1/restaurants/:restaurant_id/cash-sessions/open
GET      /api/v1/restaurants/:restaurant_id/cash-sessions/current
POST     /api/v1/restaurants/:restaurant_id/cash-sessions/:cash_session_id/close
GET/POST /api/v1/restaurants/:restaurant_id/sales
GET      /api/v1/restaurants/:restaurant_id/stock
POST     /api/v1/restaurants/:restaurant_id/stock/items
POST     /api/v1/restaurants/:restaurant_id/stock/movements
GET/POST /api/v1/restaurants/:restaurant_id/debts
POST     /api/v1/restaurants/:restaurant_id/debts/:debt_id/payments
GET      /api/v1/restaurants/:restaurant_id/audit
GET      /api/v1/restaurants/:restaurant_id/daily-summary
GET      /api/v1/restaurants/:restaurant_id/orders
PATCH    /api/v1/restaurants/:restaurant_id/orders/:order_id/status
GET      /api/v1/restaurants/:restaurant_id/table_bookings
PATCH    /api/v1/restaurants/:restaurant_id/table_bookings/:booking_id/status
POST     /api/v1/restaurants/:restaurant_id/menu/items
PATCH    /api/v1/restaurants/:restaurant_id/menu/items/:item_id/availability
```

## Platform owner routes

```text
GET   /api/v1/platform/restaurants
POST  /api/v1/platform/restaurants
GET   /api/v1/platform/restaurants/:restaurant_id
POST  /api/v1/platform/restaurants/:restaurant_id/auth/registration-codes
```

The API audiences are documented in [docs/architecture/api-audiences.md](docs/architecture/api-audiences.md).

## Multi-establishment accounts

The paid activation-key, subscription-plan, organization, membership and progressive-migration design is documented in [docs/architecture/multi-establishments.md](docs/architecture/multi-establishments.md). Apply `000004_multi_establishments` and `000005_subscription_plans` before deploying the corresponding MEZANI Admin frontend.

Default monthly plans are active by default: `LITE` at 10 USD for 1 establishment, `STANDARD` at 30 USD for 3 establishments, and `PRO` at 100 USD with `max_establishments = null`, meaning unlimited establishments. Apply `000006_default_subscription_plans` on databases that already had the previous subscription migration.

## Development payment sandbox

`PAYMENT_SANDBOX_ENABLED=true` enables a development-only route that simulates a successful provider payment and returns the one-time activation key. It is enabled by default outside production and rejected when `APP_ENV=production`.

```text
POST /api/v1/dev/subscription-checkouts/:checkout_id/simulate-payment
```

Typical local flow:

1. create a checkout with `POST /api/v1/subscription-checkouts`;
2. call the sandbox route above with the returned checkout id;
3. use the `activation_key` from the response to register or activate the owner account.

## Suggested next milestones

1. Add migrations and GORM repositories for menus, bookings, orders and `localops`.
2. Integrate M-Pesa, Airtel Money and Orange Money behind a payment-gateway interface with webhooks and idempotency.
3. Add recipe-based stock deduction, invoice/receipt generation and printer adapters.
4. Add OpenAPI generation and contract tests in CI.
5. Add staff PIN unlock with attempt throttling and secure device enrollment.
