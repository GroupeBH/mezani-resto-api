package domain

type Grade struct {
	ID           string
	RestaurantID string
	Code         string
	Name         string
	Description  string
	SortOrder    int
	IsSystem     bool
}
