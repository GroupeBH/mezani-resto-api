# API Audiences

MEZANI Resto exposes one backend for three audiences.

## Customer Client

Audience:

- restaurant websites
- embedded ordering experiences
- customer-facing web/mobile apps

Authentication:

- API key through `X-API-Key`

Route shape:

```text
/api/v1/restaurants/{restaurant_id}/...
/api/v1/payments/process
```

Responsibilities:

- discover active establishments
- read public restaurant/bar/club profile
- browse menu and availability
- create table bookings
- create orders
- process payments
- follow order status
- subscribe to customer order realtime events

## Admin Back-Office

Audience:

- MEZANI restaurant admin app
- managers, waiters, cooks, cashiers
- POS and kitchen displays

Authentication:

- currently configurable Bearer tokens through `ADMIN_TOKENS`
- target architecture: OAuth2/JWT with RBAC

Route shape:

```text
/api/v1/admin/restaurants/{restaurant_id}/...
```

Responsibilities:

- manage per-restaurant roles and permissions
- manage enabled activities/features by establishment
- manage menu, products, categories and availability
- manage tables and bookings
- manage orders/POS/kitchen workflow
- update order status and publish realtime events
- manage stock, invoicing, reports and staff permissions

Important boundary:

- restaurant admins do not create restaurants
- restaurant admins assign roles and permissions to their own staff after MEZANI creates the establishment

## Platform Owner Console

Audience:

- MEZANI system owners
- platform operators

Authentication:

- currently configurable Bearer tokens through `PLATFORM_ADMIN_TOKENS`
- target architecture: separate OAuth2/JWT audience for platform operators

Route shape:

```text
/api/v1/platform/restaurants
```

Responsibilities:

- create restaurants, bars, clubs and other establishments
- configure the initial establishment admin
- monitor all tenants
- suspend/reactivate establishments

## Boundary Rule

Customer routes must never expose back-office actions. For example, order status updates are admin-only:

```text
PATCH /api/v1/admin/restaurants/{restaurant_id}/orders/{order_id}/status
```

Customer clients can only observe:

```text
GET /api/v1/restaurants/{restaurant_id}/orders/{order_id}/status
GET /api/v1/restaurants/{restaurant_id}/orders/{order_id}/events
```

Restaurant creation is platform-only:

```text
POST /api/v1/platform/restaurants
```
