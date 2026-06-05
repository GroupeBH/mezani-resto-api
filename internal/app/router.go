package app

import (
	"context"
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"mezani-resto-api/internal/config"
	"mezani-resto-api/internal/modules/bookings"
	"mezani-resto-api/internal/modules/menu"
	"mezani-resto-api/internal/modules/orders"
	"mezani-resto-api/internal/modules/payments"
	"mezani-resto-api/internal/modules/restaurants"
	restaurantpostgres "mezani-resto-api/internal/modules/restaurants/repository/postgres"
	"mezani-resto-api/internal/platform/httpserver"
	"mezani-resto-api/internal/platform/id"
	"mezani-resto-api/internal/platform/jwt"
	"mezani-resto-api/internal/platform/password"
	platformpostgres "mezani-resto-api/internal/platform/postgres"
	"mezani-resto-api/internal/platform/redisclient"
)

func NewRouter(cfg config.Config, logger *slog.Logger) *gin.Engine {
	ids := id.TimestampGenerator{}
	redisClient := newRedisClient(cfg, logger)
	postgresPool := newPostgresPool(cfg, logger)
	restaurantRepository := newRestaurantRepository(postgresPool, logger)
	restaurantTokenService := jwt.NewService(jwt.Config{
		Secret:          cfg.RestaurantAuth.JWTSecret,
		Issuer:          cfg.RestaurantAuth.JWTIssuer,
		AccessTokenTTL:  cfg.RestaurantAuth.AccessTokenTTL,
		RefreshTokenTTL: cfg.RestaurantAuth.RefreshTokenTTL,
	})

	orderDeps := orders.Dependencies{
		Logger:            logger,
		IDs:               ids,
		RedisClient:       redisClient,
		RealtimeKeyPrefix: cfg.Redis.KeyPrefix,
	}
	restaurantDeps := restaurants.Dependencies{
		Logger:              logger,
		IDs:                 ids,
		Repository:          restaurantRepository,
		PasswordHasher:      password.BcryptHasher{},
		TokenService:        restaurantTokenService,
		RegistrationCodeTTL: cfg.RestaurantAuth.RegistrationCodeTTL,
	}

	publicModules := []httpserver.Module{
		restaurants.NewAuthModule(restaurantDeps),
	}

	clientModules := []httpserver.Module{
		restaurants.NewClientModule(restaurantDeps),
		menu.NewPublicModule(menu.Dependencies{
			Logger:         logger,
			RedisClient:    redisClient,
			CacheTTL:       cfg.Redis.CacheTTL,
			CacheKeyPrefix: cfg.Redis.KeyPrefix,
		}),
		bookings.NewPublicModule(bookings.Dependencies{Logger: logger, IDs: ids}),
		orders.NewClientModule(orderDeps),
		payments.NewPublicModule(payments.Dependencies{Logger: logger, IDs: ids}),
	}

	adminModules := []httpserver.Module{
		restaurants.NewAdminModule(restaurantDeps),
		orders.NewAdminModule(orderDeps),
	}

	platformModules := []httpserver.Module{
		restaurants.NewPlatformModule(restaurantDeps),
	}

	restaurantModules := []httpserver.Module{
		restaurants.NewWorkspaceModule(restaurantDeps),
	}

	return httpserver.NewRouter(cfg, logger, httpserver.Options{
		PublicModules:           publicModules,
		ClientModules:           clientModules,
		AdminModules:            adminModules,
		PlatformModules:         platformModules,
		RestaurantModules:       restaurantModules,
		RestaurantTokenVerifier: restaurantTokenService,
	})
}

func newRedisClient(cfg config.Config, logger *slog.Logger) *redis.Client {
	if !cfg.Redis.Enabled {
		return nil
	}

	client := redisclient.New(cfg.Redis)
	logger.Info("redis enabled", "addr", cfg.Redis.Addr, "db", cfg.Redis.DB)

	return client
}

func newPostgresPool(cfg config.Config, logger *slog.Logger) *pgxpool.Pool {
	if cfg.DatabaseURL == "" {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	pool, err := platformpostgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Warn("postgres unavailable, falling back to memory repositories", "error", err)
		return nil
	}

	logger.Info("postgres connected")
	return pool
}

func newRestaurantRepository(pool *pgxpool.Pool, logger *slog.Logger) restaurants.Repository {
	if pool == nil {
		return restaurants.NewMemoryRepository()
	}

	logger.Info("restaurants repository using postgres")
	return restaurantpostgres.NewRepository(pool)
}
