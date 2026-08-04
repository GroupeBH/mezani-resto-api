# Feature-oriented architecture

MEZANI Resto follows the pragmatic module shape used by `afya-api`: one package per business feature, with a small and predictable set of files.

## Module shape

```text
internal/<feature>/
  model.go          entities, constants and simple model behavior
  repository.go     persistence/cache implementation, when needed
  service.go        validation and business workflows
  handler.go        Gin request/response mapping
  routes.go         route declarations only
```

Small technical variants stay in the same package and receive explicit names. For example, `restaurants` exposes `GORMRepository` and `MemoryRepository`, while `orders` exposes `RedisEventBus`.

## Composition

`internal/app/router.go` is the composition root. It creates each repository, service and handler directly and then calls the feature's route registration functions. Avoid module factories and dependency structs that only forward constructor arguments.

```go
repo := restaurants.NewGORMRepository(db)
service := restaurants.NewService(repo, ids, hasher, registrationTTL)
handler := restaurants.NewHandler(service, tokens, logger)
restaurants.RegisterClientRoutes(client, handler)
```

## Persistence

- GORM is the application ORM.
- Versioned SQL files in `migrations/` remain the schema source of truth.
- Do not call `AutoMigrate` from the API process.
- Keep database record types private to `repository.go` when the table shape differs from the public model.
- Add a repository interface only when another implementation exists or is needed for tests/local development.

## Adding a feature

1. Create `internal/<feature>`.
2. Add `model.go`, `service.go`, `handler.go` and `routes.go`.
3. Add `repository.go` only if the feature persists or caches data.
4. Wire constructors and routes explicitly in `internal/app/router.go`.
5. Keep Go files at the feature root; the architecture test rejects nested business packages.

## Route audiences

The same handler can be mounted in more than one audience group through explicit functions such as `RegisterClientRoutes`, `RegisterAdminRoutes` and `RegisterPlatformRoutes`. Client routes live under `/api/v1`, admin routes under `/api/v1/admin`, platform-owner routes under `/api/v1/platform`, and restaurant workspace routes use restaurant JWT authentication.
