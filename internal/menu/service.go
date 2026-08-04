package menu

import (
	"context"
	"strings"

	"mezani-resto-api/internal/shared/money"
	"mezani-resto-api/internal/shared/validation"
)

type IDGenerator interface{ New(prefix string) string }

type CreateInput struct {
	RestaurantID string
	CategoryID   string
	Name         string
	Description  string
	Price        float64
	Currency     string
	SaleUnit     string
	Allergens    []string
	PhotoURL     string
}

type Service struct {
	repository Repository
	ids        IDGenerator
}

func NewService(repository Repository, ids IDGenerator) *Service {
	return &Service{repository: repository, ids: ids}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (Item, error) {
	details := validation.NewErrors()
	if strings.TrimSpace(input.RestaurantID) == "" {
		details.Add("restaurant_id", "restaurant_id is required")
	}
	if strings.TrimSpace(input.CategoryID) == "" {
		details.Add("category_id", "category_id is required")
	}
	if strings.TrimSpace(input.Name) == "" {
		details.Add("name", "name is required")
	}
	if input.Price <= 0 {
		details.Add("price", "price must be greater than zero")
	}
	currency := money.NormalizeCurrency(input.Currency)
	if !money.IsSupportedCurrency(currency) {
		details.Add("currency", "must be CDF or USD")
	}
	if strings.TrimSpace(input.SaleUnit) == "" {
		details.Add("sale_unit", "sale_unit is required")
	}
	if details.HasAny() {
		return Item{}, details
	}
	item := Item{RestaurantID: input.RestaurantID, ID: s.ids.New("item"), CategoryID: strings.TrimSpace(input.CategoryID), Name: strings.TrimSpace(input.Name), Description: strings.TrimSpace(input.Description), Price: money.Round(input.Price, currency), Currency: currency, SaleUnit: strings.TrimSpace(input.SaleUnit), Allergens: input.Allergens, IsAvailable: true, PhotoURL: strings.TrimSpace(input.PhotoURL)}
	return s.repository.CreateItem(ctx, item)
}

func (s *Service) SetAvailability(ctx context.Context, restaurantID, itemID string, available bool) (Item, error) {
	details := validation.NewErrors()
	if strings.TrimSpace(restaurantID) == "" {
		details.Add("restaurant_id", "restaurant_id is required")
	}
	if strings.TrimSpace(itemID) == "" {
		details.Add("item_id", "item_id is required")
	}
	if details.HasAny() {
		return Item{}, details
	}
	return s.repository.SetAvailability(ctx, restaurantID, itemID, available)
}

func (s *Service) List(ctx context.Context, filter ListFilter) ([]Item, error) {
	return s.repository.ListItems(ctx, filter)
}
