CREATE TABLE IF NOT EXISTS subscription_plans (
    id TEXT PRIMARY KEY,
    code TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    price_amount_minor BIGINT NOT NULL DEFAULT 0,
    currency TEXT NOT NULL DEFAULT 'USD',
    billing_period_months INTEGER NOT NULL DEFAULT 1,
    max_establishments INTEGER,
    status TEXT NOT NULL DEFAULT 'INACTIVE',
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (price_amount_minor >= 0),
    CHECK (billing_period_months > 0),
    CHECK (max_establishments IS NULL OR max_establishments > 0)
);

ALTER TABLE subscription_plans
    ALTER COLUMN max_establishments DROP NOT NULL;

ALTER TABLE subscription_plans
    DROP CONSTRAINT IF EXISTS subscription_plans_max_establishments_check;

ALTER TABLE subscription_plans
    ADD CONSTRAINT subscription_plans_max_establishments_check
    CHECK (max_establishments IS NULL OR max_establishments > 0);

-- Default MEZANI monthly plans. max_establishments = NULL means unlimited.
INSERT INTO subscription_plans (
    id, code, name, description, price_amount_minor, currency,
    billing_period_months, max_establishments, status, sort_order
) VALUES
    ('plan_lite', 'LITE', 'MEZANI Lite', '10 USD/month for one establishment.', 1000, 'USD', 1, 1, 'ACTIVE', 10),
    ('plan_standard', 'STANDARD', 'MEZANI Standard', '30 USD/month for up to three establishments.', 3000, 'USD', 1, 3, 'ACTIVE', 20),
    ('plan_pro', 'PRO', 'MEZANI Pro', '100 USD/month for unlimited establishments.', 10000, 'USD', 1, NULL, 'ACTIVE', 30)
ON CONFLICT (id) DO UPDATE SET
    code = EXCLUDED.code,
    name = EXCLUDED.name,
    description = EXCLUDED.description,
    price_amount_minor = EXCLUDED.price_amount_minor,
    currency = EXCLUDED.currency,
    billing_period_months = EXCLUDED.billing_period_months,
    max_establishments = EXCLUDED.max_establishments,
    status = EXCLUDED.status,
    sort_order = EXCLUDED.sort_order,
    updated_at = now();

CREATE TABLE IF NOT EXISTS subscription_checkouts (
    id TEXT PRIMARY KEY,
    plan_id TEXT NOT NULL REFERENCES subscription_plans(id),
    assigned_email TEXT NOT NULL DEFAULT '',
    assigned_phone TEXT NOT NULL DEFAULT '',
    payment_method TEXT NOT NULL,
    amount_minor BIGINT NOT NULL,
    currency TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'PENDING',
    provider_reference TEXT,
    activation_key_id TEXT,
    paid_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (amount_minor >= 0),
    CHECK (assigned_email <> '' OR assigned_phone <> '')
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_subscription_checkouts_provider_reference
    ON subscription_checkouts (provider_reference)
    WHERE provider_reference IS NOT NULL AND provider_reference <> '';

ALTER TABLE activation_keys
    ADD COLUMN IF NOT EXISTS plan_id TEXT REFERENCES subscription_plans(id),
    ADD COLUMN IF NOT EXISTS checkout_id TEXT REFERENCES subscription_checkouts(id);

ALTER TABLE subscription_checkouts
    DROP CONSTRAINT IF EXISTS subscription_checkouts_activation_key_id_fkey;

ALTER TABLE subscription_checkouts
    ADD CONSTRAINT subscription_checkouts_activation_key_id_fkey
    FOREIGN KEY (activation_key_id) REFERENCES activation_keys(id);

CREATE TABLE IF NOT EXISTS organization_subscriptions (
    id TEXT PRIMARY KEY,
    organization_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    plan_id TEXT NOT NULL REFERENCES subscription_plans(id),
    checkout_id TEXT REFERENCES subscription_checkouts(id),
    status TEXT NOT NULL DEFAULT 'ACTIVE',
    starts_at TIMESTAMPTZ NOT NULL,
    current_period_end TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_organization_subscriptions_current
    ON organization_subscriptions (organization_id, starts_at DESC);

CREATE INDEX IF NOT EXISTS idx_activation_keys_checkout
    ON activation_keys (checkout_id)
    WHERE checkout_id IS NOT NULL;
