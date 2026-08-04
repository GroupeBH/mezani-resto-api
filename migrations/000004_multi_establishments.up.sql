CREATE TABLE IF NOT EXISTS users (
    id TEXT PRIMARY KEY,
    first_name TEXT NOT NULL DEFAULT '',
    last_name TEXT NOT NULL DEFAULT '',
    email TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL DEFAULT '',
    username TEXT NOT NULL DEFAULT '',
    password_hash TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO users (
    id, first_name, last_name, email, phone, username, password_hash, status, created_at, updated_at
)
SELECT DISTINCT ON (staff.user_id)
    staff.user_id,
    staff.first_name,
    staff.last_name,
    staff.email,
    staff.phone,
    staff.username,
    staff.password_hash,
    CASE WHEN staff.status = 'active' THEN 'ACTIVE' ELSE 'SUSPENDED' END,
    staff.created_at,
    staff.updated_at
FROM restaurant_staff AS staff
WHERE staff.user_id <> ''
ORDER BY staff.user_id, staff.registered_at DESC NULLS LAST, staff.created_at ASC
ON CONFLICT (id) DO NOTHING;

INSERT INTO users (id, status)
SELECT DISTINCT restaurant.owner_id, 'ACTIVE'
FROM restaurants AS restaurant
WHERE restaurant.owner_id <> ''
ON CONFLICT (id) DO NOTHING;

-- Historical installations may contain one physical person more than once.
-- Keep the oldest identity addressable and clear duplicate optional identifiers
-- before introducing global uniqueness.
WITH ranked AS (
    SELECT id, row_number() OVER (PARTITION BY lower(email) ORDER BY created_at, id) AS rank
    FROM users
    WHERE email <> ''
)
UPDATE users
SET email = ''
FROM ranked
WHERE users.id = ranked.id AND ranked.rank > 1;

WITH ranked AS (
    SELECT id, row_number() OVER (PARTITION BY lower(phone) ORDER BY created_at, id) AS rank
    FROM users
    WHERE phone <> ''
)
UPDATE users
SET phone = ''
FROM ranked
WHERE users.id = ranked.id AND ranked.rank > 1;

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email_unique
    ON users (lower(email)) WHERE email <> '';
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_phone_unique
    ON users (lower(phone)) WHERE phone <> '';

CREATE TABLE IF NOT EXISTS organizations (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    slug TEXT NOT NULL UNIQUE,
    owner_user_id TEXT NOT NULL REFERENCES users(id),
    status TEXT NOT NULL DEFAULT 'ACTIVE',
    max_establishments INTEGER,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO organizations (id, name, slug, owner_user_id, status, created_at, updated_at)
SELECT
    'organization_' || restaurant.id,
    restaurant.name,
    'legacy-' || restaurant.slug,
    restaurant.owner_id,
    CASE WHEN restaurant.status = 'suspended' THEN 'SUSPENDED' ELSE 'ACTIVE' END,
    restaurant.created_at,
    restaurant.updated_at
FROM restaurants AS restaurant
ON CONFLICT (id) DO NOTHING;

CREATE TABLE IF NOT EXISTS organization_memberships (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    organization_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    role TEXT NOT NULL,
    permissions TEXT[] NOT NULL DEFAULT '{}',
    status TEXT NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, organization_id)
);

INSERT INTO organization_memberships (
    id, user_id, organization_id, role, permissions, status, created_at, updated_at
)
SELECT DISTINCT ON (staff.user_id, staff.restaurant_id)
    'organization_membership_' || staff.restaurant_id || '_' || staff.user_id,
    staff.user_id,
    'organization_' || staff.restaurant_id,
    CASE
        WHEN staff.role_id = staff.restaurant_id || '_role_admin' THEN 'OWNER'
        WHEN staff.role_id = staff.restaurant_id || '_role_manager' THEN 'MANAGER'
        ELSE 'MEMBER'
    END,
    CASE
        WHEN staff.role_id = staff.restaurant_id || '_role_admin'
            THEN ARRAY['establishment:read', 'establishment:create', 'establishment:update', 'establishment:archive', 'member:read', 'member:create', 'member:update', 'member:remove', 'report:read']
        ELSE ARRAY['establishment:read']
    END,
    CASE WHEN staff.status = 'active' THEN 'ACTIVE' ELSE 'SUSPENDED' END,
    staff.created_at,
    staff.updated_at
FROM restaurant_staff AS staff
WHERE staff.user_id <> ''
ORDER BY staff.user_id, staff.restaurant_id, staff.created_at
ON CONFLICT (user_id, organization_id) DO NOTHING;

INSERT INTO organization_memberships (
    id, user_id, organization_id, role, permissions, status, created_at, updated_at
)
SELECT
    'organization_membership_' || restaurant.id || '_' || restaurant.owner_id,
    restaurant.owner_id,
    'organization_' || restaurant.id,
    'OWNER',
    ARRAY['establishment:read', 'establishment:create', 'establishment:update', 'establishment:archive', 'member:read', 'member:create', 'member:update', 'member:remove', 'report:read'],
    'ACTIVE',
    restaurant.created_at,
    restaurant.updated_at
FROM restaurants AS restaurant
ON CONFLICT (user_id, organization_id) DO UPDATE
SET role = 'OWNER', permissions = EXCLUDED.permissions, status = 'ACTIVE', updated_at = EXCLUDED.updated_at;

ALTER TABLE restaurants
    ADD COLUMN IF NOT EXISTS organization_id TEXT,
    ADD COLUMN IF NOT EXISTS address_commune TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS address_district TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS logo_url TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS primary_currency TEXT NOT NULL DEFAULT 'CDF',
    ADD COLUMN IF NOT EXISTS accepted_currencies TEXT[] NOT NULL DEFAULT ARRAY['CDF'],
    ADD COLUMN IF NOT EXISTS exchange_rate NUMERIC(18, 4),
    ADD COLUMN IF NOT EXISTS timezone TEXT NOT NULL DEFAULT 'Africa/Kinshasa',
    ADD COLUMN IF NOT EXISTS payment_methods TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS operational_features TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS archived_at TIMESTAMPTZ;

UPDATE restaurants
SET organization_id = 'organization_' || id
WHERE organization_id IS NULL OR organization_id = '';

ALTER TABLE restaurants
    ALTER COLUMN organization_id SET NOT NULL;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'restaurants_organization_id_fkey'
    ) THEN
        ALTER TABLE restaurants
            ADD CONSTRAINT restaurants_organization_id_fkey
            FOREIGN KEY (organization_id) REFERENCES organizations(id);
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_restaurants_organization_id
    ON restaurants (organization_id);

