package app

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"mezani-resto-api/internal/accounts"
	"mezani-resto-api/internal/bookings"
	"mezani-resto-api/internal/config"
	"mezani-resto-api/internal/localops"
	"mezani-resto-api/internal/menu"
	"mezani-resto-api/internal/orders"
	"mezani-resto-api/internal/payments"
	"mezani-resto-api/internal/platform/httpserver"
	"mezani-resto-api/internal/platform/id"
	"mezani-resto-api/internal/platform/jwt"
	"mezani-resto-api/internal/platform/password"
	"mezani-resto-api/internal/platform/redisclient"
	"mezani-resto-api/internal/restaurants"
	"mezani-resto-api/pkg/database"
)

func NewRouter(cfg config.Config, logger *slog.Logger) *gin.Engine {
	if logger == nil {
		logger = slog.Default()
	}
	ids := id.TimestampGenerator{}
	redisClient := newRedisClient(cfg, logger)
	db := newPostgresDB(cfg, logger)
	restaurantRepository := newRestaurantRepository(db, logger)
	accountRepository := newAccountRepository(db, logger)
	restaurantTokenService := jwt.NewService(jwt.Config{
		Secret:          cfg.RestaurantAuth.JWTSecret,
		Issuer:          cfg.RestaurantAuth.JWTIssuer,
		AccessTokenTTL:  cfg.RestaurantAuth.AccessTokenTTL,
		RefreshTokenTTL: cfg.RestaurantAuth.RefreshTokenTTL,
	})

	restaurantService := restaurants.NewService(
		restaurantRepository,
		ids,
		password.BcryptHasher{},
		cfg.RestaurantAuth.RegistrationCodeTTL,
	)
	restaurantHandler := restaurants.NewHandler(restaurantService, restaurantTokenService, logger)
	accountService := accounts.NewService(accountRepository, ids, password.BcryptHasher{})
	accountHandler := accounts.NewHandler(accountService, restaurantTokenService, logger)
	if cfg.PaymentSandbox.Enabled && cfg.AppEnv != "production" {
		accountHandler.EnablePaymentSandbox()
	}
	authorizeEstablishment := func(ctx context.Context, userID, organizationID, establishmentID, permission string) (httpserver.EstablishmentGrant, error) {
		access, err := accountService.AuthorizeEstablishment(ctx, userID, organizationID, establishmentID, permission)
		if err != nil {
			return httpserver.EstablishmentGrant{}, err
		}
		return httpserver.EstablishmentGrant{LegacyRoleID: access.LegacyRoleID}, nil
	}

	menuRepository := menu.Repository(menu.NewMemoryRepository())
	if redisClient != nil {
		menuRepository = menu.NewCachedRepository(menuRepository, redisClient, cfg.Redis.CacheTTL, cfg.Redis.KeyPrefix, logger)
	}
	menuHandler := menu.NewHandler(menu.NewService(menuRepository, ids), logger)
	bookingHandler := bookings.NewHandler(bookings.NewService(ids), logger)
	paymentHandler := payments.NewHandler(payments.NewService(ids), logger)
	localOpsHandler := localops.NewHandler(localops.NewService(ids), logger)

	var eventBus orders.EventBus
	if redisClient != nil {
		eventBus = orders.NewRedisEventBus(redisClient, cfg.Redis.KeyPrefix, logger)
	}
	orderHandler := orders.NewHandler(orders.NewService(ids, eventBus), logger)

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	router.Use(gin.Recovery(), gin.Logger())
	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "module": "mezani-resto-api"})
	})

	api := router.Group("/api/v1")
	api.GET("/readyz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ready", "database_configured": cfg.DatabaseURL != ""})
	})
	restaurants.RegisterAuthRoutes(api, restaurantHandler)
	accounts.RegisterPublicRoutes(api, accountHandler)

	client := api.Group("", httpserver.APIKeyOrWorkspaceAuth(cfg.APIKeys, restaurantTokenService, authorizeEstablishment))
	restaurants.RegisterClientRoutes(client, restaurantHandler)
	menu.RegisterRoutes(client, menuHandler)
	bookings.RegisterRoutes(client, bookingHandler)
	orders.RegisterClientRoutes(client, orderHandler)
	payments.RegisterRoutes(client, paymentHandler)

	admin := api.Group("/admin", httpserver.AdminBearerAuth(cfg.AdminTokens))
	restaurants.RegisterAdminRoutes(admin, restaurantHandler)
	orders.RegisterAdminRoutes(admin, orderHandler)

	platformAuth := httpserver.PlatformBearerAuth(cfg.PlatformTokens)
	if cfg.AppEnv == "production" {
		platformAuth = httpserver.RequiredPlatformBearerAuth(cfg.PlatformTokens)
	}
	platform := api.Group("/platform", platformAuth)
	restaurants.RegisterPlatformRoutes(platform, restaurantHandler)
	accounts.RegisterPlatformRoutes(platform, accountHandler)

	if cfg.PaymentSandbox.Enabled && cfg.AppEnv != "production" {
		dev := api.Group("/dev")
		accounts.RegisterDevRoutes(dev, accountHandler)
	}

	accountWorkspace := api.Group("", httpserver.AccountBearerAuth(restaurantTokenService))
	accounts.RegisterAccountRoutes(accountWorkspace, accountHandler)

	workspace := api.Group("", httpserver.WorkspaceBearerAuth(restaurantTokenService, authorizeEstablishment))
	restaurants.RegisterWorkspaceRoutes(workspace, restaurantHandler)
	menu.RegisterWorkspaceRoutes(workspace, menuHandler)
	bookings.RegisterWorkspaceRoutes(workspace, bookingHandler)
	orders.RegisterWorkspaceRoutes(workspace, orderHandler)
	payments.RegisterWorkspaceRoutes(workspace, paymentHandler)
	localops.RegisterRoutes(workspace, localOpsHandler)

	return router
}

func newRedisClient(cfg config.Config, logger *slog.Logger) *redis.Client {
	if !cfg.Redis.Enabled {
		return nil
	}

	client := redisclient.New(cfg.Redis)
	logger.Info("redis enabled", "addr", cfg.Redis.Addr, "db", cfg.Redis.DB)

	return client
}

func newPostgresDB(cfg config.Config, logger *slog.Logger) *gorm.DB {
	if cfg.DatabaseURL == "" {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	db, err := database.OpenPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Warn("postgres unavailable, falling back to memory repositories", "error", err)
		return nil
	}

	logger.Info("postgres connected")
	return db
}

func newRestaurantRepository(db *gorm.DB, logger *slog.Logger) restaurants.Repository {
	if db == nil {
		return restaurants.NewMemoryRepository()
	}

	logger.Info("restaurants repository using gorm")
	return restaurants.NewGORMRepository(db)
}

func newAccountRepository(db *gorm.DB, logger *slog.Logger) accounts.Repository {
	if db == nil {
		return accounts.NewMemoryRepository()
	}
	logger.Info("accounts repository using gorm")
	return accounts.NewGORMRepository(db)
}
