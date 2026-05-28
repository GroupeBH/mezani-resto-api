package restaurants

import (
	"log/slog"

	"github.com/gin-gonic/gin"

	restauranthttp "mezani-resto-api/internal/modules/restaurants/delivery/http"
	restaurantmemory "mezani-resto-api/internal/modules/restaurants/repository/memory"
	"mezani-resto-api/internal/modules/restaurants/usecase"
)

type IDGenerator interface {
	New(prefix string) string
}

type Repository = usecase.Repository

type Dependencies struct {
	Logger     *slog.Logger
	IDs        IDGenerator
	Repository usecase.Repository
}

type clientModule struct {
	handler restauranthttp.Handler
}

type adminModule struct {
	handler restauranthttp.Handler
}

type platformModule struct {
	handler restauranthttp.Handler
}

func NewMemoryRepository() usecase.Repository {
	return restaurantmemory.NewRepository()
}

func NewClientModule(deps Dependencies) clientModule {
	return clientModule{handler: newHTTPHandler(deps)}
}

func NewAdminModule(deps Dependencies) adminModule {
	return adminModule{handler: newHTTPHandler(deps)}
}

func NewPlatformModule(deps Dependencies) platformModule {
	return platformModule{handler: newHTTPHandler(deps)}
}

func (m clientModule) RegisterRoutes(router gin.IRoutes) {
	m.handler.RegisterClientRoutes(router)
}

func (m adminModule) RegisterRoutes(router gin.IRoutes) {
	m.handler.RegisterAdminRoutes(router)
}

func (m platformModule) RegisterRoutes(router gin.IRoutes) {
	m.handler.RegisterPlatformRoutes(router)
}

func newHTTPHandler(deps Dependencies) restauranthttp.Handler {
	repository := deps.Repository
	if repository == nil {
		repository = restaurantmemory.NewRepository()
	}

	return restauranthttp.NewHandler(
		usecase.NewListRestaurants(repository),
		usecase.NewGetRestaurant(repository),
		usecase.NewCreateRestaurant(repository, deps.IDs),
		usecase.NewListRoles(repository),
		usecase.NewListActivities(repository),
		usecase.NewListStaff(repository),
		usecase.NewAssignStaffRole(repository, deps.IDs),
		loggerOrDefault(deps.Logger),
	)
}

func loggerOrDefault(logger *slog.Logger) *slog.Logger {
	if logger != nil {
		return logger
	}
	return slog.Default()
}
