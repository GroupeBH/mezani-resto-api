package orders

import (
	"context"
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	orderhttp "mezani-resto-api/internal/modules/orders/delivery/http"
	"mezani-resto-api/internal/modules/orders/domain"
	ordersredis "mezani-resto-api/internal/modules/orders/realtime/redispubsub"
	"mezani-resto-api/internal/modules/orders/usecase"
)

type IDGenerator interface {
	New(prefix string) string
}

type EventBus interface {
	Publish(ctx context.Context, event domain.Event) error
	Subscribe(ctx context.Context, restaurantID string, orderID string) (<-chan domain.Event, func() error, error)
}

type Dependencies struct {
	Logger            *slog.Logger
	IDs               IDGenerator
	EventBus          EventBus
	RedisClient       *redis.Client
	RealtimeKeyPrefix string
}

type clientModule struct {
	handler orderhttp.Handler
}

type adminModule struct {
	handler orderhttp.Handler
}

func NewClientModule(deps Dependencies) clientModule {
	return clientModule{handler: newHTTPHandler(deps)}
}

func NewAdminModule(deps Dependencies) adminModule {
	return adminModule{handler: newHTTPHandler(deps)}
}

func NewPublicModule(deps Dependencies) clientModule {
	return NewClientModule(deps)
}

func (m clientModule) RegisterRoutes(router gin.IRoutes) {
	m.handler.RegisterClientRoutes(router)
}

func (m adminModule) RegisterRoutes(router gin.IRoutes) {
	m.handler.RegisterAdminRoutes(router)
}

func newHTTPHandler(deps Dependencies) orderhttp.Handler {
	eventBus := newEventBus(deps)

	return orderhttp.NewHandler(
		usecase.NewCreateOrder(deps.IDs, usecase.WithOrderEventPublisher(eventBus)),
		usecase.NewGetOrderStatus(),
		usecase.NewStreamOrderEvents(eventBus),
		usecase.NewUpdateOrderStatus(eventBus),
		loggerOrDefault(deps.Logger),
	)
}

func newEventBus(deps Dependencies) EventBus {
	if deps.EventBus != nil {
		return deps.EventBus
	}
	if deps.RedisClient == nil {
		return nil
	}

	return ordersredis.NewBus(
		deps.RedisClient,
		deps.RealtimeKeyPrefix,
		loggerOrDefault(deps.Logger),
	)
}

func loggerOrDefault(logger *slog.Logger) *slog.Logger {
	if logger != nil {
		return logger
	}
	return slog.Default()
}
