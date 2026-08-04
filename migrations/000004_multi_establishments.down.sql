DROP TABLE IF EXISTS activation_keys;
DROP TABLE IF EXISTS establishment_memberships;

ALTER TABLE restaurants
    DROP CONSTRAINT IF EXISTS restaurants_organization_id_fkey,
    DROP COLUMN IF EXISTS organization_id,
    DROP COLUMN IF EXISTS address_commune,
    DROP COLUMN IF EXISTS address_district,
    DROP COLUMN IF EXISTS logo_url,
    DROP COLUMN IF EXISTS primary_currency,
    DROP COLUMN IF EXISTS accepted_currencies,
    DROP COLUMN IF EXISTS exchange_rate,
    DROP COLUMN IF EXISTS timezone,
    DROP COLUMN IF EXISTS payment_methods,
    DROP COLUMN IF EXISTS operational_features,
    DROP COLUMN IF EXISTS archived_at;

DROP TABLE IF EXISTS organization_memberships;
DROP TABLE IF EXISTS organizations;
DROP TABLE IF EXISTS users;
