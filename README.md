# MEZANI Resto API

Backend API for the MEZANI restauration module, built with Go and Gin.

## Scope

This first scaffold maps the main public API flows from the requirements:

- restaurant menu consultation
- table booking creation
- online order creation
- payment processing entrypoint
- customer order status tracking

The current implementation defines the HTTP contracts and validation shape. Persistence, OAuth2, API key management storage, stock deduction, invoicing and real payment provider integrations are the next layers.

## Clean Architecture

The project follows Clean Architecture principles:

```text
cmd/api                          executable entrypoint
internal/app                     composition root, wires use cases and adapters
internal/config                  environment configuration
internal/modules                 bounded business modules
internal/platform                technical infrastructure shared by adapters
internal/shared                  cross-module business primitives
docs/api                         OpenAPI contracts
```

Each business module follows this layer structure:

```text
internal/modules/<module>/domain              enterprise/business entities
internal/modules/<module>/usecase             application use cases and ports
internal/modules/<module>/delivery/http       Gin HTTP adapter
internal/modules/<module>/repository/<driver> persistence adapter, when needed
internal/modules/<module>/module.go           public module factory
```

Dependency rule:

```text
domain <- usecase <- adapters
```

Inner layers do not import Gin, HTTP response helpers, databases or external SDKs. Use cases define the ports they need, and adapters implement those ports. This keeps future swaps simple: PostgreSQL repositories, payment providers, queues, cache, or module tests can be plugged in without changing business rules.

Current modules:

```text
restaurants     SaaS establishments, roles and enabled activities
bookings        table booking use case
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

Regenerate typed pgx queries after changing SQL:

```powershell
sqlc generate
```

`sqlc` config lives in [sqlc.yaml](sqlc.yaml). Restaurant queries live in [restaurants.sql](internal/modules/restaurants/repository/postgres/queries/restaurants.sql), and generated code is kept under [internal/modules/restaurants/repository/postgres/sqlc](internal/modules/restaurants/repository/postgres/sqlc).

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

## API key behavior

Public integration routes accept `X-API-Key` when `API_KEYS` is configured.

- `API_KEYS` empty: requests are allowed, useful for local development.
- `API_KEYS=key1,key2`: requests must include one of those values in `X-API-Key`.

## Admin auth behavior

Back-office routes accept `Authorization: Bearer <token>` when `ADMIN_TOKENS` is configured.

- `ADMIN_TOKENS` empty: admin requests are allowed, useful for local development.
- `ADMIN_TOKENS=token1,token2`: admin requests must include one of those bearer tokens.
- Target production auth: OAuth2/JWT with RBAC.

## Platform owner auth behavior

MEZANI system-owner routes accept `Authorization: Bearer <token>` when `PLATFORM_ADMIN_TOKENS` is configured.

- `PLATFORM_ADMIN_TOKENS` empty: platform requests are allowed, useful for local development.
- `PLATFORM_ADMIN_TOKENS=token1,token2`: platform requests must include one of those bearer tokens.
- Target production auth: separate OAuth2/JWT audience for MEZANI platform owners.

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

- menu cache through `internal/modules/menu/repository/rediscache`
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
GET   /api/v1/admin/restaurants/:restaurant_id/activities
GET   /api/v1/admin/restaurants/:restaurant_id/staff
POST  /api/v1/admin/restaurants/:restaurant_id/staff
PATCH /api/v1/admin/restaurants/:restaurant_id/orders/:order_id/status
```

## Platform owner routes

```text
GET   /api/v1/platform/restaurants
POST  /api/v1/platform/restaurants
GET   /api/v1/platform/restaurants/:restaurant_id
```

The API audiences are documented in [docs/architecture/api-audiences.md](docs/architecture/api-audiences.md).

## Suggested next milestones

1. Add PostgreSQL migrations and repositories for restaurants, menus, bookings and orders.
2. Add OAuth2/JWT guards for back-office routes and scoped API keys for client websites.
3. Add OpenAPI generation in CI.
4. Integrate local payment providers behind a payment gateway interface.
5. Add stock deduction and invoice generation after successful payment/order confirmation.
