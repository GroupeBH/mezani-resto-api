package restauranthttp

import (
	"context"
	"errors"
	"log/slog"

	"github.com/gin-gonic/gin"

	"mezani-resto-api/internal/modules/restaurants/domain"
	"mezani-resto-api/internal/modules/restaurants/usecase"
	"mezani-resto-api/internal/platform/httpx"
	"mezani-resto-api/internal/shared/validation"
)

type listRestaurantsUseCase interface {
	Execute(ctx context.Context, filter usecase.ListRestaurantsFilter) ([]domain.Restaurant, error)
}

type getRestaurantUseCase interface {
	Execute(ctx context.Context, input usecase.GetRestaurantInput) (domain.Restaurant, error)
}

type createRestaurantUseCase interface {
	Execute(ctx context.Context, input usecase.CreateRestaurantInput) (domain.Restaurant, error)
}

type listRolesUseCase interface {
	Execute(ctx context.Context, input usecase.ListRolesInput) ([]domain.Role, error)
}

type listGradesUseCase interface {
	Execute(ctx context.Context, input usecase.ListGradesInput) ([]domain.Grade, error)
}

type listActivitiesUseCase interface {
	Execute(ctx context.Context, input usecase.ListActivitiesInput) ([]domain.Activity, error)
}

type listStaffUseCase interface {
	Execute(ctx context.Context, input usecase.ListStaffInput) ([]domain.StaffMember, error)
}

type assignStaffRoleUseCase interface {
	Execute(ctx context.Context, input usecase.AssignStaffRoleInput) (domain.StaffMember, error)
}

type issueRegistrationCodeUseCase interface {
	Execute(ctx context.Context, input usecase.IssueRegistrationCodeInput) (usecase.IssueRegistrationCodeOutput, error)
}

type registerOwnerUseCase interface {
	Execute(ctx context.Context, input usecase.RegisterOwnerInput) (domain.StaffMember, error)
}

type loginStaffUseCase interface {
	Execute(ctx context.Context, input usecase.LoginStaffInput) (domain.StaffMember, error)
}

type createStaffUserUseCase interface {
	Execute(ctx context.Context, input usecase.CreateStaffUserInput) (domain.StaffMember, error)
}

type Handler struct {
	listRestaurants       listRestaurantsUseCase
	getRestaurant         getRestaurantUseCase
	createRestaurant      createRestaurantUseCase
	listRoles             listRolesUseCase
	listGrades            listGradesUseCase
	listActivities        listActivitiesUseCase
	listStaff             listStaffUseCase
	assignStaffRole       assignStaffRoleUseCase
	issueRegistrationCode issueRegistrationCodeUseCase
	registerOwner         registerOwnerUseCase
	loginStaff            loginStaffUseCase
	createStaffUser       createStaffUserUseCase
	tokenService          restaurantTokenService
	logger                *slog.Logger
}

func NewHandler(
	listRestaurants listRestaurantsUseCase,
	getRestaurant getRestaurantUseCase,
	createRestaurant createRestaurantUseCase,
	listRoles listRolesUseCase,
	listGrades listGradesUseCase,
	listActivities listActivitiesUseCase,
	listStaff listStaffUseCase,
	assignStaffRole assignStaffRoleUseCase,
	issueRegistrationCode issueRegistrationCodeUseCase,
	registerOwner registerOwnerUseCase,
	loginStaff loginStaffUseCase,
	createStaffUser createStaffUserUseCase,
	tokenService restaurantTokenService,
	logger *slog.Logger,
) Handler {
	return Handler{
		listRestaurants:       listRestaurants,
		getRestaurant:         getRestaurant,
		createRestaurant:      createRestaurant,
		listRoles:             listRoles,
		listGrades:            listGrades,
		listActivities:        listActivities,
		listStaff:             listStaff,
		assignStaffRole:       assignStaffRole,
		issueRegistrationCode: issueRegistrationCode,
		registerOwner:         registerOwner,
		loginStaff:            loginStaff,
		createStaffUser:       createStaffUser,
		tokenService:          tokenService,
		logger:                logger,
	}
}

func (h Handler) RegisterAuthRoutes(router gin.IRoutes) {
	router.POST("/restaurants/:restaurant_id/auth/register", h.RegisterOwner)
	router.POST("/restaurants/:restaurant_id/auth/login", h.LoginStaff)
	router.POST("/restaurants/auth/refresh", h.RefreshRestaurantTokens)
}

func (h Handler) RegisterClientRoutes(router gin.IRoutes) {
	router.GET("/restaurants", h.ListPublic)
	router.GET("/restaurants/:restaurant_id", h.GetPublic)
}

