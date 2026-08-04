DROP INDEX IF EXISTS idx_activation_keys_checkout;
DROP TABLE IF EXISTS organization_subscriptions;

ALTER TABLE subscription_checkouts
    DROP CONSTRAINT IF EXISTS subscription_checkouts_activation_key_id_fkey;

ALTER TABLE activation_keys
    DROP COLUMN IF EXISTS checkout_id,
    DROP COLUMN IF EXISTS plan_id;

DROP TABLE IF EXISTS subscription_checkouts;
DROP TABLE IF EXISTS subscription_plans;
