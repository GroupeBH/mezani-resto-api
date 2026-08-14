UPDATE subscription_plans
SET
    max_establishments = 10,
    updated_at = now()
WHERE id = 'plan_pro'
    AND max_establishments IS NULL;

ALTER TABLE subscription_plans
    DROP CONSTRAINT IF EXISTS subscription_plans_max_establishments_check;

ALTER TABLE subscription_plans
    ALTER COLUMN max_establishments SET NOT NULL;

ALTER TABLE subscription_plans
    ADD CONSTRAINT subscription_plans_max_establishments_check
    CHECK (max_establishments > 0);
