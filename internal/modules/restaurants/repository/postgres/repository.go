package postgres

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"mezani-resto-api/internal/modules/restaurants/domain"
	restaurantdb "mezani-resto-api/internal/modules/restaurants/repository/postgres/sqlc"
	"mezani-resto-api/internal/modules/restaurants/usecase"
)

type Repository struct {
	pool    *pgxpool.Pool
	queries *restaurantdb.Queries
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return Repository{
		pool:    pool,
		queries: restaurantdb.New(pool),
	}
}

func (r Repository) List(ctx context.Context, filter usecase.ListRestaurantsFilter) ([]domain.Restaurant, error) {
	rows, err := r.queries.ListRestaurants(ctx, restaurantdb.ListRestaurantsParams{
		Status: strings.TrimSpace(filter.Status),
		Type:   strings.TrimSpace(filter.Type),
		Search: strings.TrimSpace(filter.Search),
	})
	if err != nil {
		return nil, err
	}

	restaurants := make([]domain.Restaurant, 0, len(rows))
	for _, row := range rows {
		restaurants = append(restaurants, toDomainRestaurant(row))
	}

	return restaurants, nil
}

func (r Repository) Get(ctx context.Context, id string) (domain.Restaurant, error) {
	row, err := r.queries.GetRestaurant(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Restaurant{}, usecase.ErrRestaurantNotFound
	}
	if err != nil {
		return domain.Restaurant{}, err
	}

	return toDomainRestaurant(row), nil
}

