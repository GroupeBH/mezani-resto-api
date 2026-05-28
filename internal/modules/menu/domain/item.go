package domain

type Item struct {
	ID          string
	CategoryID  string
	Name        string
	Description string
	Price       float64
	Allergens   []string
	IsAvailable bool
	PhotoURL    string
}