CREATE TABLE IF NOT EXISTS establishment_memberships (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    establishment_id TEXT NOT NULL REFERENCES restaurants(id) ON DELETE CASCADE,
    role TEXT NOT NULL,
    permissions TEXT[] NOT NULL DEFAULT '{}',
    status TEXT NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, establishment_id)
);

INSERT INTO establishment_memberships (
    id, user_id, establishment_id, role, permissions, status, created_at, updated_at
)
SELECT
    'establishment_membership_' || staff.restaurant_id || '_' || staff.user_id,
    staff.user_id,
    staff.restaurant_id,
    CASE
        WHEN staff.role_id = staff.restaurant_id || '_role_admin' THEN 'OWNER'
        WHEN staff.role_id = staff.restaurant_id || '_role_manager' THEN 'MANAGER'
        WHEN staff.role_id = staff.restaurant_id || '_role_cashier' THEN 'CASHIER'
        WHEN staff.role_id = staff.restaurant_id || '_role_waiter' THEN 'WAITER'
        WHEN staff.role_id = staff.restaurant_id || '_role_bartender' THEN 'BARTENDER'
        WHEN staff.role_id = staff.restaurant_id || '_role_kitchen' THEN 'KITCHEN'
        WHEN staff.role_id = staff.restaurant_id || '_role_stockkeeper' THEN 'STOREKEEPER'
        ELSE 'ACCOUNTANT'
    END,
    CASE
        WHEN staff.role_id = staff.restaurant_id || '_role_admin'
            THEN ARRAY['establishment:read', 'establishment:create', 'establishment:update', 'establishment:archive', 'member:read', 'member:create', 'member:update', 'member:remove', 'report:read', 'order:read', 'order:create', 'payment:process', 'stock:manage']
        WHEN staff.role_id = staff.restaurant_id || '_role_manager'
            THEN ARRAY['establishment:read', 'establishment:update', 'member:read', 'member:create', 'member:update', 'report:read', 'order:read', 'order:create', 'payment:process', 'stock:manage']
        WHEN staff.role_id = staff.restaurant_id || '_role_stockkeeper'
            THEN ARRAY['establishment:read', 'stock:manage']
        WHEN staff.role_id = staff.restaurant_id || '_role_cashier'
            THEN ARRAY['establishment:read', 'order:read', 'order:create', 'payment:process', 'report:read']
        ELSE ARRAY['establishment:read', 'order:read', 'order:create']
    END,
    CASE WHEN staff.status = 'active' THEN 'ACTIVE' ELSE 'SUSPENDED' END,
    staff.created_at,
    staff.updated_at
FROM restaurant_staff AS staff
WHERE staff.user_id <> ''
ON CONFLICT (user_id, establishment_id) DO NOTHING;

INSERT INTO establishment_memberships (
    id, user_id, establishment_id, role, permissions, status, created_at, updated_at
)
SELECT
    'establishment_membership_' || restaurant.id || '_' || restaurant.owner_id,
    restaurant.owner_id,
    restaurant.id,
    'OWNER',
    ARRAY['establishment:read', 'establishment:create', 'establishment:update', 'establishment:archive', 'member:read', 'member:create', 'member:update', 'member:remove', 'report:read', 'order:read', 'order:create', 'payment:process', 'stock:manage'],
    'ACTIVE',
    restaurant.created_at,
    restaurant.updated_at
FROM restaurants AS restaurant
ON CONFLICT (user_id, establishment_id) DO UPDATE
SET role = 'OWNER', permissions = EXCLUDED.permissions, status = 'ACTIVE', updated_at = EXCLUDED.updated_at;

CREATE INDEX IF NOT EXISTS idx_establishment_memberships_establishment
    ON establishment_memberships (establishment_id, status);

CREATE TABLE IF NOT EXISTS activation_keys (
    id TEXT PRIMARY KEY,
    key_hash TEXT NOT NULL UNIQUE,
    organization_id TEXT REFERENCES organizations(id),
    assigned_email TEXT NOT NULL DEFAULT '',
    assigned_phone TEXT NOT NULL DEFAULT '',
    assigned_role TEXT NOT NULL DEFAULT 'OWNER',
    permissions TEXT[] NOT NULL DEFAULT '{}',
    max_uses INTEGER NOT NULL DEFAULT 1,
    used_count INTEGER NOT NULL DEFAULT 0,
    max_establishments INTEGER,
    expires_at TIMESTAMPTZ,
    status TEXT NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (max_uses > 0),
    CHECK (used_count >= 0)
);

CREATE INDEX IF NOT EXISTS idx_activation_keys_active_lookup
    ON activation_keys (key_hash, status);
