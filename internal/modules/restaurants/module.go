package restaurants

import (
	"context"
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"

	restauranthttp "mezani-resto-api/internal/modules/restaurants/delivery/http"
	restaurantmemory "mezani-resto-api/internal/modules/restaurants/repository/memory"
	"mezani-resto-api/internal/modules/restaurants/usecase"
	"mezani-resto-api/internal/platform/jwt"
	"mezani-resto-api/internal/platform/password"
)

type IDGenerator interface {
	New(prefix string) string
}

type Repository = usecase.Repository
type PasswordHasher = usecase.PasswordHasher

type RestaurantTokenService interface {
	IssueRestaurantTokens(ctx context.Context, subject jwt.RestaurantSubject) (jwt.TokenPair, error)
	RefreshRestaurantTokens(ctx context.Context, refreshToken string) (jwt.TokenPair, error)
}

type Dependencies struct {
	Logger              *slog.Logger
	IDs                 IDGenerator
	Repository          usecase.Repository
	PasswordHasher      PasswordHasher
	TokenService        RestaurantTokenService
	RegistrationCodeTTL time.Duration
}

type authModule struct {
	handler restauranthttp.Handler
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

type workspaceModule struct {
	handler restauranthttp.Handler
}

func NewMemoryRepository() usecase.Repository {
	return restaurantmemory.NewRepository()
}

func NewAuthModule(deps Dependencies) authModule {
	return authModule{handler: newHTTPHandler(deps)}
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

func NewWorkspaceModule(deps Dependencies) workspaceModule {
	return workspaceModule{handler: newHTTPHandler(deps)}
}

func (m authModule) RegisterRoutes(router gin.IRoutes) {
	m.handler.RegisterAuthRoutes(router)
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

func (m workspaceModule) RegisterRoutes(router gin.IRoutes) {
	m.handler.RegisterRestaurantRoutes(router)
}

func newHTTPHandler(deps Dependencies) restauranthttp.Handler {
	repository := deps.Repository
	if repository == nil {
		repository = restaurantmemory.NewRepository()
	}
	hasher := deps.PasswordHasher
	if hasher == nil {
		hasher = password.BcryptHasher{}
	}
	tokenService := deps.TokenService
	if tokenService == nil {
		service := jwt.NewService(jwt.Config{})
		tokenService = service
	}

	return restauranthttp.NewHandler(
		usecase.NewListRestaurants(repository),
		usecase.NewGetRestaurant(repository),
		usecase.NewCreateRestaurant(repository, deps.IDs),
		usecase.NewListRoles(repository),
		usecase.NewListGrades(repository),
		usecase.NewListActivities(repository),
		usecase.NewListStaff(repository),
		usecase.NewAssignStaffRole(repository, deps.IDs),
		usecase.NewIssueRegistrationCode(repository, deps.IDs, deps.RegistrationCodeTTL),
		usecase.NewRegisterOwner(repository, hasher),
		usecase.NewLoginStaff(repository, hasher),
		usecase.NewCreateStaffUser(repository, deps.IDs, hasher),
		tokenService,
		loggerOrDefault(deps.Logger),
	)
}

func loggerOrDefault(logger *slog.Logger) *slog.Logger {
	if logger != nil {
		return logger
	}
	return slog.Default()
}
