# Multi-establishment accounts

MEZANI now separates the durable user identity from organizations and establishments. The historical `restaurants` table remains the physical establishment table so existing business foreign keys and IDs do not change.

```text
User -> OrganizationMembership -> Organization -> Establishment
  \-------------------------------------------> EstablishmentMembership
```

## Authentication and authorization

- The normal commercial flow is `active plan -> pending checkout -> verified payment -> activation key -> active organization subscription`.
- Starting a checkout never creates a key. Only the trusted platform confirmation route can mark it paid and generate the one-time raw value; PostgreSQL stores only its SHA-256 digest.
- Registration validates status, expiration, usage count, assigned email or phone and the paid checkout in a transaction. The paid plan creates the organization subscription and its establishment quota.
- An existing owner or explicitly authorized manager can redeem a paid key through `/subscriptions/activate` to upgrade or renew the organization. The key is not requested for every establishment creation.
- Registration exchanges the key for a normal account access/refresh JWT. Account JWTs contain the user and organization IDs but no active establishment ID.
- Every account JWT presented to a historical `/restaurants/:restaurant_id/...` workspace route is checked against `establishment_memberships` before the request reaches a business handler.
- The old restaurant-scoped JWT remains accepted temporarily for backward compatibility. It is deprecated and is no longer the authorization model used by MEZANI Admin.
- A platform operator can suspend/reactivate an organization or change its quota through `PATCH /api/v1/platform/organizations/:organization_id`; the route uses the platform bearer audience and is never called by the customer frontend.

## Plans, payment and quotas

`subscription_plans` owns the price, currency, billing period and maximum establishment count. `max_establishments = NULL` means unlimited establishments. `subscription_checkouts` snapshots the server-side price and remains `PENDING` until a trusted provider confirmation. `organization_subscriptions` records the active paid period. New establishment creation locks and checks the current subscription and counts active establishments in the same transaction.

Migration `000005_subscription_plans` creates the default monthly commercial plans:

- `LITE`: 10 USD/month, 1 establishment.
- `STANDARD`: 30 USD/month, 3 establishments.
- `PRO`: 100 USD/month, unlimited establishments.

Migration `000006_default_subscription_plans` updates existing databases that already applied `000005`, including making the Pro quota nullable.

For local development, `PAYMENT_SANDBOX_ENABLED=true` exposes `POST /api/v1/dev/subscription-checkouts/:checkout_id/simulate-payment`. The route reuses the same checkout-confirmation service as a trusted provider callback, marks the checkout as paid and returns the raw activation key once. It is never registered in production, and configuration validation rejects `PAYMENT_SANDBOX_ENABLED=true` when `APP_ENV=production`.

## Permissions

Owners receive `establishment:create`; managers do not receive it by default. A manager can create another establishment only when that permission is explicitly present on the organization membership. Establishment membership permissions cover read/update/archive, member management, reports, orders, payments and stock.

## Progressive migration

Migration `000004_multi_establishments`:

1. copies `restaurant_staff` identities into `users` without changing legacy user or restaurant IDs;
2. creates one organization for each existing restaurant;
3. adds `organization_id` and establishment configuration columns to `restaurants`;
4. backfills organization and establishment memberships from legacy roles;
5. keeps `restaurant_staff`, role, grade and registration-code tables intact;
6. keeps every business `restaurant_id` foreign key intact for tenant isolation.

New establishments are written to the same `restaurants` table and receive the existing default roles, grades and activities. The deprecated platform restaurant-creation route also provisions an organization and memberships so it cannot create an orphan after the migration.

## Operational rollout

Run migrations before deploying the updated API:

```powershell
go run ./cmd/migrate
```

Do not expose `PLATFORM_ADMIN_TOKENS` or an equivalent token through a `NEXT_PUBLIC_*` variable. A payment webhook or trusted operator confirms the checkout and delivers the customer-specific activation key through an email/SMS channel. The provider integration must verify amount, currency, transaction status and signature before calling the confirmation service.
