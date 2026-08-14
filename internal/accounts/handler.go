package accounts

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"mezani-resto-api/internal/platform/httpserver"
	"mezani-resto-api/internal/platform/httpx"
	"mezani-resto-api/internal/platform/jwt"
	"mezani-resto-api/internal/shared/validation"
)

type TokenService interface {
	IssueAccountTokens(ctx context.Context, subject jwt.AccountSubject) (jwt.TokenPair, error)
	RefreshAccountTokens(ctx context.Context, refreshToken string) (jwt.TokenPair, error)
}

type Handler struct {
	service        *Service
	tokens         TokenService
	logger         *slog.Logger
	paymentSandbox bool
}

func NewHandler(service *Service, tokens TokenService, logger *slog.Logger) *Handler {
	return &Handler{service: service, tokens: tokens, logger: logger}
}

func (h *Handler) EnablePaymentSandbox() {
	h.paymentSandbox = true
}

type validateActivationRequest struct {
	Key   string `json:"key"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

type registerRequest struct {
	Key              string `json:"key"`
	Name             string `json:"name"`
	FirstName        string `json:"first_name"`
	LastName         string `json:"last_name"`
	Email            string `json:"email"`
	Phone            string `json:"phone"`
	Username         string `json:"username"`
	Password         string `json:"password"`
	OrganizationName string `json:"organization_name"`
}

type loginRequest struct {
	Identifier string `json:"identifier"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	Password   string `json:"password"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type issueActivationKeyRequest struct {
	OrganizationID    string     `json:"organization_id"`
	AssignedEmail     string     `json:"assigned_email"`
	AssignedPhone     string     `json:"assigned_phone"`
	AssignedRole      string     `json:"assigned_role"`
	Permissions       []string   `json:"permissions"`
	MaxUses           int        `json:"max_uses"`
	MaxEstablishments *int       `json:"max_establishments"`
	ExpiresAt         *time.Time `json:"expires_at"`
}

type updateOrganizationRequest struct {
	Status            *string `json:"status"`
	MaxEstablishments *int    `json:"max_establishments"`
}

type createEstablishmentRequest struct {
	Name                string   `json:"name"`
	Type                string   `json:"type"`
	Slug                string   `json:"slug"`
	Phone               string   `json:"phone"`
	Email               string   `json:"email"`
	Address             string   `json:"address"`
	Commune             string   `json:"commune"`
	District            string   `json:"district"`
	City                string   `json:"city"`
	Country             string   `json:"country"`
	LogoURL             string   `json:"logo_url"`
	PrimaryCurrency     string   `json:"primary_currency"`
	AcceptedCurrencies  []string `json:"accepted_currencies"`
	ExchangeRate        *float64 `json:"exchange_rate"`
	Timezone            string   `json:"timezone"`
	PaymentMethods      []string `json:"payment_methods"`
	OperationalFeatures []string `json:"operational_features"`
}

type updateEstablishmentRequest struct {
	Name                *string   `json:"name"`
	Type                *string   `json:"type"`
	Slug                *string   `json:"slug"`
	Phone               *string   `json:"phone"`
	Email               *string   `json:"email"`
	Address             *string   `json:"address"`
	Commune             *string   `json:"commune"`
	District            *string   `json:"district"`
	City                *string   `json:"city"`
	Country             *string   `json:"country"`
	LogoURL             *string   `json:"logo_url"`
	PrimaryCurrency     *string   `json:"primary_currency"`
	AcceptedCurrencies  *[]string `json:"accepted_currencies"`
	ExchangeRate        *float64  `json:"exchange_rate"`
	Timezone            *string   `json:"timezone"`
	PaymentMethods      *[]string `json:"payment_methods"`
	OperationalFeatures *[]string `json:"operational_features"`
	Status              *string   `json:"status"`
}

type addMemberRequest struct {
	UserID      string   `json:"user_id"`
	FirstName   string   `json:"first_name"`
	LastName    string   `json:"last_name"`
	Email       string   `json:"email"`
	Phone       string   `json:"phone"`
	Role        string   `json:"role"`
	Permissions []string `json:"permissions"`
}

type updateMemberRequest struct {
	Role        *string   `json:"role"`
	Permissions *[]string `json:"permissions"`
	Status      *string   `json:"status"`
}

func (h *Handler) ValidateActivation(c *gin.Context) {
	var body validateActivationRequest
	if !bindJSON(c, &body) {
		return
	}
	result, err := h.service.ValidateActivation(c.Request.Context(), ValidateActivationInput{Key: body.Key, Email: body.Email, Phone: body.Phone})
	if h.handleError(c, err, "validate activation key") {
		return
	}
	response := gin.H{"valid": result.Valid, "organization_id": result.OrganizationID, "max_establishments": result.MaxEstablishments, "role": result.Role}
	if result.Plan != nil {
		response["plan"] = subscriptionPlanResponseFrom(*result.Plan)
	}
	httpx.OK(c, response)
}

func (h *Handler) Register(c *gin.Context) {
	var body registerRequest
	if !bindJSON(c, &body) {
		return
	}
	registration, err := h.service.Register(c.Request.Context(), RegisterInput{
		Key: body.Key, Name: body.Name, FirstName: body.FirstName, LastName: body.LastName, Email: body.Email,
		Phone: body.Phone, Username: body.Username, Password: body.Password, OrganizationName: body.OrganizationName,
	})
	if h.handleError(c, err, "register with activation key") {
		return
	}
	h.respondSession(c, registration, http.StatusCreated)
}

func (h *Handler) Login(c *gin.Context) {
	var body loginRequest
	if !bindJSON(c, &body) {
		return
	}
	identifier := body.Identifier
	if identifier == "" {
		identifier = body.Email
	}
	if identifier == "" {
		identifier = body.Phone
	}
	registration, err := h.service.Login(c.Request.Context(), LoginInput{Identifier: identifier, Password: body.Password})
	if h.handleError(c, err, "account login") {
		return
	}
	h.respondSession(c, registration, http.StatusOK)
}

func (h *Handler) Refresh(c *gin.Context) {
	var body refreshRequest
	if !bindJSON(c, &body) {
		return
	}
	tokens, err := h.tokens.RefreshAccountTokens(c.Request.Context(), body.RefreshToken)
	if err != nil {
		httpx.Unauthorized(c, "invalid refresh token")
		return
	}
	httpx.OK(c, gin.H{"tokens": tokens})
}

func (h *Handler) CurrentOrganization(c *gin.Context) {
	claims, ok := accountClaims(c)
	if !ok {
		return
	}
	organization, membership, err := h.service.CurrentOrganization(c.Request.Context(), claims.Subject, claims.OrganizationID)
	if h.handleError(c, err, "get current organization") {
		return
	}
	establishments, err := h.service.ListEstablishments(c.Request.Context(), claims.Subject, claims.OrganizationID)
	if h.handleError(c, err, "count organization establishments") {
		return
	}
	entitlement, err := h.service.CurrentSubscription(c.Request.Context(), claims.Subject, claims.OrganizationID)
	if h.handleError(c, err, "get organization subscription") {
		return
	}
	canCreate := organization.Status != StatusSuspended && entitlement.IsActive(h.service.now()) && HasPermission(membership.Permissions, PermissionEstablishmentCreate)
	if entitlement.MaxEstablishments != nil && len(establishments) >= *entitlement.MaxEstablishments {
		canCreate = false
	}
	httpx.OK(c, gin.H{"organization": organizationResponseFrom(organization), "membership": organizationMembershipResponseFrom(membership), "subscription": subscriptionEntitlementResponseFrom(entitlement), "can_create_establishment": canCreate, "establishment_count": len(establishments)})
}

func (h *Handler) ListEstablishments(c *gin.Context) {
	claims, ok := accountClaims(c)
	if !ok {
		return
	}
	items, err := h.service.ListEstablishments(c.Request.Context(), claims.Subject, claims.OrganizationID)
	if h.handleError(c, err, "list establishments") {
		return
	}
	responses := make([]establishmentResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, establishmentResponseFrom(item))
	}
	httpx.OK(c, gin.H{"establishments": responses})
}

func (h *Handler) CreateEstablishment(c *gin.Context) {
	claims, ok := accountClaims(c)
	if !ok {
		return
	}
	var body createEstablishmentRequest
	if !bindJSON(c, &body) {
		return
	}
	item, err := h.service.CreateEstablishment(c.Request.Context(), claims.Subject, claims.OrganizationID, CreateEstablishmentInput(body))
	if h.handleError(c, err, "create establishment") {
		return
	}
	httpx.Created(c, establishmentResponseFrom(item))
}

func (h *Handler) GetEstablishment(c *gin.Context) {
	claims, ok := accountClaims(c)
	if !ok {
		return
	}
	item, err := h.service.GetEstablishment(c.Request.Context(), claims.Subject, claims.OrganizationID, c.Param("id"))
	if h.handleError(c, err, "get establishment") {
		return
	}
	httpx.OK(c, establishmentResponseFrom(item))
}

func (h *Handler) UpdateEstablishment(c *gin.Context) {
	claims, ok := accountClaims(c)
	if !ok {
		return
	}
	var body updateEstablishmentRequest
	if !bindJSON(c, &body) {
		return
	}
	var exchangeRate **float64
	if body.ExchangeRate != nil {
		exchangeRate = &body.ExchangeRate
	}
	item, err := h.service.UpdateEstablishment(c.Request.Context(), claims.Subject, claims.OrganizationID, c.Param("id"), UpdateEstablishmentInput{
		Name: body.Name, Type: body.Type, Slug: body.Slug, Phone: body.Phone, Email: body.Email, Address: body.Address,
		Commune: body.Commune, District: body.District, City: body.City, Country: body.Country, LogoURL: body.LogoURL,
		PrimaryCurrency: body.PrimaryCurrency, AcceptedCurrencies: body.AcceptedCurrencies, ExchangeRate: exchangeRate,
		Timezone: body.Timezone, PaymentMethods: body.PaymentMethods, OperationalFeatures: body.OperationalFeatures, Status: body.Status,
	})
	if h.handleError(c, err, "update establishment") {
		return
	}
	httpx.OK(c, establishmentResponseFrom(item))
}

func (h *Handler) ArchiveEstablishment(c *gin.Context) {
	claims, ok := accountClaims(c)
	if !ok {
		return
	}
	err := h.service.ArchiveEstablishment(c.Request.Context(), claims.Subject, claims.OrganizationID, c.Param("id"))
	if h.handleError(c, err, "archive establishment") {
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListMembers(c *gin.Context) {
	claims, ok := accountClaims(c)
	if !ok {
		return
	}
	items, err := h.service.ListMembers(c.Request.Context(), claims.Subject, claims.OrganizationID, c.Param("id"))
	if h.handleError(c, err, "list establishment members") {
		return
	}
	responses := make([]membershipResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, membershipResponseFrom(item))
	}
	httpx.OK(c, gin.H{"members": responses})
}

func (h *Handler) AddMember(c *gin.Context) {
	claims, ok := accountClaims(c)
	if !ok {
		return
	}
	var body addMemberRequest
	if !bindJSON(c, &body) {
		return
	}
	item, err := h.service.AddMember(c.Request.Context(), claims.Subject, claims.OrganizationID, c.Param("id"), AddMemberInput(body))
	if h.handleError(c, err, "add establishment member") {
		return
	}
	httpx.Created(c, membershipResponseFrom(item))
}

func (h *Handler) UpdateMember(c *gin.Context) {
	claims, ok := accountClaims(c)
	if !ok {
		return
	}
	var body updateMemberRequest
	if !bindJSON(c, &body) {
		return
	}
	item, err := h.service.UpdateMember(c.Request.Context(), claims.Subject, claims.OrganizationID, c.Param("id"), c.Param("membership_id"), UpdateMemberInput(body))
	if h.handleError(c, err, "update establishment member") {
		return
	}
	httpx.OK(c, membershipResponseFrom(item))
}

func (h *Handler) RemoveMember(c *gin.Context) {
	claims, ok := accountClaims(c)
	if !ok {
		return
	}
	err := h.service.RemoveMember(c.Request.Context(), claims.Subject, claims.OrganizationID, c.Param("id"), c.Param("membership_id"))
	if h.handleError(c, err, "remove establishment member") {
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) IssueActivationKey(c *gin.Context) {
	var body issueActivationKeyRequest
	if !bindJSON(c, &body) {
		return
	}
	issued, err := h.service.IssueActivationKey(c.Request.Context(), IssueActivationKeyInput(body))
	if h.handleError(c, err, "issue activation key") {
		return
	}
	httpx.Created(c, gin.H{
		"id": issued.ActivationKey.ID, "key": issued.Key, "organization_id": issued.ActivationKey.OrganizationID,
		"assigned_role": issued.ActivationKey.AssignedRole, "max_uses": issued.ActivationKey.MaxUses,
		"max_establishments": issued.ActivationKey.MaxEstablishments, "expires_at": issued.ActivationKey.ExpiresAt,
		"status": issued.ActivationKey.Status, "created_at": issued.ActivationKey.CreatedAt,
	})
}

func (h *Handler) RevokeActivationKey(c *gin.Context) {
	if h.handleError(c, h.service.RevokeActivationKey(c.Request.Context(), c.Param("key_id")), "revoke activation key") {
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) UpdateOrganization(c *gin.Context) {
	var body updateOrganizationRequest
	if !bindJSON(c, &body) {
		return
	}
	organization, err := h.service.UpdateOrganization(c.Request.Context(), c.Param("organization_id"), UpdateOrganizationInput{
		Status: body.Status, MaxEstablishments: body.MaxEstablishments,
	})
	if h.handleError(c, err, "update organization") {
		return
	}
	httpx.OK(c, organizationResponseFrom(organization))
}

func (h *Handler) respondSession(c *gin.Context, registration Registration, status int) {
	tokens, err := h.tokens.IssueAccountTokens(c.Request.Context(), jwt.AccountSubject{
		UserID: registration.User.ID, OrganizationID: registration.Organization.ID, Role: registration.OrganizationMembership.Role,
		Email: registration.User.Email, Phone: registration.User.Phone,
	})
	if err != nil {
		h.logger.Error("issue account tokens", "error", err)
		httpx.InternalServerError(c, "could not open account session")
		return
	}
	c.JSON(status, gin.H{
		"user": userResponseFrom(registration.User), "organization": organizationResponseFrom(registration.Organization),
		"organization_membership": organizationMembershipResponseFrom(registration.OrganizationMembership), "tokens": tokens,
	})
}

func (h *Handler) handleError(c *gin.Context, err error, operation string) bool {
	if err == nil {
		return false
	}
	if details, ok := err.(validation.Errors); ok {
		httpx.BadRequest(c, "invalid request", details)
		return true
	}
	switch {
	case activationError(err):
		httpx.Unauthorized(c, err.Error())
	case errors.Is(err, ErrInvalidCredentials):
		httpx.Unauthorized(c, "invalid credentials")
	case errors.Is(err, ErrForbidden), errors.Is(err, ErrOrganizationSuspended), errors.Is(err, ErrSubscriptionInactive), errors.Is(err, ErrSubscriptionPaymentRequired):
		httpx.Forbidden(c, err.Error())
	case errors.Is(err, ErrEstablishmentLimitReached), errors.Is(err, ErrConflict), errors.Is(err, ErrSubscriptionPlanInactive):
		httpx.Conflict(c, err.Error())
	case errors.Is(err, ErrOrganizationNotFound), errors.Is(err, ErrEstablishmentNotFound), errors.Is(err, ErrMembershipNotFound), errors.Is(err, ErrUserNotFound), errors.Is(err, ErrSubscriptionPlanNotFound), errors.Is(err, ErrSubscriptionCheckoutNotFound):
		httpx.NotFound(c, err.Error())
	default:
		h.logger.Error(operation, "error", err)
		httpx.InternalServerError(c, "account operation failed")
	}
	return true
}

func bindJSON(c *gin.Context, destination any) bool {
	if err := c.ShouldBindJSON(destination); err != nil {
		httpx.BadRequest(c, "invalid request body", map[string]string{"body": err.Error()})
		return false
	}
	return true
}

func bindOptionalJSON(c *gin.Context, destination any) bool {
	if c.Request.Body == nil || c.Request.ContentLength == 0 {
		return true
	}
	return bindJSON(c, destination)
}

func accountClaims(c *gin.Context) (jwt.AccountClaims, bool) {
	raw, exists := c.Get(httpserver.AccountClaimsContextKey)
	claims, ok := raw.(jwt.AccountClaims)
	if !exists || !ok {
		httpx.Unauthorized(c, "missing account auth context")
		return jwt.AccountClaims{}, false
	}
	return claims, true
}

type userResponse struct {
	ID        string `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email,omitempty"`
	Phone     string `json:"phone,omitempty"`
	Username  string `json:"username,omitempty"`
	Status    string `json:"status"`
}

