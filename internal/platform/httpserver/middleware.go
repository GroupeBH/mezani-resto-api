package httpserver

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"

	"mezani-resto-api/internal/platform/httpx"
	"mezani-resto-api/internal/platform/jwt"
)

const (
	RestaurantClaimsContextKey = "restaurant_claims"
	AccountClaimsContextKey    = "account_claims"
)

func APIKeyAuth(validKeys map[string]struct{}) gin.HandlerFunc {
	return func(c *gin.Context) {
		if len(validKeys) == 0 {
			c.Next()
			return
		}

		apiKey := c.GetHeader("X-API-Key")
		if _, ok := validKeys[apiKey]; !ok {
			httpx.Unauthorized(c, "missing or invalid api key")
			c.Abort()
			return
		}

		c.Next()
	}
}

// APIKeyOrRestaurantAuth lets public integrations use an API key while the
// back-office uses its scoped restaurant JWT. This avoids shipping an API key
// or an administrator token in browser JavaScript.
func APIKeyOrRestaurantAuth(validKeys map[string]struct{}, verifier RestaurantTokenVerifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		if apiKey := c.GetHeader("X-API-Key"); apiKey != "" {
			if _, ok := validKeys[apiKey]; ok {
				c.Next()
				return
			}
		}

		authHeader := c.GetHeader("Authorization")
		token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		if token != "" && token != authHeader {
			claims, err := verifier.VerifyRestaurantAccessToken(token)
			if err == nil {
				if restaurantID := c.Param("restaurant_id"); restaurantID == "" || claims.RestaurantID == restaurantID {
					c.Set(RestaurantClaimsContextKey, claims)
					c.Next()
					return
				}
			}
		}

		if len(validKeys) == 0 {
			c.Next()
			return
		}

		httpx.Unauthorized(c, "missing or invalid api key or restaurant token")
		c.Abort()
	}
}

func AdminBearerAuth(validTokens map[string]struct{}) gin.HandlerFunc {
	return bearerAuth(validTokens, "admin")
}

func PlatformBearerAuth(validTokens map[string]struct{}) gin.HandlerFunc {
	return bearerAuth(validTokens, "platform admin")
}

func RequiredPlatformBearerAuth(validTokens map[string]struct{}) gin.HandlerFunc {
	return bearerAuthRequired(validTokens, "platform admin")
}

type RestaurantTokenVerifier interface {
	VerifyRestaurantAccessToken(token string) (jwt.RestaurantClaims, error)
}

type AccountTokenVerifier interface {
	VerifyAccountAccessToken(token string) (jwt.AccountClaims, error)
}

type WorkspaceTokenVerifier interface {
	RestaurantTokenVerifier
	AccountTokenVerifier
}

type EstablishmentGrant struct {
	LegacyRoleID string
}

type EstablishmentAuthorizationFunc func(ctx context.Context, userID, organizationID, establishmentID, permission string) (EstablishmentGrant, error)

func AccountBearerAuth(verifier AccountTokenVerifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := bearerToken(c)
		if !ok {
			httpx.Unauthorized(c, "missing account bearer token")
			c.Abort()
			return
		}
		claims, err := verifier.VerifyAccountAccessToken(token)
		if err != nil {
			httpx.Unauthorized(c, "invalid account bearer token")
			c.Abort()
			return
		}
		c.Set(AccountClaimsContextKey, claims)
		c.Next()
	}
}

// WorkspaceBearerAuth accepts the progressive account JWT as well as the
// deprecated restaurant-scoped JWT. Account tokens are authorized against the
// current establishment membership on every request.
func WorkspaceBearerAuth(verifier WorkspaceTokenVerifier, authorize EstablishmentAuthorizationFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := bearerToken(c)
		if !ok {
			httpx.Unauthorized(c, "missing workspace bearer token")
			c.Abort()
			return
		}
		if claims, err := verifier.VerifyAccountAccessToken(token); err == nil {
			establishmentID := routeEstablishmentID(c)
			if establishmentID == "" {
				httpx.BadRequest(c, "missing establishment id", nil)
				c.Abort()
				return
			}
			grant, err := authorize(c.Request.Context(), claims.Subject, claims.OrganizationID, establishmentID, workspacePermission(c))
			if err != nil {
				httpx.Forbidden(c, "account cannot access this establishment")
				c.Abort()
				return
			}
			c.Set(AccountClaimsContextKey, claims)
			c.Set(RestaurantClaimsContextKey, jwt.RestaurantClaims{Subject: claims.Subject, RestaurantID: establishmentID, RoleID: grant.LegacyRoleID})
			c.Next()
			return
		}
		claims, err := verifier.VerifyRestaurantAccessToken(token)
		if err != nil || (routeEstablishmentID(c) != "" && claims.RestaurantID != routeEstablishmentID(c)) {
			httpx.Unauthorized(c, "invalid workspace bearer token")
			c.Abort()
			return
		}
		c.Set(RestaurantClaimsContextKey, claims)
		c.Next()
	}
}

