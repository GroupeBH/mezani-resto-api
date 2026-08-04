package restaurants

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"

	"mezani-resto-api/internal/platform/httpserver"
	"mezani-resto-api/internal/platform/httpx"
	"mezani-resto-api/internal/platform/jwt"
	"mezani-resto-api/internal/shared/validation"
)

type TokenService interface {
	IssueRestaurantTokens(ctx context.Context, subject jwt.RestaurantSubject) (jwt.TokenPair, error)
	RefreshRestaurantTokens(ctx context.Context, refreshToken string) (jwt.TokenPair, error)
}

type Handler struct {
	service      *Service
	tokenService TokenService
	logger       *slog.Logger
}

func NewHandler(service *Service, tokenService TokenService, logger *slog.Logger) *Handler {
	return &Handler{service: service, tokenService: tokenService, logger: logger}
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
type issueRegistrationCodeResponse struct {
	Code      string              `json:"code"`
	ExpiresAt time.Time           `json:"expires_at"`
	Staff     staffMemberResponse `json:"staff"`
}
type registerOwnerRequest struct {
	Code     string `json:"code"`
	Email    string `json:"email"`
	Username string `json:"username"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
}
type loginRequest struct {
	Phone    string `json:"phone"`
	Password string `json:"password"`
}
type createStaffUserRequest struct {
	RoleID    string `json:"role_id"`
	Role      string `json:"role"`
	GradeID   string `json:"grade_id"`
	Grade     string `json:"grade"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Position  string `json:"position"`
	Email     string `json:"email"`
	Username  string `json:"username"`
	Phone     string `json:"phone"`
	Password  string `json:"password"`
}
type refreshTokensRequest struct {
	RefreshToken string `json:"refresh_token"`
}
type authenticatedStaffResponse struct {
	Staff  staffMemberResponse `json:"staff"`
	Tokens jwt.TokenPair       `json:"tokens"`
}

func (h *Handler) ListPublic(c *gin.Context) {
	h.list(c, ListFilter{Status: StatusActive, Type: c.Query("type"), Search: c.Query("search")})
}
func (h *Handler) ListAdmin(c *gin.Context) {
	h.list(c, ListFilter{Status: c.Query("status"), Type: c.Query("type"), Search: c.Query("search")})
}
func (h *Handler) ListPlatform(c *gin.Context) { h.ListAdmin(c) }

func (h *Handler) list(c *gin.Context, filter ListFilter) {
	restaurants, err := h.service.List(c.Request.Context(), filter)
	if err != nil {
		h.logger.Error("list restaurants failed", "error", err)
		httpx.InternalServerError(c, "could not list restaurants")
		return
	}
	httpx.OK(c, gin.H{"restaurants": toRestaurantResponses(restaurants)})
}

func (h *Handler) GetPublic(c *gin.Context)   { h.get(c) }
func (h *Handler) GetAdmin(c *gin.Context)    { h.get(c) }
func (h *Handler) GetPlatform(c *gin.Context) { h.get(c) }

func (h *Handler) get(c *gin.Context) {
	restaurant, err := h.service.Get(c.Request.Context(), c.Param("restaurant_id"))
	if details, ok := err.(validation.Errors); ok {
		httpx.BadRequest(c, "invalid restaurant request", details)
		return
	}
	if errors.Is(err, ErrRestaurantNotFound) {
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

func (h *Handler) Create(c *gin.Context) {
	var body createRestaurantRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		httpx.BadRequest(c, "invalid request body", map[string]string{"body": err.Error()})
		return
	}
	restaurant, err := h.service.Create(c.Request.Context(), CreateInput{
		Name: body.Name, Slug: body.Slug, Type: body.Type, Description: body.Description,
		Address:      Address{Line1: body.Address.Line1, City: body.Address.City, Country: body.Address.Country, PostalCode: body.Address.PostalCode},
		Contact:      Contact{Email: body.Contact.Email, Phone: body.Contact.Phone},
		InitialAdmin: StaffInput{UserID: body.InitialAdmin.UserID, FirstName: body.InitialAdmin.FirstName, LastName: body.InitialAdmin.LastName, Email: body.InitialAdmin.Email, Phone: body.InitialAdmin.Phone},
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

func (h *Handler) ListRoles(c *gin.Context) {
	roles, err := h.service.ListRoles(c.Request.Context(), c.Param("restaurant_id"))
	if h.handleListError(c, err, "roles") {
		return
	}
	httpx.OK(c, gin.H{"roles": toRoleResponses(roles)})
}

func (h *Handler) ListGrades(c *gin.Context) {
	grades, err := h.service.ListGrades(c.Request.Context(), c.Param("restaurant_id"))
	if h.handleListError(c, err, "grades") {
		return
	}
	httpx.OK(c, gin.H{"grades": toGradeResponses(grades)})
}

func (h *Handler) ListActivities(c *gin.Context) {
	activities, err := h.service.ListActivities(c.Request.Context(), c.Param("restaurant_id"))
	if h.handleListError(c, err, "activities") {
		return
	}
	httpx.OK(c, gin.H{"activities": toActivityResponses(activities)})
}

func (h *Handler) ListStaff(c *gin.Context) {
	staff, err := h.service.ListStaff(c.Request.Context(), c.Param("restaurant_id"))
	if h.handleListError(c, err, "staff") {
		return
	}
	httpx.OK(c, gin.H{"staff": toStaffMemberResponses(staff)})
}

func (h *Handler) handleListError(c *gin.Context, err error, resource string) bool {
	if err == nil {
		return false
	}
	if details, ok := err.(validation.Errors); ok {
		httpx.BadRequest(c, "invalid "+resource+" request", details)
		return true
	}
	if errors.Is(err, ErrRestaurantNotFound) {
		httpx.NotFound(c, "restaurant not found")
		return true
	}
	h.logger.Error("list restaurant "+resource+" failed", "error", err)
	httpx.InternalServerError(c, "could not list restaurant "+resource)
	return true
}

func (h *Handler) AssignStaffRole(c *gin.Context) {
	var body assignStaffRoleRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		httpx.BadRequest(c, "invalid request body", map[string]string{"body": err.Error()})
		return
	}
	member, err := h.service.AssignStaffRole(c.Request.Context(), AssignStaffRoleInput{
		RestaurantID: c.Param("restaurant_id"), UserID: body.UserID, RoleID: body.RoleID,
		FirstName: body.FirstName, LastName: body.LastName, Email: body.Email, Phone: body.Phone,
	})
	if details, ok := err.(validation.Errors); ok {
		httpx.BadRequest(c, "invalid staff role assignment", details)
		return
	}
	if errors.Is(err, ErrRestaurantNotFound) {
		httpx.NotFound(c, "restaurant not found")
		return
	}
	if errors.Is(err, ErrRestaurantRoleNotFound) {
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

func (h *Handler) IssueRegistrationCode(c *gin.Context) {
	output, err := h.service.IssueRegistrationCode(c.Request.Context(), c.Param("restaurant_id"))
	if h.handleAuthError(c, err, "issue registration code failed") {
		return
	}
	httpx.Created(c, issueRegistrationCodeResponse{Code: output.Code, ExpiresAt: output.ExpiresAt, Staff: toStaffMemberResponse(output.Staff)})
}

func (h *Handler) RegisterOwner(c *gin.Context) {
	var body registerOwnerRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		httpx.BadRequest(c, "invalid request body", map[string]string{"body": err.Error()})
		return
	}
	member, err := h.service.RegisterOwner(c.Request.Context(), RegisterOwnerInput{RestaurantID: c.Param("restaurant_id"), Code: body.Code, Email: body.Email, Username: body.Username, Phone: body.Phone, Password: body.Password})
	if h.handleAuthError(c, err, "register restaurant owner failed") {
		return
	}
	h.respondWithTokens(c, member, httpx.Created)
}

func (h *Handler) Login(c *gin.Context) {
	var body loginRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		httpx.BadRequest(c, "invalid request body", map[string]string{"body": err.Error()})
		return
	}
	member, err := h.service.Login(c.Request.Context(), LoginInput{RestaurantID: c.Param("restaurant_id"), Phone: body.Phone, Password: body.Password})
	if h.handleAuthError(c, err, "login restaurant staff failed") {
		return
	}
	h.respondWithTokens(c, member, httpx.OK)
}

func (h *Handler) CreateStaffUser(c *gin.Context) {
	claims, ok := restaurantClaimsFromContext(c)
	if !ok {
		httpx.Unauthorized(c, "missing restaurant auth context")
		return
	}
	var body createStaffUserRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		httpx.BadRequest(c, "invalid request body", map[string]string{"body": err.Error()})
		return
	}
	roleID := body.RoleID
	if roleID == "" {
		roleID = body.Role
	}
	gradeID := body.GradeID
	if gradeID == "" {
		gradeID = body.Grade
	}
	if gradeID == "" {
		gradeID = body.Position
	}
	member, err := h.service.CreateStaffUser(c.Request.Context(), CreateStaffUserInput{
		RestaurantID: c.Param("restaurant_id"), ActorRoleID: claims.RoleID, RoleID: roleID, GradeID: gradeID,
		FirstName: body.FirstName, LastName: body.LastName, Email: body.Email, Username: body.Username, Phone: body.Phone, Password: body.Password,
	})
	if h.handleAuthError(c, err, "create restaurant staff user failed") {
		return
	}
	h.respondWithTokens(c, member, httpx.Created)
}

func (h *Handler) RefreshTokens(c *gin.Context) {
	var body refreshTokensRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		httpx.BadRequest(c, "invalid request body", map[string]string{"body": err.Error()})
		return
	}
	tokens, err := h.tokenService.RefreshRestaurantTokens(c.Request.Context(), body.RefreshToken)
	if err != nil {
		httpx.Unauthorized(c, "invalid refresh token")
		return
	}
	httpx.OK(c, gin.H{"tokens": tokens})
}

func (h *Handler) respondWithTokens(c *gin.Context, member StaffMember, write func(*gin.Context, any)) {
	tokens, err := h.tokenService.IssueRestaurantTokens(c.Request.Context(), jwt.RestaurantSubject{UserID: member.UserID, StaffID: member.ID, RestaurantID: member.RestaurantID, RoleID: member.RoleID, Phone: member.Phone, Username: member.Username})
	if err != nil {
		h.logger.Error("issue restaurant tokens failed", "error", err)
		httpx.InternalServerError(c, "could not issue restaurant tokens")
		return
	}
	write(c, authenticatedStaffResponse{Staff: toStaffMemberResponse(member), Tokens: tokens})
}

func (h *Handler) handleAuthError(c *gin.Context, err error, logMessage string) bool {
	if err == nil {
		return false
	}
	if details, ok := err.(validation.Errors); ok {
		httpx.BadRequest(c, "invalid restaurant auth request", details)
		return true
	}
	switch {
	case errors.Is(err, ErrRestaurantNotFound):
		httpx.NotFound(c, "restaurant not found")
	case errors.Is(err, ErrRestaurantRoleNotFound):
		httpx.NotFound(c, "restaurant role not found")
	case errors.Is(err, ErrRestaurantGradeNotFound):
		httpx.NotFound(c, "restaurant grade not found")
	case errors.Is(err, ErrRegistrationCodeInvalid):
		httpx.Unauthorized(c, "invalid or expired registration code")
	case errors.Is(err, ErrInvalidCredentials):
		httpx.Unauthorized(c, "invalid credentials")
	case errors.Is(err, ErrForbidden):
		httpx.Forbidden(c, "not allowed to manage restaurant users")
	case errors.Is(err, ErrRestaurantUserAlreadyExists):
		httpx.BadRequest(c, "restaurant user already exists", nil)
	case errors.Is(err, ErrRestaurantUserAlreadyRegistered):
		httpx.BadRequest(c, "restaurant user already registered", nil)
	default:
		h.logger.Error(logMessage, "error", err)
		httpx.InternalServerError(c, "restaurant auth failed")
	}
	return true
}

func restaurantClaimsFromContext(c *gin.Context) (jwt.RestaurantClaims, bool) {
	raw, ok := c.Get(httpserver.RestaurantClaimsContextKey)
	if !ok {
		return jwt.RestaurantClaims{}, false
	}
	claims, ok := raw.(jwt.RestaurantClaims)
	return claims, ok
}

func toRestaurantResponses(items []Restaurant) []restaurantResponse {
	result := make([]restaurantResponse, 0, len(items))
	for _, item := range items {
		result = append(result, toRestaurantResponse(item))
	}
	return result
}
func toRestaurantResponse(item Restaurant) restaurantResponse {
	return restaurantResponse{ID: item.ID, OwnerID: item.OwnerID, Name: item.Name, Slug: item.Slug, Type: item.Type, Description: item.Description, Address: addressResponse{Line1: item.Address.Line1, City: item.Address.City, Country: item.Address.Country, PostalCode: item.Address.PostalCode}, Contact: contactResponse{Email: item.Contact.Email, Phone: item.Contact.Phone}, Status: item.Status}
}
func toRoleResponses(items []Role) []roleResponse {
	result := make([]roleResponse, 0, len(items))
	for _, item := range items {
		result = append(result, roleResponse{ID: item.ID, RestaurantID: item.RestaurantID, Name: item.Name, Description: item.Description, Permissions: item.Permissions, IsSystem: item.IsSystem})
	}
	return result
}
func toGradeResponses(items []Grade) []gradeResponse {
	result := make([]gradeResponse, 0, len(items))
	for _, item := range items {
		result = append(result, gradeResponse{ID: item.ID, RestaurantID: item.RestaurantID, Code: item.Code, Name: item.Name, Description: item.Description, SortOrder: item.SortOrder, IsSystem: item.IsSystem})
	}
	return result
}
func toActivityResponses(items []Activity) []activityResponse {
	result := make([]activityResponse, 0, len(items))
	for _, item := range items {
		result = append(result, activityResponse{Code: item.Code, Name: item.Name, Description: item.Description, Enabled: item.Enabled})
	}
	return result
}
func toStaffMemberResponses(items []StaffMember) []staffMemberResponse {
	result := make([]staffMemberResponse, 0, len(items))
	for _, item := range items {
		result = append(result, toStaffMemberResponse(item))
	}
	return result
}
func toStaffMemberResponse(item StaffMember) staffMemberResponse {
	position := item.GradeName
	if position == "" {
		position = item.GradeID
	}
	return staffMemberResponse{ID: item.ID, RestaurantID: item.RestaurantID, UserID: item.UserID, RoleID: item.RoleID, GradeID: item.GradeID, FirstName: item.FirstName, LastName: item.LastName, Position: position, Email: item.Email, Username: item.Username, Phone: item.Phone, Status: item.Status}
}
