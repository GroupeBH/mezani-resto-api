package domain

const (
	PermissionRestaurantRead   = "restaurant.read"
	PermissionRestaurantManage = "restaurant.manage"
	PermissionMenuManage       = "menu.manage"
	PermissionOrdersManage     = "orders.manage"
	PermissionBookingsManage   = "bookings.manage"
	PermissionStockManage      = "stock.manage"
	PermissionReportsRead      = "reports.read"
	PermissionStaffManage      = "staff.manage"
)

type Role struct {
	ID           string
	RestaurantID string
	Name         string
	Description  string
	Permissions  []string
	IsSystem     bool
}
