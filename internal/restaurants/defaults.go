package restaurants

func defaultRoles(restaurantID string) []Role {
	return []Role{
		{
			ID: restaurantID + "_role_admin", RestaurantID: restaurantID, Name: "Administrateur",
			Description: "Full restaurant administration access.",
			Permissions: []string{PermissionRestaurantManage, PermissionMenuManage, PermissionOrdersManage, PermissionBookingsManage, PermissionStockManage, PermissionReportsRead, PermissionStaffManage},
			IsSystem:    true,
		},
		{
			ID: restaurantID + "_role_manager", RestaurantID: restaurantID, Name: "Manager",
			Description: "Operational management access.",
			Permissions: []string{PermissionRestaurantRead, PermissionMenuManage, PermissionOrdersManage, PermissionBookingsManage, PermissionReportsRead},
			IsSystem:    true,
		},
		{
			ID: restaurantID + "_role_waiter", RestaurantID: restaurantID, Name: "Serveur",
			Description: "POS and table service access.",
			Permissions: []string{PermissionRestaurantRead, PermissionOrdersManage, PermissionBookingsManage},
			IsSystem:    true,
		},
		{
			ID: restaurantID + "_role_kitchen", RestaurantID: restaurantID, Name: "Cuisine",
			Description: "Kitchen order workflow access.",
			Permissions: []string{PermissionRestaurantRead, PermissionOrdersManage},
			IsSystem:    true,
		},
		{
			ID: restaurantID + "_role_cashier", RestaurantID: restaurantID, Name: "Caissier",
			Description: "Ouverture, encaissement et cloture de caisse.",
			Permissions: []string{PermissionRestaurantRead, PermissionOrdersManage, PermissionReportsRead},
			IsSystem:    true,
		},
		{
			ID: restaurantID + "_role_stockkeeper", RestaurantID: restaurantID, Name: "Magasinier",
			Description: "Entrees, sorties, pertes, casses et inventaires.",
			Permissions: []string{PermissionRestaurantRead, PermissionStockManage},
			IsSystem:    true,
		},
		{
			ID: restaurantID + "_role_bartender", RestaurantID: restaurantID, Name: "Barman",
			Description: "Preparation et suivi des commandes du bar.",
			Permissions: []string{PermissionRestaurantRead, PermissionOrdersManage},
			IsSystem:    true,
		},
	}
}

func defaultGrades(restaurantID string) []Grade {
	return []Grade{
		{ID: restaurantID + "_grade_owner", RestaurantID: restaurantID, Code: "owner", Name: "Gerant", Description: "Responsable principal du restaurant.", SortOrder: 10, IsSystem: true},
		{ID: restaurantID + "_grade_manager", RestaurantID: restaurantID, Code: "manager", Name: "Manager", Description: "Responsable operationnel.", SortOrder: 20, IsSystem: true},
		{ID: restaurantID + "_grade_cashier", RestaurantID: restaurantID, Code: "cashier", Name: "Caissier", Description: "Gestion de caisse et encaissement.", SortOrder: 30, IsSystem: true},
		{ID: restaurantID + "_grade_waiter", RestaurantID: restaurantID, Code: "waiter", Name: "Serveur", Description: "Service en salle.", SortOrder: 40, IsSystem: true},
		{ID: restaurantID + "_grade_kitchen", RestaurantID: restaurantID, Code: "kitchen", Name: "Cuisine", Description: "Preparation en cuisine.", SortOrder: 50, IsSystem: true},
		{ID: restaurantID + "_grade_bartender", RestaurantID: restaurantID, Code: "bartender", Name: "Barman", Description: "Preparation et service du bar.", SortOrder: 60, IsSystem: true},
		{ID: restaurantID + "_grade_stockkeeper", RestaurantID: restaurantID, Code: "stockkeeper", Name: "Magasinier", Description: "Gestion des stocks et inventaires.", SortOrder: 70, IsSystem: true},
	}
}

func defaultActivities() []Activity {
	return []Activity{
		{Code: ActivityTableBooking, Name: "Reservations", Description: "Table booking and scheduling.", Enabled: true},
		{Code: ActivityDelivery, Name: "Delivery", Description: "Delivery orders and delivery workflow.", Enabled: true},
		{Code: ActivityPickup, Name: "Click & Collect", Description: "Pickup order workflow.", Enabled: true},
		{Code: ActivityDineIn, Name: "Dine-in", Description: "On-site table ordering.", Enabled: true},
		{Code: ActivityPOS, Name: "POS", Description: "Point of sale and staff ordering.", Enabled: true},
		{Code: ActivityStock, Name: "Stock", Description: "Inventory and stock movements.", Enabled: true},
		{Code: ActivityReports, Name: "Reports", Description: "Sales, operations and staff reporting.", Enabled: true},
		{Code: ActivityPayments, Name: "Payments", Description: "Payment collection and reconciliation.", Enabled: true},
	}
}
