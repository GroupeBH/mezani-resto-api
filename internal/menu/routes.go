package menu

import (
	"github.com/gin-gonic/gin"

	"mezani-resto-api/internal/platform/httpserver"
)

func RegisterRoutes(router gin.IRoutes, handler *Handler) {
	router.GET("/restaurants/:restaurant_id/menu", handler.List)
}

func RegisterWorkspaceRoutes(router gin.IRoutes, handler *Handler) {
	router.POST("/restaurants/:restaurant_id/menu/items", httpserver.RequireRestaurantRoles("admin", "manager"), handler.Create)
	router.PATCH("/restaurants/:restaurant_id/menu/items/:item_id/availability", httpserver.RequireRestaurantRoles("admin", "manager", "kitchen", "bartender"), handler.SetAvailability)
}
