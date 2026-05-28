package paymenthttp

import (
	"context"
	"log/slog"

	"github.com/gin-gonic/gin"

	"mezani-resto-api/internal/modules/payments/domain"
	"mezani-resto-api/internal/modules/payments/usecase"
	"mezani-resto-api/internal/platform/httpx"
	"mezani-resto-api/internal/shared/validation"
)

type processPaymentUseCase interface {
	Execute(ctx context.Context, input usecase.ProcessPaymentInput) (domain.Transaction, error)
}

type Handler struct {
	processPayment processPaymentUseCase
	logger         *slog.Logger
}

func NewHandler(processPayment processPaymentUseCase, logger *slog.Logger) Handler {
	return Handler{
		processPayment: processPayment,
		logger:         logger,
	}
}

func (h Handler) RegisterRoutes(router gin.IRoutes) {
	router.POST("/payments/process", h.Process)
}

type processRequest struct {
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

func (h Handler) Process(c *gin.Context) {
	var body processRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		httpx.BadRequest(c, "invalid request body", map[string]string{"body": err.Error()})
		return
	}

	transaction, err := h.processPayment.Execute(c.Request.Context(), usecase.ProcessPaymentInput{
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
