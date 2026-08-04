package orders

import (
	"github.com/gin-gonic/gin"

	"mezani-resto-api/internal/platform/httpserver"
)

func RegisterClientRoutes(router gin.IRoutes, handler *Handler) {
	router.POST("/restaurants/:restaurant_id/orders", handler.Create)
	router.GET("/restaurants/:restaurant_id/orders/:order_id/status", handler.GetStatus)
	router.GET("/restaurants/:restaurant_id/orders/:order_id/events", handler.StreamEvents)
}

func RegisterAdminRoutes(router gin.IRoutes, handler *Handler) {
	router.PATCH("/restaurants/:restaurant_id/orders/:order_id/status", handler.UpdateStatus)
}

func RegisterWorkspaceRoutes(router gin.IRoutes, handler *Handler) {
	router.GET(
		"/restaurants/:restaurant_id/orders",
		httpserver.RequireRestaurantRoles("admin", "manager", "cashier", "waiter", "kitchen", "bartender"),
		handler.List,
	)
	router.PATCH(
		"/restaurants/:restaurant_id/orders/:order_id/status",
		httpserver.RequireRestaurantRoles("admin", "manager", "kitchen", "bartender"),
		handler.UpdateStatus,
	)
}
