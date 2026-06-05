package httpserver

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"mezani-resto-api/internal/config"
)

type Module interface {
	RegisterRoutes(router gin.IRoutes)
}

type Options struct {
	PublicModules           []Module
	ClientModules           []Module
	AdminModules            []Module
	PlatformModules         []Module
	RestaurantModules       []Module
	RestaurantTokenVerifier RestaurantTokenVerifier
}

func NewRouter(cfg config.Config, _ *slog.Logger, options Options) *gin.Engine {
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(gin.Logger())

	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"module": "mezani-resto-api",
		})
	})

	api := router.Group("/api/v1")
	api.GET("/readyz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":              "ready",
			"database_configured": cfg.DatabaseURL != "",
		})
	})

	registerPublicRoutes(api, options.PublicModules)
	registerClientRoutes(api, cfg.APIKeys, options.ClientModules)
	registerAdminRoutes(api, cfg.AdminTokens, options.AdminModules)
	registerPlatformRoutes(api, cfg.PlatformTokens, options.PlatformModules)
	registerRestaurantRoutes(api, options.RestaurantTokenVerifier, options.RestaurantModules)

	return router
}

func registerPublicRoutes(api *gin.RouterGroup, modules []Module) {
	for _, module := range modules {
		module.RegisterRoutes(api)
	}
}

func registerClientRoutes(api *gin.RouterGroup, apiKeys map[string]struct{}, modules []Module) {
	client := api.Group("", APIKeyAuth(apiKeys))
	for _, module := range modules {
		module.RegisterRoutes(client)
	}
}

func registerAdminRoutes(api *gin.RouterGroup, adminTokens map[string]struct{}, modules []Module) {
	admin := api.Group("/admin", AdminBearerAuth(adminTokens))
	for _, module := range modules {
		module.RegisterRoutes(admin)
	}
}

func registerPlatformRoutes(api *gin.RouterGroup, platformTokens map[string]struct{}, modules []Module) {
	platform := api.Group("/platform", PlatformBearerAuth(platformTokens))
	for _, module := range modules {
		module.RegisterRoutes(platform)
	}
}

func registerRestaurantRoutes(api *gin.RouterGroup, verifier RestaurantTokenVerifier, modules []Module) {
	if verifier == nil {
		return
	}

	restaurant := api.Group("", RestaurantBearerAuth(verifier))
	for _, module := range modules {
		module.RegisterRoutes(restaurant)
	}
}
