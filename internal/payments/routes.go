package payments

import "github.com/gin-gonic/gin"

func RegisterRoutes(router gin.IRoutes, handler *Handler) {
	router.POST("/payments/process", handler.Process)
}

func RegisterWorkspaceRoutes(router gin.IRoutes, handler *Handler) {
	router.POST("/restaurants/:restaurant_id/payments/process", handler.Process)
}
