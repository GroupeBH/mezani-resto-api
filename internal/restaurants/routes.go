package restaurants

import "github.com/gin-gonic/gin"

func RegisterAuthRoutes(router gin.IRoutes, handler *Handler) {
	router.POST("/restaurants/:restaurant_id/auth/register", handler.RegisterOwner)
	router.POST("/restaurants/:restaurant_id/auth/login", handler.Login)
	router.POST("/restaurants/auth/refresh", handler.RefreshTokens)
}

func RegisterClientRoutes(router gin.IRoutes, handler *Handler) {
	router.GET("/restaurants", handler.ListPublic)
	router.GET("/restaurants/:restaurant_id", handler.GetPublic)
}

func RegisterAdminRoutes(router gin.IRoutes, handler *Handler) {
	router.GET("/restaurants", handler.ListAdmin)
	router.GET("/restaurants/:restaurant_id", handler.GetAdmin)
	router.GET("/restaurants/:restaurant_id/roles", handler.ListRoles)
	router.GET("/restaurants/:restaurant_id/grades", handler.ListGrades)
	router.GET("/restaurants/:restaurant_id/activities", handler.ListActivities)
	router.GET("/restaurants/:restaurant_id/staff", handler.ListStaff)
	router.POST("/restaurants/:restaurant_id/staff", handler.AssignStaffRole)
}

func RegisterPlatformRoutes(router gin.IRoutes, handler *Handler) {
	router.GET("/restaurants", handler.ListPlatform)
	router.POST("/restaurants", handler.Create)
	router.GET("/restaurants/:restaurant_id", handler.GetPlatform)
	router.POST("/restaurants/:restaurant_id/auth/registration-codes", handler.IssueRegistrationCode)
}

func RegisterWorkspaceRoutes(router gin.IRoutes, handler *Handler) {
	router.GET("/restaurants/:restaurant_id/roles", handler.ListRoles)
	router.GET("/restaurants/:restaurant_id/grades", handler.ListGrades)
	router.GET("/restaurants/:restaurant_id/activities", handler.ListActivities)
	router.GET("/restaurants/:restaurant_id/staff", handler.ListStaff)
	router.POST("/restaurants/:restaurant_id/users", handler.CreateStaffUser)
}
