package usecase

import (
	"context"

	"mezani-resto-api/internal/modules/menu/domain"
)

type ListItemsFilter struct {
	RestaurantID string
	CategoryID   string
}

type ItemRepository interface {
	ListItems(ctx context.Context, filter ListItemsFilter) ([]domain.Item, error)
}

type ListItems struct {
	repository ItemRepository
}

func NewListItems(repository ItemRepository) ListItems {
	return ListItems{repository: repository}
}

func (uc ListItems) Execute(ctx context.Context, filter ListItemsFilter) ([]domain.Item, error) {
	return uc.repository.ListItems(ctx, filter)
}