func (h Handler) RegisterAdminRoutes(router gin.IRoutes) {
	router.GET("/restaurants", h.ListAdmin)
	router.GET("/restaurants/:restaurant_id", h.GetAdmin)
	router.GET("/restaurants/:restaurant_id/roles", h.ListRoles)
	router.GET("/restaurants/:restaurant_id/grades", h.ListGrades)
	router.GET("/restaurants/:restaurant_id/activities", h.ListActivities)
	router.GET("/restaurants/:restaurant_id/staff", h.ListStaff)
	router.POST("/restaurants/:restaurant_id/staff", h.AssignStaffRole)
}

func (h Handler) RegisterPlatformRoutes(router gin.IRoutes) {
	router.GET("/restaurants", h.ListPlatform)
	router.POST("/restaurants", h.Create)
	router.GET("/restaurants/:restaurant_id", h.GetPlatform)
	router.POST("/restaurants/:restaurant_id/auth/registration-codes", h.IssueRegistrationCode)
}

func (h Handler) RegisterRestaurantRoutes(router gin.IRoutes) {
	router.GET("/restaurants/:restaurant_id/grades", h.ListGrades)
	router.POST("/restaurants/:restaurant_id/users", h.CreateStaffUser)
}

type restaurantResponse struct {
	ID          string          `json:"id"`
	OwnerID     string          `json:"owner_id,omitempty"`
	Name        string          `json:"name"`
	Slug        string          `json:"slug"`
	Type        string          `json:"type"`
	Description string          `json:"description"`
	Address     addressResponse `json:"address"`
	Contact     contactResponse `json:"contact"`
	Status      string          `json:"status"`
}

type addressResponse struct {
	Line1      string `json:"line1"`
	City       string `json:"city"`
	Country    string `json:"country"`
	PostalCode string `json:"postal_code,omitempty"`
}

type contactResponse struct {
	Email string `json:"email"`
	Phone string `json:"phone"`
}

type createRestaurantRequest struct {
	Name         string              `json:"name"`
	Slug         string              `json:"slug"`
	Type         string              `json:"type"`
	Description  string              `json:"description"`
	Address      addressRequest      `json:"address"`
	Contact      contactRequest      `json:"contact"`
	InitialAdmin initialAdminRequest `json:"initial_admin"`
}

type addressRequest struct {
	Line1      string `json:"line1"`
	City       string `json:"city"`
	Country    string `json:"country"`
	PostalCode string `json:"postal_code"`
}

type contactRequest struct {
	Email string `json:"email"`
	Phone string `json:"phone"`
}

type initialAdminRequest struct {
	UserID    string `json:"user_id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
}

type roleResponse struct {
	ID           string   `json:"id"`
	RestaurantID string   `json:"restaurant_id"`
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	Permissions  []string `json:"permissions"`
	IsSystem     bool     `json:"is_system"`
}

type gradeResponse struct {
	ID           string `json:"id"`
	RestaurantID string `json:"restaurant_id"`
	Code         string `json:"code"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	SortOrder    int    `json:"sort_order"`
	IsSystem     bool   `json:"is_system"`
}

type activityResponse struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
}

type staffMemberResponse struct {
	ID           string `json:"id"`
	RestaurantID string `json:"restaurant_id"`
	UserID       string `json:"user_id"`
	RoleID       string `json:"role_id"`
	GradeID      string `json:"grade_id,omitempty"`
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name"`
	Position     string `json:"position,omitempty"`
	Email        string `json:"email,omitempty"`
	Username     string `json:"username,omitempty"`
	Phone        string `json:"phone"`
	Status       string `json:"status"`
}

