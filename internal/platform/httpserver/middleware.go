package httpserver

import (
	"strings"

	"github.com/gin-gonic/gin"

	"mezani-resto-api/internal/platform/httpx"
	"mezani-resto-api/internal/platform/jwt"
)

const RestaurantClaimsContextKey = "restaurant_claims"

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

func AdminBearerAuth(validTokens map[string]struct{}) gin.HandlerFunc {
	return bearerAuth(validTokens, "admin")
}

func PlatformBearerAuth(validTokens map[string]struct{}) gin.HandlerFunc {
	return bearerAuth(validTokens, "platform admin")
}

type RestaurantTokenVerifier interface {
	VerifyRestaurantAccessToken(token string) (jwt.RestaurantClaims, error)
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
