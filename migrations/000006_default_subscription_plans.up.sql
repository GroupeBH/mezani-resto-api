ALTER TABLE subscription_plans
    ALTER COLUMN max_establishments DROP NOT NULL;

ALTER TABLE subscription_plans
    DROP CONSTRAINT IF EXISTS subscription_plans_max_establishments_check;

ALTER TABLE subscription_plans
    ADD CONSTRAINT subscription_plans_max_establishments_check
    CHECK (max_establishments IS NULL OR max_establishments > 0);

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
