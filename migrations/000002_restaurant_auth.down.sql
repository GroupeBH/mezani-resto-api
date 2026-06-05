DROP TABLE IF EXISTS restaurant_registration_codes;

DROP INDEX IF EXISTS idx_restaurant_staff_username_unique;
DROP INDEX IF EXISTS idx_restaurant_staff_phone_unique;
DROP INDEX IF EXISTS idx_restaurant_staff_grade_id;

ALTER TABLE restaurant_staff
    DROP COLUMN IF EXISTS updated_at,
    DROP COLUMN IF EXISTS registered_at,
    DROP COLUMN IF EXISTS password_hash,
    DROP COLUMN IF EXISTS username,
    DROP COLUMN IF EXISTS grade_id;

DROP TABLE IF EXISTS restaurant_staff_grades;
