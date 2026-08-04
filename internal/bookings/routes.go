package bookings

import (
	"github.com/gin-gonic/gin"

	"mezani-resto-api/internal/platform/httpserver"
)

func RegisterRoutes(router gin.IRoutes, handler *Handler) {
	router.POST("/restaurants/:restaurant_id/table_bookings", handler.Create)
}

func RegisterWorkspaceRoutes(router gin.IRoutes, handler *Handler) {
	router.GET("/restaurants/:restaurant_id/table_bookings", httpserver.RequireRestaurantRoles("admin", "manager", "waiter"), handler.List)
	router.PATCH("/restaurants/:restaurant_id/table_bookings/:booking_id/status", httpserver.RequireRestaurantRoles("admin", "manager", "waiter"), handler.UpdateStatus)
}
