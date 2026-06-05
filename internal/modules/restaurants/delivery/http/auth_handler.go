package restauranthttp

import (
	"context"
	"errors"
	"time"

	"github.com/gin-gonic/gin"

	"mezani-resto-api/internal/modules/restaurants/domain"
	"mezani-resto-api/internal/modules/restaurants/usecase"
	"mezani-resto-api/internal/platform/httpserver"
	"mezani-resto-api/internal/platform/httpx"
	"mezani-resto-api/internal/platform/jwt"
	"mezani-resto-api/internal/shared/validation"
)

type restaurantTokenService interface {
	IssueRestaurantTokens(ctx context.Context, subject jwt.RestaurantSubject) (jwt.TokenPair, error)
	RefreshRestaurantTokens(ctx context.Context, refreshToken string) (jwt.TokenPair, error)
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

type loginStaffRequest struct {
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

type refreshRestaurantTokensRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type authenticatedStaffResponse struct {
	Staff  staffMemberResponse `json:"staff"`
	Tokens jwt.TokenPair       `json:"tokens"`
}

func (h Handler) IssueRegistrationCode(c *gin.Context) {
	output, err := h.issueRegistrationCode.Execute(c.Request.Context(), usecase.IssueRegistrationCodeInput{
		RestaurantID: c.Param("restaurant_id"),
	})
	if h.handleAuthError(c, err, "issue registration code failed") {
		return
	}

	httpx.Created(c, issueRegistrationCodeResponse{
		Code:      output.Code,
		ExpiresAt: output.ExpiresAt,
		Staff:     toStaffMemberResponse(output.Staff),
	})
}

func (h Handler) RegisterOwner(c *gin.Context) {
	var body registerOwnerRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		httpx.BadRequest(c, "invalid request body", map[string]string{"body": err.Error()})
		return
	}

	member, err := h.registerOwner.Execute(c.Request.Context(), usecase.RegisterOwnerInput{
		RestaurantID: c.Param("restaurant_id"),
		Code:         body.Code,
		Email:        body.Email,
		Username:     body.Username,
		Phone:        body.Phone,
		Password:     body.Password,
	})
	if h.handleAuthError(c, err, "register restaurant owner failed") {
		return
	}

	h.respondWithTokens(c, member, httpx.Created)
}

func (h Handler) LoginStaff(c *gin.Context) {
	var body loginStaffRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		httpx.BadRequest(c, "invalid request body", map[string]string{"body": err.Error()})
		return
	}

	member, err := h.loginStaff.Execute(c.Request.Context(), usecase.LoginStaffInput{
		RestaurantID: c.Param("restaurant_id"),
		Phone:        body.Phone,
		Password:     body.Password,
	})
	if h.handleAuthError(c, err, "login restaurant staff failed") {
		return
	}

	h.respondWithTokens(c, member, httpx.OK)
}

func (h Handler) CreateStaffUser(c *gin.Context) {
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

	member, err := h.createStaffUser.Execute(c.Request.Context(), usecase.CreateStaffUserInput{
		RestaurantID: c.Param("restaurant_id"),
		ActorRoleID:  claims.RoleID,
		RoleID:       roleID,
		GradeID:      gradeID,
		FirstName:    body.FirstName,
		LastName:     body.LastName,
		Email:        body.Email,
		Username:     body.Username,
		Phone:        body.Phone,
		Password:     body.Password,
	})
	if h.handleAuthError(c, err, "create restaurant staff user failed") {
		return
	}

	h.respondWithTokens(c, member, httpx.Created)
}

func (h Handler) RefreshRestaurantTokens(c *gin.Context) {
	var body refreshRestaurantTokensRequest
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

func (h Handler) respondWithTokens(c *gin.Context, member domain.StaffMember, write func(*gin.Context, any)) {
	tokens, err := h.tokenService.IssueRestaurantTokens(c.Request.Context(), jwt.RestaurantSubject{
		UserID:       member.UserID,
		StaffID:      member.ID,
		RestaurantID: member.RestaurantID,
		RoleID:       member.RoleID,
		Phone:        member.Phone,
		Username:     member.Username,
	})
	if err != nil {
		h.logger.Error("issue restaurant tokens failed", "error", err)
		httpx.InternalServerError(c, "could not issue restaurant tokens")
		return
	}

	write(c, authenticatedStaffResponse{
		Staff:  toStaffMemberResponse(member),
		Tokens: tokens,
	})
}

func (h Handler) handleAuthError(c *gin.Context, err error, logMessage string) bool {
	if err == nil {
		return false
	}
	if details, ok := err.(validation.Errors); ok {
		httpx.BadRequest(c, "invalid restaurant auth request", details)
		return true
	}
	if errors.Is(err, usecase.ErrRestaurantNotFound) {
		httpx.NotFound(c, "restaurant not found")
		return true
	}
	if errors.Is(err, usecase.ErrRestaurantRoleNotFound) {
		httpx.NotFound(c, "restaurant role not found")
		return true
	}
	if errors.Is(err, usecase.ErrRestaurantGradeNotFound) {
		httpx.NotFound(c, "restaurant grade not found")
		return true
	}
	if errors.Is(err, usecase.ErrRegistrationCodeInvalid) {
		httpx.Unauthorized(c, "invalid or expired registration code")
		return true
	}
	if errors.Is(err, usecase.ErrInvalidCredentials) {
		httpx.Unauthorized(c, "invalid credentials")
		return true
	}
	if errors.Is(err, usecase.ErrForbidden) {
		httpx.Forbidden(c, "not allowed to manage restaurant users")
		return true
	}
	if errors.Is(err, usecase.ErrRestaurantUserAlreadyExists) {
		httpx.BadRequest(c, "restaurant user already exists", nil)
		return true
	}
	if errors.Is(err, usecase.ErrRestaurantUserAlreadyRegistered) {
		httpx.BadRequest(c, "restaurant user already registered", nil)
		return true
	}

	h.logger.Error(logMessage, "error", err)
	httpx.InternalServerError(c, "restaurant auth failed")
	return true
}

func restaurantClaimsFromContext(c *gin.Context) (jwt.RestaurantClaims, bool) {
	rawClaims, ok := c.Get(httpserver.RestaurantClaimsContextKey)
	if !ok {
		return jwt.RestaurantClaims{}, false
	}

	claims, ok := rawClaims.(jwt.RestaurantClaims)
	return claims, ok
}
