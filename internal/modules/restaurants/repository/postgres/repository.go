package postgres

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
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
	if err := qtx.CreateStaffMember(ctx, toCreateStaffMemberParams(initialAdmin)); err != nil {
		return domain.Restaurant{}, err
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

	rows, err := r.queries.ListStaff(ctx, restaurantID)
	if err != nil {
		return nil, err
	}

	staff := make([]domain.StaffMember, 0, len(rows))
	for _, row := range rows {
		staff = append(staff, toDomainStaffMember(row))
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
	}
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