// APIKeyOrWorkspaceAuth keeps integration API keys server-side while allowing
// an authenticated account to use customer-facing operational endpoints.
func APIKeyOrWorkspaceAuth(validKeys map[string]struct{}, verifier WorkspaceTokenVerifier, authorize EstablishmentAuthorizationFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		if apiKey := c.GetHeader("X-API-Key"); apiKey != "" {
			if _, ok := validKeys[apiKey]; ok {
				c.Next()
				return
			}
		}
		if token, hasToken := bearerToken(c); hasToken {
			if claims, err := verifier.VerifyAccountAccessToken(token); err == nil {
				establishmentID := routeEstablishmentID(c)
				if establishmentID == "" {
					if strings.Contains(c.Request.URL.Path, "/payments/process") {
						httpx.BadRequest(c, "account payments require an establishment-scoped route", nil)
						c.Abort()
						return
					}
					c.Set(AccountClaimsContextKey, claims)
					c.Next()
					return
				}
				grant, authErr := authorize(c.Request.Context(), claims.Subject, claims.OrganizationID, establishmentID, workspacePermission(c))
				if authErr == nil {
					c.Set(AccountClaimsContextKey, claims)
					c.Set(RestaurantClaimsContextKey, jwt.RestaurantClaims{Subject: claims.Subject, RestaurantID: establishmentID, RoleID: grant.LegacyRoleID})
					c.Next()
					return
				}
			}
			if claims, err := verifier.VerifyRestaurantAccessToken(token); err == nil && (routeEstablishmentID(c) == "" || claims.RestaurantID == routeEstablishmentID(c)) {
				c.Set(RestaurantClaimsContextKey, claims)
				c.Next()
				return
			}
			httpx.Unauthorized(c, "invalid api key or workspace token")
			c.Abort()
			return
		}
		if len(validKeys) == 0 {
			c.Next()
			return
		}
		httpx.Unauthorized(c, "missing or invalid api key or workspace token")
		c.Abort()
	}
}

func RestaurantBearerAuth(verifier RestaurantTokenVerifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		if token == authHeader || token == "" {
			httpx.Unauthorized(c, "missing restaurant bearer token")
			c.Abort()
			return
		}

		claims, err := verifier.VerifyRestaurantAccessToken(token)
		if err != nil {
			httpx.Unauthorized(c, "invalid restaurant bearer token")
			c.Abort()
			return
		}

		if restaurantID := c.Param("restaurant_id"); restaurantID != "" && claims.RestaurantID != restaurantID {
			httpx.Unauthorized(c, "restaurant token does not match route")
			c.Abort()
			return
		}

		c.Set(RestaurantClaimsContextKey, claims)
		c.Next()
	}
}

// RequireRestaurantRoles restricts a workspace route to canonical system role
// suffixes. Role IDs remain scoped by restaurant (for example
// restaurant_demo_role_cashier).
func RequireRestaurantRoles(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, ok := c.Get(RestaurantClaimsContextKey)
		claims, claimsOK := raw.(jwt.RestaurantClaims)
		if !ok || !claimsOK {
			httpx.Unauthorized(c, "missing restaurant auth context")
			c.Abort()
			return
		}

		for _, role := range roles {
			if strings.HasSuffix(claims.RoleID, "_role_"+strings.TrimSpace(role)) {
				c.Next()
				return
			}
		}

		httpx.Forbidden(c, "role is not allowed to perform this operation")
		c.Abort()
	}
}

func bearerAuth(validTokens map[string]struct{}, name string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if len(validTokens) == 0 {
			c.Next()
			return
		}

		authHeader := c.GetHeader("Authorization")
		token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		if token == authHeader || token == "" {
			httpx.Unauthorized(c, "missing "+name+" bearer token")
			c.Abort()
			return
		}

		if _, ok := validTokens[token]; !ok {
			httpx.Unauthorized(c, "invalid "+name+" bearer token")
			c.Abort()
			return
		}

		c.Next()
	}
}

func bearerAuthRequired(validTokens map[string]struct{}, name string) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := bearerToken(c)
		if !ok {
			httpx.Unauthorized(c, "missing "+name+" bearer token")
			c.Abort()
			return
		}
		if _, valid := validTokens[token]; !valid {
			httpx.Unauthorized(c, "invalid "+name+" bearer token")
			c.Abort()
			return
		}
		c.Next()
	}
}

func bearerToken(c *gin.Context) (string, bool) {
	authHeader := c.GetHeader("Authorization")
	token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
	return token, token != "" && token != authHeader
}

func routeEstablishmentID(c *gin.Context) string {
	if value := c.Param("establishment_id"); value != "" {
		return value
	}
	if value := c.Param("restaurant_id"); value != "" {
		return value
	}
	return c.Param("id")
}

func workspacePermission(c *gin.Context) string {
	path := c.Request.URL.Path
	switch {
	case strings.Contains(path, "/stock"):
		return "stock:manage"
	case strings.Contains(path, "/payments"), strings.Contains(path, "/sales"),
		strings.Contains(path, "/cash-sessions"), strings.Contains(path, "/debts"):
		return "payment:process"
	case strings.Contains(path, "/audit"), strings.Contains(path, "/daily-summary"):
		return "report:read"
	case strings.Contains(path, "/orders"):
		if c.Request.Method == "POST" {
			return "order:create"
		}
		return "order:read"
	case strings.Contains(path, "/table_bookings"):
		if c.Request.Method == "POST" {
			return "order:create"
		}
		return "order:read"
	case strings.Contains(path, "/users"):
		return "member:create"
	case strings.Contains(path, "/staff"), strings.Contains(path, "/roles"), strings.Contains(path, "/grades"):
		return "member:read"
	case strings.Contains(path, "/menu/items"), strings.Contains(path, "/local-settings") && c.Request.Method != "GET":
		return "establishment:update"
	default:
		return "establishment:read"
	}
}
