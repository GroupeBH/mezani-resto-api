package menu

type Item struct {
	RestaurantID string
	ID           string
	CategoryID   string
	Name         string
	Description  string
	Price        float64
	Currency     string
	SaleUnit     string
	Allergens    []string
	IsAvailable  bool
	PhotoURL     string
}

type ListFilter struct {
	RestaurantID string
	CategoryID   string
}
