package payments

import (
	"log/slog"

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

type processRequest struct {
	EstablishmentID    string         `json:"establishment_id,omitempty"`
	OrderID            string         `json:"order_id,omitempty"`
	BookingID          string         `json:"booking_id,omitempty"`
	Amount             float64        `json:"amount"`
	PaymentMethod      string         `json:"payment_method"`
	TransactionDetails map[string]any `json:"transaction_details,omitempty"`
}

type processResponse struct {
	TransactionID string `json:"transaction_id"`
	Status        string `json:"status"`
	Message       string `json:"message"`
}

func (h *Handler) Process(c *gin.Context) {
	var body processRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		httpx.BadRequest(c, "invalid request body", map[string]string{"body": err.Error()})
		return
	}

	establishmentID := c.Param("restaurant_id")
	if establishmentID == "" {
		establishmentID = body.EstablishmentID
	}
	transaction, err := h.service.Process(c.Request.Context(), ProcessInput{
		EstablishmentID:    establishmentID,
		OrderID:            body.OrderID,
		BookingID:          body.BookingID,
		Amount:             body.Amount,
		PaymentMethod:      body.PaymentMethod,
		TransactionDetails: body.TransactionDetails,
	})
	if details, ok := err.(validation.Errors); ok {
		httpx.BadRequest(c, "invalid payment", details)
		return
	}
	if err != nil {
		h.logger.Error("process payment failed", "error", err)
		httpx.InternalServerError(c, "could not process payment")
		return
	}

	httpx.Accepted(c, processResponse{
		TransactionID: transaction.ID,
		Status:        transaction.Status,
		Message:       transaction.Message,
	})
}
