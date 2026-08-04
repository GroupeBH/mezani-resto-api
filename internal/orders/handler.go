package orders

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"mezani-resto-api/internal/platform/httpx"
	"mezani-resto-api/internal/shared/customer"
	"mezani-resto-api/internal/shared/validation"
)

type Handler struct {
	service *Service
	logger  *slog.Logger
}

func NewHandler(service *Service, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

type orderItemRequest struct {
	ItemID   string `json:"item_id"`
	Quantity int    `json:"quantity"`
	Note     string `json:"note,omitempty"`
}

type createRequest struct {
	Items           []orderItemRequest    `json:"items"`
	OrderType       string                `json:"order_type"`
	DeliveryAddress string                `json:"delivery_address,omitempty"`
	TableNumber     string                `json:"table_number,omitempty"`
	GuestDetails    customer.GuestDetails `json:"guest_details"`
	ClientOrderID   string                `json:"client_order_id,omitempty"`
}

type createResponse struct {
	OrderID     string  `json:"order_id"`
	Status      string  `json:"status"`
	TotalAmount float64 `json:"total_amount"`
}

type statusResponse struct {
	OrderID              string `json:"order_id"`
	Status               string `json:"status"`
	EstimatedWaitMinutes int    `json:"estimated_wait_minutes"`
	Message              string `json:"message"`
}

type eventResponse struct {
	Type         string    `json:"type"`
	RestaurantID string    `json:"restaurant_id"`
	OrderID      string    `json:"order_id"`
	Status       string    `json:"status"`
	Message      string    `json:"message"`
	OccurredAt   time.Time `json:"occurred_at"`
}

type updateStatusRequest struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

func (h *Handler) Create(c *gin.Context) {
	var body createRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		httpx.BadRequest(c, "invalid request body", map[string]string{"body": err.Error()})
		return
	}

	order, err := h.service.Create(c.Request.Context(), CreateInput{
		RestaurantID:    c.Param("restaurant_id"),
		Items:           toItemInputs(body.Items),
		OrderType:       body.OrderType,
		DeliveryAddress: body.DeliveryAddress,
		TableNumber:     body.TableNumber,
		GuestDetails:    body.GuestDetails,
		ClientOrderID:   body.ClientOrderID,
	})
	if details, ok := err.(validation.Errors); ok {
		httpx.BadRequest(c, "invalid order", details)
		return
	}
	if err != nil {
		h.logger.Error("create order failed", "error", err)
		httpx.InternalServerError(c, "could not create order")
		return
	}

	httpx.Created(c, createResponse{OrderID: order.ID, Status: order.Status, TotalAmount: order.TotalAmount})
}

func (h *Handler) List(c *gin.Context) {
	httpx.OK(c, gin.H{"orders": h.service.List(c.Request.Context(), c.Param("restaurant_id"))})
}

func (h *Handler) GetStatus(c *gin.Context) {
	status, err := h.service.GetStatus(c.Request.Context(), StatusInput{RestaurantID: c.Param("restaurant_id"), OrderID: c.Param("order_id")})
	if details, ok := err.(validation.Errors); ok {
		httpx.BadRequest(c, "invalid order status request", details)
		return
	}
	if err != nil {
		if errors.Is(err, ErrOrderNotFound) {
			httpx.NotFound(c, "order not found")
			return
		}
		h.logger.Error("get order status failed", "error", err)
		httpx.InternalServerError(c, "could not get order status")
		return
	}

	httpx.OK(c, statusResponse{
		OrderID:              status.OrderID,
		Status:               status.Status,
		EstimatedWaitMinutes: status.EstimatedWaitMinutes,
		Message:              status.Message,
	})
}

func (h *Handler) StreamEvents(c *gin.Context) {
	events, unsubscribe, err := h.service.Stream(c.Request.Context(), StreamInput{
		RestaurantID: c.Param("restaurant_id"),
		OrderID:      c.Param("order_id"),
	})
	if details, ok := err.(validation.Errors); ok {
		httpx.BadRequest(c, "invalid order event stream request", details)
		return
	}
	if errors.Is(err, ErrRealtimeUnavailable) {
		httpx.ServiceUnavailable(c, "order realtime is not configured")
		return
	}
	if err != nil {
		h.logger.Error("stream order events failed", "error", err)
		httpx.InternalServerError(c, "could not stream order events")
		return
	}
	defer func() {
		if unsubscribe != nil {
			_ = unsubscribe()
		}
	}()

	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		httpx.ServiceUnavailable(c, "streaming is not supported")
		return
	}

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Status(http.StatusOK)
	c.SSEvent("ready", gin.H{"status": "subscribed"})
	flusher.Flush()

	heartbeat := time.NewTicker(25 * time.Second)
	defer heartbeat.Stop()
	for {
		select {
		case event, ok := <-events:
			if !ok {
				return
			}
			c.SSEvent(event.Type, toEventResponse(event))
			flusher.Flush()
		case <-heartbeat.C:
			c.SSEvent("heartbeat", gin.H{"time": time.Now().UTC()})
			flusher.Flush()
		case <-c.Request.Context().Done():
			return
		}
	}
}

func (h *Handler) UpdateStatus(c *gin.Context) {
	var body updateStatusRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		httpx.BadRequest(c, "invalid request body", map[string]string{"body": err.Error()})
		return
	}

	event, err := h.service.UpdateStatus(c.Request.Context(), UpdateStatusInput{
		RestaurantID: c.Param("restaurant_id"),
		OrderID:      c.Param("order_id"),
		Status:       body.Status,
		Message:      body.Message,
	})
	if details, ok := err.(validation.Errors); ok {
		httpx.BadRequest(c, "invalid order status update", details)
		return
	}
	if errors.Is(err, ErrOrderNotFound) {
		httpx.NotFound(c, "order not found")
		return
	}
	if errors.Is(err, ErrInvalidTransition) {
		httpx.BadRequest(c, "order status transition is not allowed", nil)
		return
	}
	if err != nil {
		h.logger.Error("update order status failed", "error", err)
		httpx.InternalServerError(c, "could not update order status")
		return
	}

	httpx.OK(c, toEventResponse(event))
}

func toItemInputs(items []orderItemRequest) []ItemInput {
	inputs := make([]ItemInput, 0, len(items))
	for _, item := range items {
		inputs = append(inputs, ItemInput{ItemID: item.ItemID, Quantity: item.Quantity, Note: item.Note})
	}
	return inputs
}

func toEventResponse(event Event) eventResponse {
	return eventResponse{
		Type:         event.Type,
		RestaurantID: event.RestaurantID,
		OrderID:      event.OrderID,
		Status:       event.Status,
		Message:      event.Message,
		OccurredAt:   event.OccurredAt,
	}
}
