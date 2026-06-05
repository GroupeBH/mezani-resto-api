CREATE TABLE IF NOT EXISTS restaurant_staff_grades (
    id TEXT PRIMARY KEY,
    restaurant_id TEXT NOT NULL REFERENCES restaurants(id) ON DELETE CASCADE,
    code TEXT NOT NULL,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    sort_order INTEGER NOT NULL DEFAULT 0,
    is_system BOOLEAN NOT NULL DEFAULT FALSE,
    UNIQUE (restaurant_id, code)
);

CREATE INDEX IF NOT EXISTS idx_restaurant_staff_grades_restaurant_id
    ON restaurant_staff_grades(restaurant_id);

INSERT INTO restaurant_staff_grades (id, restaurant_id, code, name, description, sort_order, is_system)
SELECT id || '_grade_owner', id, 'owner', 'Gerant', 'Responsable principal du restaurant.', 10, TRUE
FROM restaurants
ON CONFLICT (restaurant_id, code) DO NOTHING;

INSERT INTO restaurant_staff_grades (id, restaurant_id, code, name, description, sort_order, is_system)
SELECT id || '_grade_manager', id, 'manager', 'Manager', 'Responsable operationnel.', 20, TRUE
FROM restaurants
ON CONFLICT (restaurant_id, code) DO NOTHING;

INSERT INTO restaurant_staff_grades (id, restaurant_id, code, name, description, sort_order, is_system)
SELECT id || '_grade_cashier', id, 'cashier', 'Caissier', 'Gestion de caisse et encaissement.', 30, TRUE
FROM restaurants
ON CONFLICT (restaurant_id, code) DO NOTHING;

INSERT INTO restaurant_staff_grades (id, restaurant_id, code, name, description, sort_order, is_system)
SELECT id || '_grade_waiter', id, 'waiter', 'Serveur', 'Service en salle.', 40, TRUE
FROM restaurants
ON CONFLICT (restaurant_id, code) DO NOTHING;

INSERT INTO restaurant_staff_grades (id, restaurant_id, code, name, description, sort_order, is_system)
SELECT id || '_grade_kitchen', id, 'kitchen', 'Cuisine', 'Preparation en cuisine.', 50, TRUE
FROM restaurants
ON CONFLICT (restaurant_id, code) DO NOTHING;

ALTER TABLE restaurant_staff
    ADD COLUMN IF NOT EXISTS grade_id TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS username TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS password_hash TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS registered_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ;

UPDATE restaurant_staff
SET updated_at = created_at
WHERE updated_at IS NULL;

ALTER TABLE restaurant_staff
    ALTER COLUMN updated_at SET NOT NULL;

ALTER TABLE restaurant_staff
    ALTER COLUMN updated_at SET DEFAULT now();

UPDATE restaurant_staff
SET grade_id = restaurant_id || '_grade_owner'
WHERE grade_id = '';

CREATE INDEX IF NOT EXISTS idx_restaurant_staff_grade_id
    ON restaurant_staff (grade_id);

CREATE UNIQUE INDEX IF NOT EXISTS idx_restaurant_staff_phone_unique
    ON restaurant_staff (restaurant_id, lower(phone))
    WHERE phone <> '';

CREATE UNIQUE INDEX IF NOT EXISTS idx_restaurant_staff_username_unique
    ON restaurant_staff (restaurant_id, lower(username))
    WHERE username <> '';

CREATE TABLE IF NOT EXISTS restaurant_registration_codes (
    id TEXT PRIMARY KEY,
    restaurant_id TEXT NOT NULL REFERENCES restaurants(id) ON DELETE CASCADE,
    staff_id TEXT NOT NULL REFERENCES restaurant_staff(id) ON DELETE CASCADE,
    code_hash TEXT NOT NULL,
    purpose TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_restaurant_registration_codes_lookup
    ON restaurant_registration_codes (restaurant_id, code_hash, purpose)
    WHERE used_at IS NULL;