func (r Repository) Create(ctx context.Context, restaurant domain.Restaurant, initialAdmin domain.StaffMember) (domain.Restaurant, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Restaurant{}, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	qtx := r.queries.WithTx(tx)
	if err := qtx.CreateRestaurant(ctx, toCreateRestaurantParams(restaurant)); err != nil {
		return domain.Restaurant{}, err
	}

	for _, role := range defaultRoles(restaurant.ID) {
		if err := qtx.CreateRole(ctx, toCreateRoleParams(role)); err != nil {
			return domain.Restaurant{}, err
		}
	}
	for _, activity := range defaultActivities() {
		if err := qtx.CreateActivity(ctx, toCreateActivityParams(restaurant.ID, activity)); err != nil {
			return domain.Restaurant{}, err
		}
	}
	for _, grade := range defaultGrades(restaurant.ID) {
		if err := createGrade(ctx, tx, grade); err != nil {
			return domain.Restaurant{}, err
		}
	}
	if err := qtx.CreateStaffMember(ctx, toCreateStaffMemberParams(initialAdmin)); err != nil {
		return domain.Restaurant{}, err
	}
	if initialAdmin.GradeID != "" {
		if _, err := tx.Exec(ctx, `UPDATE restaurant_staff SET grade_id = $2 WHERE id = $1`, initialAdmin.ID, initialAdmin.GradeID); err != nil {
			return domain.Restaurant{}, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Restaurant{}, err
	}

	return restaurant, nil
}

func (r Repository) ListRoles(ctx context.Context, restaurantID string) ([]domain.Role, error) {
	if err := r.ensureRestaurantExists(ctx, restaurantID); err != nil {
		return nil, err
	}

	rows, err := r.queries.ListRoles(ctx, restaurantID)
	if err != nil {
		return nil, err
	}

	roles := make([]domain.Role, 0, len(rows))
	for _, row := range rows {
		roles = append(roles, toDomainRole(row))
	}

	return roles, nil
}

func (r Repository) ListGrades(ctx context.Context, restaurantID string) ([]domain.Grade, error) {
	if err := r.ensureRestaurantExists(ctx, restaurantID); err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx, `
		SELECT
			id,
			restaurant_id,
			code,
			name,
			description,
			sort_order,
			is_system
		FROM restaurant_staff_grades
		WHERE restaurant_id = $1
		ORDER BY sort_order ASC, name ASC
	`, restaurantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	grades := make([]domain.Grade, 0)
	for rows.Next() {
		var grade domain.Grade
		if err := rows.Scan(
			&grade.ID,
			&grade.RestaurantID,
			&grade.Code,
			&grade.Name,
			&grade.Description,
			&grade.SortOrder,
			&grade.IsSystem,
		); err != nil {
			return nil, err
		}
		grades = append(grades, grade)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return grades, nil
}

func (r Repository) ListActivities(ctx context.Context, restaurantID string) ([]domain.Activity, error) {
	if err := r.ensureRestaurantExists(ctx, restaurantID); err != nil {
		return nil, err
	}

	rows, err := r.queries.ListActivities(ctx, restaurantID)
	if err != nil {
		return nil, err
	}

	activities := make([]domain.Activity, 0, len(rows))
	for _, row := range rows {
		activities = append(activities, toDomainActivity(row))
	}

	return activities, nil
}

func (r Repository) ListStaff(ctx context.Context, restaurantID string) ([]domain.StaffMember, error) {
	if err := r.ensureRestaurantExists(ctx, restaurantID); err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx, `
		SELECT
			id,
			restaurant_id,
			user_id,
			role_id,
			first_name,
			last_name,
			grade_id,
			COALESCE((SELECT name FROM restaurant_staff_grades WHERE id = restaurant_staff.grade_id), '') AS grade_name,
			email,
			username,
			phone,
			password_hash,
			status,
			created_at,
			registered_at,
			updated_at
		FROM restaurant_staff
		WHERE restaurant_id = $1
		ORDER BY first_name ASC, last_name ASC
	`, restaurantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	staff := make([]domain.StaffMember, 0)
	for rows.Next() {
		member, err := scanStaffMember(rows)
		if err != nil {
			return nil, err
		}
		staff = append(staff, member)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return staff, nil
}

func (r Repository) AssignStaffRole(ctx context.Context, member domain.StaffMember) (domain.StaffMember, error) {
	if err := r.ensureRestaurantExists(ctx, member.RestaurantID); err != nil {
		return domain.StaffMember{}, err
	}
	if err := r.ensureRoleExists(ctx, member.RestaurantID, member.RoleID); err != nil {
		return domain.StaffMember{}, err
	}

	row, err := r.queries.UpsertStaffMember(ctx, restaurantdb.UpsertStaffMemberParams{
		ID:           member.ID,
		RestaurantID: member.RestaurantID,
		UserID:       member.UserID,
		RoleID:       member.RoleID,
		FirstName:    member.FirstName,
		LastName:     member.LastName,
		Email:        member.Email,
		Phone:        member.Phone,
		Status:       member.Status,
		CreatedAt:    member.CreatedAt,
	})
	if err != nil {
		return domain.StaffMember{}, err
	}

	return toDomainStaffMember(row), nil
}

func (r Repository) GetInitialAdmin(ctx context.Context, restaurantID string) (domain.StaffMember, error) {
	if err := r.ensureRestaurantExists(ctx, restaurantID); err != nil {
		return domain.StaffMember{}, err
	}

	row := r.pool.QueryRow(ctx, `
		SELECT
			id,
			restaurant_id,
			user_id,
			role_id,
			first_name,
			last_name,
			grade_id,
			COALESCE((SELECT name FROM restaurant_staff_grades WHERE id = restaurant_staff.grade_id), '') AS grade_name,
			email,
			username,
			phone,
			password_hash,
			status,
			created_at,
			registered_at,
			updated_at
		FROM restaurant_staff
		WHERE restaurant_id = $1 AND role_id = $2
		ORDER BY created_at ASC
		LIMIT 1
	`, restaurantID, restaurantID+"_role_admin")

	member, err := scanStaffMember(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.StaffMember{}, usecase.ErrRestaurantStaffNotFound
	}
	if err != nil {
		return domain.StaffMember{}, err
	}

	return member, nil
}

func (r Repository) CreateRegistrationCode(ctx context.Context, code domain.RegistrationCode) (domain.RegistrationCode, error) {
	if err := r.ensureRestaurantExists(ctx, code.RestaurantID); err != nil {
		return domain.RegistrationCode{}, err
	}

	if _, err := r.pool.Exec(ctx, `
		INSERT INTO restaurant_registration_codes (
			id,
			restaurant_id,
			staff_id,
			code_hash,
			purpose,
			expires_at,
			used_at,
			created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, code.ID, code.RestaurantID, code.StaffID, code.CodeHash, code.Purpose, code.ExpiresAt, code.UsedAt, code.CreatedAt); err != nil {
		return domain.RegistrationCode{}, err
	}

	return code, nil
}

func (r Repository) GetRegistrationCode(ctx context.Context, restaurantID string, codeHash string, purpose string, now time.Time) (domain.RegistrationCode, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT
			id,
			restaurant_id,
			staff_id,
			code_hash,
			purpose,
			expires_at,
			used_at,
			created_at
		FROM restaurant_registration_codes
		WHERE restaurant_id = $1
		  AND code_hash = $2
		  AND purpose = $3
		  AND used_at IS NULL
		  AND expires_at > $4
		ORDER BY created_at DESC
		LIMIT 1
	`, restaurantID, codeHash, purpose, now)

	code, err := scanRegistrationCode(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.RegistrationCode{}, usecase.ErrRegistrationCodeInvalid
	}
	if err != nil {
		return domain.RegistrationCode{}, err
	}

	return code, nil
}

func (r Repository) MarkRegistrationCodeUsed(ctx context.Context, codeID string, usedAt time.Time) error {
	result, err := r.pool.Exec(ctx, `
		UPDATE restaurant_registration_codes
		SET used_at = $2
		WHERE id = $1 AND used_at IS NULL
	`, codeID, usedAt)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return usecase.ErrRegistrationCodeInvalid
	}
	return nil
}

func (r Repository) RegisterStaff(ctx context.Context, member domain.StaffMember) (domain.StaffMember, error) {
	row := r.pool.QueryRow(ctx, `
		UPDATE restaurant_staff
		SET
			email = $3,
			username = $4,
			phone = $5,
			password_hash = $6,
			status = $7,
			registered_at = $8,
			updated_at = $9
		WHERE restaurant_id = $1 AND id = $2
		RETURNING
			id,
			restaurant_id,
			user_id,
			role_id,
			first_name,
			last_name,
			grade_id,
			COALESCE((SELECT name FROM restaurant_staff_grades WHERE id = restaurant_staff.grade_id), '') AS grade_name,
			email,
			username,
			phone,
			password_hash,
			status,
			created_at,
			registered_at,
			updated_at
	`, member.RestaurantID, member.ID, member.Email, member.Username, member.Phone, member.PasswordHash, member.Status, member.RegisteredAt, member.UpdatedAt)

	registered, err := scanStaffMember(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.StaffMember{}, usecase.ErrRestaurantStaffNotFound
	}
	if isUniqueViolation(err) {
		return domain.StaffMember{}, usecase.ErrRestaurantUserAlreadyExists
	}
	if err != nil {
		return domain.StaffMember{}, err
	}

	return registered, nil
}

func (r Repository) CreateStaffUser(ctx context.Context, member domain.StaffMember) (domain.StaffMember, error) {
	if err := r.ensureRestaurantExists(ctx, member.RestaurantID); err != nil {
		return domain.StaffMember{}, err
	}
	if err := r.ensureRoleExists(ctx, member.RestaurantID, member.RoleID); err != nil {
		return domain.StaffMember{}, err
	}
	if err := r.ensureGradeExists(ctx, member.RestaurantID, member.GradeID); err != nil {
		return domain.StaffMember{}, err
	}

	row := r.pool.QueryRow(ctx, `
		INSERT INTO restaurant_staff (
			id,
			restaurant_id,
			user_id,
			role_id,
			first_name,
			last_name,
			grade_id,
			COALESCE((SELECT name FROM restaurant_staff_grades WHERE id = restaurant_staff.grade_id), '') AS grade_name,
			email,
			username,
			phone,
			password_hash,
			status,
			created_at,
			registered_at,
			updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		RETURNING
			id,
			restaurant_id,
			user_id,
			role_id,
			first_name,
			last_name,
			grade_id,
			COALESCE((SELECT name FROM restaurant_staff_grades WHERE id = restaurant_staff.grade_id), '') AS grade_name,
			email,
			username,
			phone,
			password_hash,
			status,
			created_at,
			registered_at,
			updated_at
	`, member.ID, member.RestaurantID, member.UserID, member.RoleID, member.FirstName, member.LastName, member.GradeID, member.Email, member.Username, member.Phone, member.PasswordHash, member.Status, member.CreatedAt, member.RegisteredAt, member.UpdatedAt)

	created, err := scanStaffMember(row)
	if isUniqueViolation(err) {
		return domain.StaffMember{}, usecase.ErrRestaurantUserAlreadyExists
	}
	if err != nil {
		return domain.StaffMember{}, err
	}

	return created, nil
}

func (r Repository) GetStaffByPhone(ctx context.Context, restaurantID string, phone string) (domain.StaffMember, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT
			id,
			restaurant_id,
			user_id,
			role_id,
			first_name,
			last_name,
			grade_id,
			COALESCE((SELECT name FROM restaurant_staff_grades WHERE id = restaurant_staff.grade_id), '') AS grade_name,
			email,
			username,
			phone,
			password_hash,
			status,
			created_at,
			registered_at,
			updated_at
		FROM restaurant_staff
		WHERE restaurant_id = $1 AND lower(phone) = lower($2)
		LIMIT 1
	`, restaurantID, strings.TrimSpace(phone))

	member, err := scanStaffMember(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.StaffMember{}, usecase.ErrInvalidCredentials
	}
	if err != nil {
		return domain.StaffMember{}, err
	}

	return member, nil
}

func (r Repository) ensureRestaurantExists(ctx context.Context, restaurantID string) error {
	exists, err := r.queries.RestaurantExists(ctx, restaurantID)
	if err != nil {
		return err
	}
	if !exists {
		return usecase.ErrRestaurantNotFound
	}
	return nil
}

func (r Repository) ensureRoleExists(ctx context.Context, restaurantID string, roleID string) error {
	exists, err := r.queries.RoleExists(ctx, restaurantdb.RoleExistsParams{
		RestaurantID: restaurantID,
		ID:           roleID,
	})
	if err != nil {
		return err
	}
	if !exists {
		return usecase.ErrRestaurantRoleNotFound
	}
	return nil
}

func (r Repository) ensureGradeExists(ctx context.Context, restaurantID string, gradeID string) error {
	var exists bool
	if err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM restaurant_staff_grades
			WHERE restaurant_id = $1 AND id = $2
		)
	`, restaurantID, gradeID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return usecase.ErrRestaurantGradeNotFound
	}
	return nil
}

func toDomainRestaurant(row restaurantdb.Restaurant) domain.Restaurant {
	return domain.Restaurant{
		ID:          row.ID,
		OwnerID:     row.OwnerID,
		Name:        row.Name,
		Slug:        row.Slug,
		Type:        row.Type,
		Description: row.Description,
		Address: domain.Address{
			Line1:      row.AddressLine1,
			City:       row.AddressCity,
			Country:    row.AddressCountry,
			PostalCode: row.AddressPostalCode,
		},
		Contact: domain.Contact{
			Email: row.ContactEmail,
			Phone: row.ContactPhone,
		},
		Status:    row.Status,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func toDomainRole(row restaurantdb.RestaurantRole) domain.Role {
	return domain.Role{
		ID:           row.ID,
		RestaurantID: row.RestaurantID,
		Name:         row.Name,
		Description:  row.Description,
		Permissions:  row.Permissions,
		IsSystem:     row.IsSystem,
	}
}

func toDomainActivity(row restaurantdb.ListActivitiesRow) domain.Activity {
	return domain.Activity{
		Code:        row.Code,
		Name:        row.Name,
		Description: row.Description,
		Enabled:     row.Enabled,
	}
}

func toDomainStaffMember(row restaurantdb.RestaurantStaff) domain.StaffMember {
	return domain.StaffMember{
		ID:           row.ID,
		RestaurantID: row.RestaurantID,
		UserID:       row.UserID,
		RoleID:       row.RoleID,
		FirstName:    row.FirstName,
		LastName:     row.LastName,
		Email:        row.Email,
		Phone:        row.Phone,
		Status:       row.Status,
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.CreatedAt,
	}
}

func scanStaffMember(row pgx.Row) (domain.StaffMember, error) {
	var member domain.StaffMember
	var registeredAt sql.NullTime
	if err := row.Scan(
		&member.ID,
		&member.RestaurantID,
		&member.UserID,
		&member.RoleID,
		&member.FirstName,
		&member.LastName,
		&member.GradeID,
		&member.GradeName,
		&member.Email,
		&member.Username,
		&member.Phone,
		&member.PasswordHash,
		&member.Status,
		&member.CreatedAt,
		&registeredAt,
		&member.UpdatedAt,
	); err != nil {
		return domain.StaffMember{}, err
	}
	if registeredAt.Valid {
		member.RegisteredAt = &registeredAt.Time
	}

	return member, nil
}

func scanRegistrationCode(row pgx.Row) (domain.RegistrationCode, error) {
	var code domain.RegistrationCode
	var usedAt sql.NullTime
	if err := row.Scan(
		&code.ID,
		&code.RestaurantID,
		&code.StaffID,
		&code.CodeHash,
		&code.Purpose,
		&code.ExpiresAt,
		&usedAt,
		&code.CreatedAt,
	); err != nil {
		return domain.RegistrationCode{}, err
	}
	if usedAt.Valid {
		code.UsedAt = &usedAt.Time
	}

	return code, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func toCreateRestaurantParams(restaurant domain.Restaurant) restaurantdb.CreateRestaurantParams {
	return restaurantdb.CreateRestaurantParams{
		ID:                restaurant.ID,
		OwnerID:           restaurant.OwnerID,
		Name:              restaurant.Name,
		Slug:              restaurant.Slug,
		Type:              restaurant.Type,
		Description:       restaurant.Description,
		AddressLine1:      restaurant.Address.Line1,
		AddressCity:       restaurant.Address.City,
		AddressCountry:    restaurant.Address.Country,
		AddressPostalCode: restaurant.Address.PostalCode,
		ContactEmail:      restaurant.Contact.Email,
		ContactPhone:      restaurant.Contact.Phone,
		Status:            restaurant.Status,
		CreatedAt:         restaurant.CreatedAt,
		UpdatedAt:         restaurant.UpdatedAt,
	}
}

func toCreateRoleParams(role domain.Role) restaurantdb.CreateRoleParams {
	return restaurantdb.CreateRoleParams{
		ID:           role.ID,
		RestaurantID: role.RestaurantID,
		Name:         role.Name,
		Description:  role.Description,
		Permissions:  role.Permissions,
		IsSystem:     role.IsSystem,
	}
}

func createGrade(ctx context.Context, tx pgx.Tx, grade domain.Grade) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO restaurant_staff_grades (
			id,
			restaurant_id,
			code,
			name,
			description,
			sort_order,
			is_system
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (restaurant_id, code) DO NOTHING
	`, grade.ID, grade.RestaurantID, grade.Code, grade.Name, grade.Description, grade.SortOrder, grade.IsSystem)
	return err
}

func toCreateActivityParams(restaurantID string, activity domain.Activity) restaurantdb.CreateActivityParams {
	return restaurantdb.CreateActivityParams{
		RestaurantID: restaurantID,
		Code:         activity.Code,
		Name:         activity.Name,
		Description:  activity.Description,
		Enabled:      activity.Enabled,
	}
}

func toCreateStaffMemberParams(member domain.StaffMember) restaurantdb.CreateStaffMemberParams {
	return restaurantdb.CreateStaffMemberParams{
		ID:           member.ID,
		RestaurantID: member.RestaurantID,
		UserID:       member.UserID,
		RoleID:       member.RoleID,
		FirstName:    member.FirstName,
		LastName:     member.LastName,
		Email:        member.Email,
		Phone:        member.Phone,
		Status:       member.Status,
		CreatedAt:    member.CreatedAt,
	}
}

func defaultRoles(restaurantID string) []domain.Role {
	return []domain.Role{
		{
			ID:           restaurantID + "_role_admin",
			RestaurantID: restaurantID,
			Name:         "Administrateur",
			Description:  "Full restaurant administration access.",
			Permissions: []string{
				domain.PermissionRestaurantManage,
				domain.PermissionMenuManage,
				domain.PermissionOrdersManage,
				domain.PermissionBookingsManage,
				domain.PermissionStockManage,
				domain.PermissionReportsRead,
				domain.PermissionStaffManage,
			},
			IsSystem: true,
		},
		{
			ID:           restaurantID + "_role_manager",
			RestaurantID: restaurantID,
			Name:         "Manager",
			Description:  "Operational management access.",
			Permissions: []string{
				domain.PermissionRestaurantRead,
				domain.PermissionMenuManage,
				domain.PermissionOrdersManage,
				domain.PermissionBookingsManage,
				domain.PermissionReportsRead,
			},
			IsSystem: true,
		},
		{
			ID:           restaurantID + "_role_waiter",
			RestaurantID: restaurantID,
			Name:         "Serveur",
			Description:  "POS and table service access.",
			Permissions: []string{
				domain.PermissionRestaurantRead,
				domain.PermissionOrdersManage,
				domain.PermissionBookingsManage,
			},
			IsSystem: true,
		},
		{
			ID:           restaurantID + "_role_kitchen",
			RestaurantID: restaurantID,
			Name:         "Cuisine",
			Description:  "Kitchen order workflow access.",
			Permissions: []string{
				domain.PermissionRestaurantRead,
				domain.PermissionOrdersManage,
			},
			IsSystem: true,
		},
	}
}

func defaultGrades(restaurantID string) []domain.Grade {
	return []domain.Grade{
		{ID: restaurantID + "_grade_owner", RestaurantID: restaurantID, Code: "owner", Name: "Gerant", Description: "Responsable principal du restaurant.", SortOrder: 10, IsSystem: true},
		{ID: restaurantID + "_grade_manager", RestaurantID: restaurantID, Code: "manager", Name: "Manager", Description: "Responsable operationnel.", SortOrder: 20, IsSystem: true},
		{ID: restaurantID + "_grade_cashier", RestaurantID: restaurantID, Code: "cashier", Name: "Caissier", Description: "Gestion de caisse et encaissement.", SortOrder: 30, IsSystem: true},
		{ID: restaurantID + "_grade_waiter", RestaurantID: restaurantID, Code: "waiter", Name: "Serveur", Description: "Service en salle.", SortOrder: 40, IsSystem: true},
		{ID: restaurantID + "_grade_kitchen", RestaurantID: restaurantID, Code: "kitchen", Name: "Cuisine", Description: "Preparation en cuisine.", SortOrder: 50, IsSystem: true},
	}
}

func defaultActivities() []domain.Activity {
	return []domain.Activity{
		{Code: domain.ActivityTableBooking, Name: "Reservations", Description: "Table booking and scheduling.", Enabled: true},
		{Code: domain.ActivityDelivery, Name: "Delivery", Description: "Delivery orders and delivery workflow.", Enabled: true},
		{Code: domain.ActivityPickup, Name: "Click & Collect", Description: "Pickup order workflow.", Enabled: true},
		{Code: domain.ActivityDineIn, Name: "Dine-in", Description: "On-site table ordering.", Enabled: true},
		{Code: domain.ActivityPOS, Name: "POS", Description: "Point of sale and staff ordering.", Enabled: true},
		{Code: domain.ActivityStock, Name: "Stock", Description: "Inventory and stock movements.", Enabled: true},
		{Code: domain.ActivityReports, Name: "Reports", Description: "Sales, operations and staff reporting.", Enabled: true},
		{Code: domain.ActivityPayments, Name: "Payments", Description: "Payment collection and reconciliation.", Enabled: true},
	}
}