type assignStaffRoleRequest struct {
	UserID    string `json:"user_id"`
	RoleID    string `json:"role_id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
}

func (h Handler) ListPublic(c *gin.Context) {
	h.list(c, usecase.ListRestaurantsFilter{
		Status: domain.StatusActive,
		Type:   c.Query("type"),
		Search: c.Query("search"),
	})
}

func (h Handler) ListAdmin(c *gin.Context) {
	h.list(c, usecase.ListRestaurantsFilter{
		Status: c.Query("status"),
		Type:   c.Query("type"),
		Search: c.Query("search"),
	})
}

func (h Handler) ListPlatform(c *gin.Context) {
	h.ListAdmin(c)
}

func (h Handler) list(c *gin.Context, filter usecase.ListRestaurantsFilter) {
	restaurants, err := h.listRestaurants.Execute(c.Request.Context(), filter)
	if err != nil {
		h.logger.Error("list restaurants failed", "error", err)
		httpx.InternalServerError(c, "could not list restaurants")
		return
	}

	httpx.OK(c, gin.H{"restaurants": toRestaurantResponses(restaurants)})
}

func (h Handler) GetPublic(c *gin.Context) {
	h.get(c)
}

func (h Handler) GetAdmin(c *gin.Context) {
	h.get(c)
}

func (h Handler) GetPlatform(c *gin.Context) {
	h.get(c)
}

func (h Handler) get(c *gin.Context) {
	restaurant, err := h.getRestaurant.Execute(c.Request.Context(), usecase.GetRestaurantInput{
		RestaurantID: c.Param("restaurant_id"),
	})
	if details, ok := err.(validation.Errors); ok {
		httpx.BadRequest(c, "invalid restaurant request", details)
		return
	}
	if errors.Is(err, usecase.ErrRestaurantNotFound) {
		httpx.NotFound(c, "restaurant not found")
		return
	}
	if err != nil {
		h.logger.Error("get restaurant failed", "error", err)
		httpx.InternalServerError(c, "could not get restaurant")
		return
	}

	httpx.OK(c, toRestaurantResponse(restaurant))
}

func (h Handler) Create(c *gin.Context) {
	var body createRestaurantRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		httpx.BadRequest(c, "invalid request body", map[string]string{"body": err.Error()})
		return
	}

	restaurant, err := h.createRestaurant.Execute(c.Request.Context(), usecase.CreateRestaurantInput{
		Name:        body.Name,
		Slug:        body.Slug,
		Type:        body.Type,
		Description: body.Description,
		Address: domain.Address{
			Line1:      body.Address.Line1,
			City:       body.Address.City,
			Country:    body.Address.Country,
			PostalCode: body.Address.PostalCode,
		},
		Contact: domain.Contact{
			Email: body.Contact.Email,
			Phone: body.Contact.Phone,
		},
		InitialAdmin: usecase.StaffInput{
			UserID:    body.InitialAdmin.UserID,
			FirstName: body.InitialAdmin.FirstName,
			LastName:  body.InitialAdmin.LastName,
			Email:     body.InitialAdmin.Email,
			Phone:     body.InitialAdmin.Phone,
		},
	})
	if details, ok := err.(validation.Errors); ok {
		httpx.BadRequest(c, "invalid restaurant", details)
		return
	}
	if err != nil {
		h.logger.Error("create restaurant failed", "error", err)
		httpx.InternalServerError(c, "could not create restaurant")
		return
	}

	httpx.Created(c, toRestaurantResponse(restaurant))
}

func (h Handler) ListRoles(c *gin.Context) {
	roles, err := h.listRoles.Execute(c.Request.Context(), usecase.ListRolesInput{
		RestaurantID: c.Param("restaurant_id"),
	})
	if details, ok := err.(validation.Errors); ok {
		httpx.BadRequest(c, "invalid roles request", details)
		return
	}
	if errors.Is(err, usecase.ErrRestaurantNotFound) {
		httpx.NotFound(c, "restaurant not found")
		return
	}
	if err != nil {
		h.logger.Error("list restaurant roles failed", "error", err)
		httpx.InternalServerError(c, "could not list restaurant roles")
		return
	}

	httpx.OK(c, gin.H{"roles": toRoleResponses(roles)})
}

func (h Handler) ListGrades(c *gin.Context) {
	grades, err := h.listGrades.Execute(c.Request.Context(), usecase.ListGradesInput{
		RestaurantID: c.Param("restaurant_id"),
	})
	if details, ok := err.(validation.Errors); ok {
		httpx.BadRequest(c, "invalid grades request", details)
		return
	}
	if errors.Is(err, usecase.ErrRestaurantNotFound) {
		httpx.NotFound(c, "restaurant not found")
		return
	}
	if err != nil {
		h.logger.Error("list restaurant grades failed", "error", err)
		httpx.InternalServerError(c, "could not list restaurant grades")
		return
	}

	httpx.OK(c, gin.H{"grades": toGradeResponses(grades)})
}

func (h Handler) ListActivities(c *gin.Context) {
	activities, err := h.listActivities.Execute(c.Request.Context(), usecase.ListActivitiesInput{
		RestaurantID: c.Param("restaurant_id"),
	})
	if details, ok := err.(validation.Errors); ok {
		httpx.BadRequest(c, "invalid activities request", details)
		return
	}
	if errors.Is(err, usecase.ErrRestaurantNotFound) {
		httpx.NotFound(c, "restaurant not found")
		return
	}
	if err != nil {
		h.logger.Error("list restaurant activities failed", "error", err)
		httpx.InternalServerError(c, "could not list restaurant activities")
		return
	}

	httpx.OK(c, gin.H{"activities": toActivityResponses(activities)})
}

func (h Handler) ListStaff(c *gin.Context) {
	staff, err := h.listStaff.Execute(c.Request.Context(), usecase.ListStaffInput{
		RestaurantID: c.Param("restaurant_id"),
	})
	if details, ok := err.(validation.Errors); ok {
		httpx.BadRequest(c, "invalid staff request", details)
		return
	}
	if errors.Is(err, usecase.ErrRestaurantNotFound) {
		httpx.NotFound(c, "restaurant not found")
		return
	}
	if err != nil {
		h.logger.Error("list restaurant staff failed", "error", err)
		httpx.InternalServerError(c, "could not list restaurant staff")
		return
	}

	httpx.OK(c, gin.H{"staff": toStaffMemberResponses(staff)})
}

func (h Handler) AssignStaffRole(c *gin.Context) {
	var body assignStaffRoleRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		httpx.BadRequest(c, "invalid request body", map[string]string{"body": err.Error()})
		return
	}

	member, err := h.assignStaffRole.Execute(c.Request.Context(), usecase.AssignStaffRoleInput{
		RestaurantID: c.Param("restaurant_id"),
		UserID:       body.UserID,
		RoleID:       body.RoleID,
		FirstName:    body.FirstName,
		LastName:     body.LastName,
		Email:        body.Email,
		Phone:        body.Phone,
	})
	if details, ok := err.(validation.Errors); ok {
		httpx.BadRequest(c, "invalid staff role assignment", details)
		return
	}
	if errors.Is(err, usecase.ErrRestaurantNotFound) {
		httpx.NotFound(c, "restaurant not found")
		return
	}
	if errors.Is(err, usecase.ErrRestaurantRoleNotFound) {
		httpx.NotFound(c, "restaurant role not found")
		return
	}
	if err != nil {
		h.logger.Error("assign staff role failed", "error", err)
		httpx.InternalServerError(c, "could not assign staff role")
		return
	}

	httpx.Created(c, toStaffMemberResponse(member))
}

func toRestaurantResponses(restaurants []domain.Restaurant) []restaurantResponse {
	responses := make([]restaurantResponse, 0, len(restaurants))
	for _, restaurant := range restaurants {
		responses = append(responses, toRestaurantResponse(restaurant))
	}
	return responses
}

func toRestaurantResponse(restaurant domain.Restaurant) restaurantResponse {
	return restaurantResponse{
		ID:          restaurant.ID,
		OwnerID:     restaurant.OwnerID,
		Name:        restaurant.Name,
		Slug:        restaurant.Slug,
		Type:        restaurant.Type,
		Description: restaurant.Description,
		Address: addressResponse{
			Line1:      restaurant.Address.Line1,
			City:       restaurant.Address.City,
			Country:    restaurant.Address.Country,
			PostalCode: restaurant.Address.PostalCode,
		},
		Contact: contactResponse{
			Email: restaurant.Contact.Email,
			Phone: restaurant.Contact.Phone,
		},
		Status: restaurant.Status,
	}
}

func toRoleResponses(roles []domain.Role) []roleResponse {
	responses := make([]roleResponse, 0, len(roles))
	for _, role := range roles {
		responses = append(responses, roleResponse{
			ID:           role.ID,
			RestaurantID: role.RestaurantID,
			Name:         role.Name,
			Description:  role.Description,
			Permissions:  role.Permissions,
			IsSystem:     role.IsSystem,
		})
	}
	return responses
}

func toGradeResponses(grades []domain.Grade) []gradeResponse {
	responses := make([]gradeResponse, 0, len(grades))
	for _, grade := range grades {
		responses = append(responses, gradeResponse{
			ID:           grade.ID,
			RestaurantID: grade.RestaurantID,
			Code:         grade.Code,
			Name:         grade.Name,
			Description:  grade.Description,
			SortOrder:    grade.SortOrder,
			IsSystem:     grade.IsSystem,
		})
	}
	return responses
}

func toActivityResponses(activities []domain.Activity) []activityResponse {
	responses := make([]activityResponse, 0, len(activities))
	for _, activity := range activities {
		responses = append(responses, activityResponse{
			Code:        activity.Code,
			Name:        activity.Name,
			Description: activity.Description,
			Enabled:     activity.Enabled,
		})
	}
	return responses
}

func toStaffMemberResponses(staff []domain.StaffMember) []staffMemberResponse {
	responses := make([]staffMemberResponse, 0, len(staff))
	for _, member := range staff {
		responses = append(responses, toStaffMemberResponse(member))
	}
	return responses
}

func toStaffMemberResponse(member domain.StaffMember) staffMemberResponse {
	position := member.GradeName
	if position == "" {
		position = member.GradeID
	}

	return staffMemberResponse{
		ID:           member.ID,
		RestaurantID: member.RestaurantID,
		UserID:       member.UserID,
		RoleID:       member.RoleID,
		GradeID:      member.GradeID,
		FirstName:    member.FirstName,
		LastName:     member.LastName,
		Position:     position,
		Email:        member.Email,
		Username:     member.Username,
		Phone:        member.Phone,
		Status:       member.Status,
	}
}
