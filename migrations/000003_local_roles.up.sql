INSERT INTO restaurant_roles (id, restaurant_id, name, description, permissions, is_system)
SELECT id || '_role_cashier', id, 'Caissier', 'Ouverture, encaissement et cloture de caisse.',
       ARRAY['restaurant.read', 'orders.manage', 'reports.read'], TRUE
FROM restaurants
ON CONFLICT (id) DO NOTHING;

INSERT INTO restaurant_roles (id, restaurant_id, name, description, permissions, is_system)
SELECT id || '_role_stockkeeper', id, 'Magasinier', 'Entrees, sorties, pertes, casses et inventaires.',
       ARRAY['restaurant.read', 'stock.manage'], TRUE
FROM restaurants
ON CONFLICT (id) DO NOTHING;

INSERT INTO restaurant_roles (id, restaurant_id, name, description, permissions, is_system)
SELECT id || '_role_bartender', id, 'Barman', 'Preparation et suivi des commandes du bar.',
       ARRAY['restaurant.read', 'orders.manage'], TRUE
FROM restaurants
ON CONFLICT (id) DO NOTHING;

INSERT INTO restaurant_staff_grades (id, restaurant_id, code, name, description, sort_order, is_system)
SELECT id || '_grade_bartender', id, 'bartender', 'Barman', 'Preparation et service du bar.', 60, TRUE
FROM restaurants
ON CONFLICT (restaurant_id, code) DO NOTHING;

INSERT INTO restaurant_staff_grades (id, restaurant_id, code, name, description, sort_order, is_system)
SELECT id || '_grade_stockkeeper', id, 'stockkeeper', 'Magasinier', 'Gestion des stocks et inventaires.', 70, TRUE
FROM restaurants
ON CONFLICT (restaurant_id, code) DO NOTHING;
