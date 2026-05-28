package memory

import (
	"context"
	"strings"

	"mezani-resto-api/internal/modules/menu/domain"
	"mezani-resto-api/internal/modules/menu/usecase"
)

type Repository struct {
	items []domain.Item
}

func NewRepository() Repository {
	return Repository{
		items: []domain.Item{
			{
				ID:          "item_signature_burger",
				CategoryID:  "cat_mains",
				Name:        "Signature burger",
				Description: "House burger with fries",
				Price:       15.50,
				Allergens:   []string{"gluten", "milk"},
				IsAvailable: true,
			},
			{
				ID:          "item_fresh_juice",
				CategoryID:  "cat_drinks",
				Name:        "Fresh juice",
				Description: "Seasonal fruit juice",
				Price:       5.00,
				Allergens:   []string{},
				IsAvailable: true,
			},
		},
	}
}

func (r Repository) ListItems(_ context.Context, filter usecase.ListItemsFilter) ([]domain.Item, error) {
	items := make([]domain.Item, 0, len(r.items))
	categoryID := strings.TrimSpace(filter.CategoryID)

	for _, item := range r.items {
		if categoryID != "" && item.CategoryID != categoryID {
			continue
		}
		items = append(items, item)
	}

	return items, nil
}
