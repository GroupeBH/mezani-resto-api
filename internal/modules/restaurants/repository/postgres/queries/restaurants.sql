-- name: ListRestaurants :many
SELECT
    id,
    owner_id,
    name,
    slug,
    type,
    description,
    address_line1,
    address_city,
    address_country,
    address_postal_code,
    contact_email,
    contact_phone,
    status,
    created_at,
    updated_at
FROM restaurants
WHERE (@status::text = '' OR status = @status::text)
  AND (@type::text = '' OR type = @type::text)
  AND (
    @search::text = ''
    OR lower(name) LIKE '%' || lower(@search::text) || '%'
    OR lower(slug) LIKE '%' || lower(@search::text) || '%'
  )
ORDER BY name ASC;

-- name: GetRestaurant :one
SELECT
    id,
    owner_id,
    name,
    slug,
    type,
    description,
    address_line1,
    address_city,
    address_country,
    address_postal_code,
    contact_email,
    contact_phone,
    status,
    created_at,
    updated_at
FROM restaurants
WHERE id = @id;

-- name: CreateRestaurant :exec
INSERT INTO restaurants (
    id,
    owner_id,
    name,
    slug,
    type,
    description,
    address_line1,
    address_city,
    address_country,
    address_postal_code,
    contact_email,
    contact_phone,
    status,
    created_at,
    updated_at
)
VALUES (
    @id,
    @owner_id,
    @name,
    @slug,
    @type,
    @description,
    @address_line1,
    @address_city,
    @address_country,
    @address_postal_code,
    @contact_email,
    @contact_phone,
    @status,
    @created_at,
    @updated_at
);

-- name: RestaurantExists :one
SELECT EXISTS (
    SELECT 1 FROM restaurants WHERE id = @id
);

-- name: ListRoles :many
SELECT
    id,
    restaurant_id,
    name,
    description,
    permissions,
    is_system
FROM restaurant_roles
WHERE restaurant_id = @restaurant_id
ORDER BY is_system DESC, name ASC;

-- name: CreateRole :exec
INSERT INTO restaurant_roles (
    id,
    restaurant_id,
    name,
    description,
    permissions,
    is_system
)
VALUES (
    @id,
    @restaurant_id,
    @name,
    @description,
    @permissions,
    @is_system
);

-- name: RoleExists :one
SELECT EXISTS (
    SELECT 1 FROM restaurant_roles
    WHERE restaurant_id = @restaurant_id AND id = @id
);

-- name: ListActivities :many
SELECT
    code,
    name,
    description,
    enabled
FROM restaurant_activities
WHERE restaurant_id = @restaurant_id
ORDER BY code ASC;

-- name: CreateActivity :exec
INSERT INTO restaurant_activities (
    restaurant_id,
    code,
    name,
    description,
    enabled
)
VALUES (
    @restaurant_id,
    @code,
    @name,
    @description,
    @enabled
);

-- name: ListStaff :many
SELECT
    id,
    restaurant_id,
    user_id,
    role_id,
    first_name,
    last_name,
    email,
    phone,
    status,
    created_at
FROM restaurant_staff
WHERE restaurant_id = @restaurant_id
ORDER BY first_name ASC, last_name ASC;

-- name: CreateStaffMember :exec
INSERT INTO restaurant_staff (
    id,
    restaurant_id,
    user_id,
    role_id,
    first_name,
    last_name,
    email,
    phone,
    status,
    created_at
)
VALUES (
    @id,
    @restaurant_id,
    @user_id,
    @role_id,
    @first_name,
    @last_name,
    @email,
    @phone,
    @status,
    @created_at
);

-- name: UpsertStaffMember :one
INSERT INTO restaurant_staff (
    id,
    restaurant_id,
    user_id,
    role_id,
    first_name,
    last_name,
    email,
    phone,
    status,
    created_at
)
VALUES (
    @id,
    @restaurant_id,
    @user_id,
    @role_id,
    @first_name,
    @last_name,
    @email,
    @phone,
    @status,
    @created_at
)
ON CONFLICT (restaurant_id, user_id)
DO UPDATE SET
    role_id = EXCLUDED.role_id,
    first_name = EXCLUDED.first_name,
    last_name = EXCLUDED.last_name,
    email = EXCLUDED.email,
    phone = EXCLUDED.phone,
    status = EXCLUDED.status
RETURNING
    id,
    restaurant_id,
    user_id,
    role_id,
    first_name,
    last_name,
    email,
    phone,
    status,
    created_at;
