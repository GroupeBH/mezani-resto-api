package localops

import (
	"github.com/gin-gonic/gin"

	"mezani-resto-api/internal/platform/httpserver"
)

func RegisterRoutes(router gin.IRoutes, handler *Handler) {
	base := "/restaurants/:restaurant_id"
	router.GET(base+"/local-settings", handler.GetSettings)
	router.PUT(base+"/local-settings", httpserver.RequireRestaurantRoles("admin", "manager"), handler.UpdateSettings)
	router.GET(base+"/cash-sessions", httpserver.RequireRestaurantRoles("admin", "manager", "cashier"), handler.ListCash)
	router.GET(base+"/cash-sessions/current", httpserver.RequireRestaurantRoles("admin", "manager", "cashier"), handler.CurrentCash)
	router.POST(base+"/cash-sessions/open", httpserver.RequireRestaurantRoles("admin", "manager", "cashier"), handler.OpenCash)
	router.POST(base+"/cash-sessions/:cash_session_id/close", httpserver.RequireRestaurantRoles("admin", "manager", "cashier"), handler.CloseCash)
	router.GET(base+"/sales", httpserver.RequireRestaurantRoles("admin", "manager", "cashier"), handler.ListSales)
	router.POST(base+"/sales", httpserver.RequireRestaurantRoles("admin", "manager", "cashier"), handler.RecordSale)
	router.GET(base+"/stock", httpserver.RequireRestaurantRoles("admin", "manager", "stockkeeper"), handler.ListStock)
	router.POST(base+"/stock/items", httpserver.RequireRestaurantRoles("admin", "manager", "stockkeeper"), handler.CreateStockItem)
	router.POST(base+"/stock/movements", httpserver.RequireRestaurantRoles("admin", "manager", "stockkeeper"), handler.MoveStock)
	router.GET(base+"/debts", httpserver.RequireRestaurantRoles("admin", "manager", "cashier"), handler.ListDebts)
	router.POST(base+"/debts", httpserver.RequireRestaurantRoles("admin", "manager", "cashier"), handler.CreateDebt)
	router.POST(base+"/debts/:debt_id/payments", httpserver.RequireRestaurantRoles("admin", "manager", "cashier"), handler.PayDebt)
	router.GET(base+"/audit", httpserver.RequireRestaurantRoles("admin", "manager"), handler.ListAudit)
	router.GET(base+"/daily-summary", httpserver.RequireRestaurantRoles("admin", "manager", "cashier"), handler.DailySummary)
}
