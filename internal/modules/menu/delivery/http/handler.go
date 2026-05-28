package menuhttp

import (
	"context"
	"log/slog"
	"strings"

	"github.com/gin-gonic/gin"

	"mezani-resto-api/internal/modules/menu/domain"
	"mezani-resto-api/internal/modules/menu/usecase"
	"mezani-resto-api/internal/platform/httpx"
)

type listItemsUseCase interface {
	Execute(ctx context.Context, filter usecase.ListItemsFilter) ([]domain.Item, error)
}

type Handler struct {
	listItems listItemsUseCase
	logger    *slog.Logger
}

func NewHandler(listItems listItemsUseCase, logger *slog.Logger) Handler {
	return Handler{
		listItems: listItems,
		logger:    logger,
	}
}

func (h Handler) RegisterRoutes(router gin.IRoutes) {
	router.GET("/restaurants/:restaurant_id/menu", h.List)
}

type itemResponse struct {
	ItemID      string   `json:"item_id"`
	CategoryID  string   `json:"category_id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Price       float64  `json:"price"`
	Allergens   []string `json:"allergens"`
	IsAvailable bool     `json:"is_available"`
	PhotoURL    string   `json:"photo_url,omitempty"`
}

func (h Handler) List(c *gin.Context) {
	filter := usecase.ListItemsFilter{
		RestaurantID: c.Param("restaurant_id"),
		CategoryID:   strings.TrimSpace(c.Query("category_id")),
	}

	items, err := h.listItems.Execute(c.Request.Context(), filter)
	if err != nil {
		h.logger.Error("list menu failed", "error", err, "restaurant_id", filter.RestaurantID)
		httpx.InternalServerError(c, "could not list menu items")
		return
	}

	httpx.OK(c, gin.H{
		"restaurant_id": filter.RestaurantID,
		"items":         toItemResponses(items),
	})
}

func toItemResponses(items []domain.Item) []itemResponse {
	responses := make([]itemResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, itemResponse{
			ItemID:      item.ID,
			CategoryID:  item.CategoryID,
			Name:        item.Name,
			Description: item.Description,
			Price:       item.Price,
			Allergens:   item.Allergens,
			IsAvailable: item.IsAvailable,
			PhotoURL:    item.PhotoURL,
		})
	}
	return responses
}
