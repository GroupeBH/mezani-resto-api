package menu

import (
	"log/slog"
	"strings"

	"github.com/gin-gonic/gin"

	"mezani-resto-api/internal/platform/httpx"
	"mezani-resto-api/internal/shared/validation"
)

type Handler struct {
	service *Service
	logger  *slog.Logger
}

func NewHandler(service *Service, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

type itemResponse struct {
	ItemID      string   `json:"item_id"`
	CategoryID  string   `json:"category_id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Price       float64  `json:"price"`
	Currency    string   `json:"currency"`
	SaleUnit    string   `json:"sale_unit"`
	Allergens   []string `json:"allergens"`
	IsAvailable bool     `json:"is_available"`
	PhotoURL    string   `json:"photo_url,omitempty"`
}

type createItemRequest struct {
	CategoryID  string   `json:"category_id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Price       float64  `json:"price"`
	Currency    string   `json:"currency"`
	SaleUnit    string   `json:"sale_unit"`
	Allergens   []string `json:"allergens"`
	PhotoURL    string   `json:"photo_url"`
}
type availabilityRequest struct {
	IsAvailable bool `json:"is_available"`
}

func (h *Handler) List(c *gin.Context) {
	filter := ListFilter{
		RestaurantID: c.Param("restaurant_id"),
		CategoryID:   strings.TrimSpace(c.Query("category_id")),
	}

	items, err := h.service.List(c.Request.Context(), filter)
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

func (h *Handler) Create(c *gin.Context) {
	var body createItemRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		httpx.BadRequest(c, "invalid request body", map[string]string{"body": err.Error()})
		return
	}
	item, err := h.service.Create(c.Request.Context(), CreateInput{RestaurantID: c.Param("restaurant_id"), CategoryID: body.CategoryID, Name: body.Name, Description: body.Description, Price: body.Price, Currency: body.Currency, SaleUnit: body.SaleUnit, Allergens: body.Allergens, PhotoURL: body.PhotoURL})
	if details, ok := err.(validation.Errors); ok {
		httpx.BadRequest(c, "invalid menu item", details)
		return
	}
	if err != nil {
		h.logger.Error("create menu item failed", "error", err)
		httpx.InternalServerError(c, "could not create menu item")
		return
	}
	httpx.Created(c, toItemResponse(item))
}

func (h *Handler) SetAvailability(c *gin.Context) {
	var body availabilityRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		httpx.BadRequest(c, "invalid request body", map[string]string{"body": err.Error()})
		return
	}
	item, err := h.service.SetAvailability(c.Request.Context(), c.Param("restaurant_id"), c.Param("item_id"), body.IsAvailable)
	if details, ok := err.(validation.Errors); ok {
		httpx.BadRequest(c, "invalid menu item", details)
		return
	}
	if err != nil {
		httpx.NotFound(c, "menu item not found")
		return
	}
	httpx.OK(c, toItemResponse(item))
}

func toItemResponses(items []Item) []itemResponse {
	responses := make([]itemResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, toItemResponse(item))
	}
	return responses
}

func toItemResponse(item Item) itemResponse {
	return itemResponse{
		ItemID:      item.ID,
		CategoryID:  item.CategoryID,
		Name:        item.Name,
		Description: item.Description,
		Price:       item.Price,
		Currency:    item.Currency,
		SaleUnit:    item.SaleUnit,
		Allergens:   item.Allergens,
		IsAvailable: item.IsAvailable,
		PhotoURL:    item.PhotoURL,
	}
}
