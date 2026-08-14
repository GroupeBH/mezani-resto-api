package accounts

import "github.com/gin-gonic/gin"

func RegisterPublicRoutes(router gin.IRoutes, handler *Handler) {
	router.GET("/subscription-plans", handler.ListSubscriptionPlans)
	router.POST("/subscription-checkouts", handler.CreateSubscriptionCheckout)
	router.POST("/auth/activation/validate", handler.ValidateActivation)
	router.POST("/auth/register-with-activation-key", handler.Register)
	router.POST("/auth/login", handler.Login)
	router.POST("/auth/refresh", handler.Refresh)
}

func RegisterAccountRoutes(router gin.IRoutes, handler *Handler) {
	router.GET("/subscriptions/current", handler.CurrentSubscription)
	router.POST("/subscriptions/activate", handler.ActivateSubscription)
	router.GET("/organizations/current", handler.CurrentOrganization)
	router.GET("/establishments", handler.ListEstablishments)
	router.POST("/establishments", handler.CreateEstablishment)
	router.GET("/establishments/:id", handler.GetEstablishment)
	router.PATCH("/establishments/:id", handler.UpdateEstablishment)
	router.DELETE("/establishments/:id", handler.ArchiveEstablishment)
	router.GET("/establishments/:id/members", handler.ListMembers)
	router.POST("/establishments/:id/members", handler.AddMember)
	router.PATCH("/establishments/:id/members/:membership_id", handler.UpdateMember)
	router.DELETE("/establishments/:id/members/:membership_id", handler.RemoveMember)
}

func RegisterPlatformRoutes(router gin.IRoutes, handler *Handler) {
	router.POST("/subscription-plans", handler.CreateSubscriptionPlan)
	router.PATCH("/subscription-plans/:plan_id", handler.UpdateSubscriptionPlan)
	router.POST("/subscription-checkouts/:checkout_id/confirm", handler.ConfirmSubscriptionCheckout)
	router.POST("/activation-keys", handler.IssueActivationKey)
	router.DELETE("/activation-keys/:key_id", handler.RevokeActivationKey)
	router.PATCH("/organizations/:organization_id", handler.UpdateOrganization)
}

func RegisterDevRoutes(router gin.IRoutes, handler *Handler) {
	router.POST("/subscription-checkouts/:checkout_id/simulate-payment", handler.SimulateSubscriptionPayment)
}
