# Clean Architecture and Module Boundaries

MEZANI Resto is organized as independent business modules. Each module owns its domain, use cases and adapters.

## Dependency Rule

```text
domain <- usecase <- adapters <- app
```

Allowed dependencies:

- `domain` imports only standard library or shared business primitives.
- `usecase` imports `domain` and shared business primitives.
- `delivery/http` imports Gin, HTTP helpers and use cases.
- `repository/<driver>` imports database/client libraries and implements use case ports.
- `realtime/<driver>` imports broker/client libraries and implements use case event ports.
- `internal/app` wires modules together.

Forbidden dependencies:

- `domain` must not import Gin, SQL drivers, HTTP helpers or platform packages.
- `usecase` must not import Gin, SQL drivers, HTTP helpers or concrete infrastructure.
- one module must not reach into another module's repository or delivery package.

## Module Shape

```text
internal/modules/<module>/
  module.go                     public module factory
  domain/                       entities, value objects, constants
  usecase/                      application use cases and ports
  delivery/http/                Gin adapter
  repository/<driver>/          persistence adapter, optional
  realtime/<driver>/            realtime adapter, optional
```

## Public Module Factory

Each module exposes a small factory from its root package:

```go
menu.NewPublicModule(menu.Dependencies{Logger: logger})
```

The app layer should import only module root packages:

```go
internal/modules/menu
internal/modules/orders
internal/modules/payments
```

It should not import:

```go
internal/modules/menu/delivery/http
internal/modules/menu/usecase
internal/modules/menu/repository/memory
```

That keeps the details of each module hidden and makes it easy to replace adapters later.

## Adding a New Module

1. Create `internal/modules/<module>/domain`.
2. Add use cases in `internal/modules/<module>/usecase`.
3. Define ports in the use case package when persistence or external APIs are needed.
4. Implement adapters under `delivery/http`, `repository/postgres`, `gateway/<provider>`, etc.
5. Expose only a root `NewPublicModule` or `NewBackOfficeModule` function from `module.go`.
6. Register the module in `internal/app/router.go` as a client module, admin module, or both.

## Redis Usage

Redis is treated as infrastructure, never as a domain dependency.

- cache is implemented as repository decorators, for example `menu/repository/rediscache`
- realtime is implemented through use case event ports and adapters, for example `orders/realtime/redispubsub`
- `internal/app` creates the Redis client once and passes it to module root factories

## Client vs Admin Modules

The same business module can expose different route sets for different clients.

Example:

```go
orders.NewClientModule(...)
orders.NewAdminModule(...)
```

Client routes are mounted under `/api/v1` and protected by API keys. Restaurant admin routes are mounted under `/api/v1/admin` and protected by restaurant-admin bearer auth until OAuth2/JWT/RBAC is integrated. MEZANI platform-owner routes are mounted under `/api/v1/platform` and use a separate platform bearer token.