func userResponseFrom(item User) userResponse {
	return userResponse{ID: item.ID, FirstName: item.FirstName, LastName: item.LastName, Email: item.Email, Phone: item.Phone, Username: item.Username, Status: item.Status}
}

type organizationResponse struct {
	ID                string    `json:"id"`
	Name              string    `json:"name"`
	Slug              string    `json:"slug"`
	OwnerUserID       string    `json:"owner_user_id"`
	Status            string    `json:"status"`
	MaxEstablishments *int      `json:"max_establishments"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func organizationResponseFrom(item Organization) organizationResponse {
	return organizationResponse{ID: item.ID, Name: item.Name, Slug: item.Slug, OwnerUserID: item.OwnerUserID, Status: item.Status, MaxEstablishments: item.MaxEstablishments, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt}
}

type organizationMembershipResponse struct {
	ID             string   `json:"id"`
	UserID         string   `json:"user_id"`
	OrganizationID string   `json:"organization_id"`
	Role           string   `json:"role"`
	Permissions    []string `json:"permissions"`
	Status         string   `json:"status"`
}

func organizationMembershipResponseFrom(item OrganizationMembership) organizationMembershipResponse {
	return organizationMembershipResponse{ID: item.ID, UserID: item.UserID, OrganizationID: item.OrganizationID, Role: item.Role, Permissions: item.Permissions, Status: item.Status}
}

type establishmentResponse struct {
	ID                  string    `json:"id"`
	OrganizationID      string    `json:"organization_id"`
	Name                string    `json:"name"`
	Type                string    `json:"type"`
	Slug                string    `json:"slug"`
	Phone               string    `json:"phone,omitempty"`
	Email               string    `json:"email,omitempty"`
	Address             string    `json:"address,omitempty"`
	Commune             string    `json:"commune,omitempty"`
	District            string    `json:"district,omitempty"`
	City                string    `json:"city"`
	Country             string    `json:"country"`
	LogoURL             string    `json:"logo_url,omitempty"`
	PrimaryCurrency     string    `json:"primary_currency"`
	AcceptedCurrencies  []string  `json:"accepted_currencies"`
	ExchangeRate        *float64  `json:"exchange_rate,omitempty"`
	Timezone            string    `json:"timezone"`
	PaymentMethods      []string  `json:"payment_methods"`
	OperationalFeatures []string  `json:"operational_features"`
	Status              string    `json:"status"`
	Role                string    `json:"role,omitempty"`
	Permissions         []string  `json:"permissions,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

func establishmentResponseFrom(item Establishment) establishmentResponse {
	return establishmentResponse{ID: item.ID, OrganizationID: item.OrganizationID, Name: item.Name, Type: item.Type, Slug: item.Slug, Phone: item.Phone, Email: item.Email, Address: item.Address, Commune: item.Commune, District: item.District, City: item.City, Country: item.Country, LogoURL: item.LogoURL, PrimaryCurrency: item.PrimaryCurrency, AcceptedCurrencies: item.AcceptedCurrencies, ExchangeRate: item.ExchangeRate, Timezone: item.Timezone, PaymentMethods: item.PaymentMethods, OperationalFeatures: item.OperationalFeatures, Status: item.Status, Role: item.Role, Permissions: item.Permissions, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt}
}

type membershipResponse struct {
	ID              string       `json:"id"`
	UserID          string       `json:"user_id"`
	EstablishmentID string       `json:"establishment_id"`
	Role            string       `json:"role"`
	Permissions     []string     `json:"permissions"`
	Status          string       `json:"status"`
	User            userResponse `json:"user"`
	CreatedAt       time.Time    `json:"created_at"`
	UpdatedAt       time.Time    `json:"updated_at"`
}

func membershipResponseFrom(item EstablishmentMembership) membershipResponse {
	return membershipResponse{ID: item.ID, UserID: item.UserID, EstablishmentID: item.EstablishmentID, Role: item.Role, Permissions: item.Permissions, Status: item.Status, User: userResponseFrom(item.User), CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt}
}
