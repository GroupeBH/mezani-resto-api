package menu

import (
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"

	menuhttp "mezani-resto-api/internal/modules/menu/delivery/http"
	menumemory "mezani-resto-api/internal/modules/menu/repository/memory"
	menuredis "mezani-resto-api/internal/modules/menu/repository/rediscache"
	"mezani-resto-api/internal/modules/menu/usecase"
)

type Dependencies struct {
	Logger         *slog.Logger
	ItemRepository usecase.ItemRepository
	RedisClient    *redis.Client
	CacheTTL       time.Duration
	CacheKeyPrefix string
}

func NewPublicModule(deps Dependencies) menuhttp.Handler {
	repository := deps.ItemRepository
	if repository == nil {
		repository = menumemory.NewRepository()
	}
	if deps.RedisClient != nil {
		repository = menuredis.NewRepository(
			repository,
			deps.RedisClient,
			deps.CacheTTL,
			deps.CacheKeyPrefix,
			loggerOrDefault(deps.Logger),
		)
	}

	return menuhttp.NewHandler(
		usecase.NewListItems(repository),
		loggerOrDefault(deps.Logger),
	)
}

func loggerOrDefault(logger *slog.Logger) *slog.Logger {
	if logger != nil {
		return logger
	}
	return slog.Default()
}
