package bookinghttp

import (
	"context"
	"log/slog"

	"github.com/gin-gonic/gin"

	"mezani-resto-api/internal/modules/bookings/domain"
	"mezani-resto-api/internal/modules/bookings/usecase"
	"mezani-resto-api/internal/platform/httpx"
	"mezani-resto-api/internal/shared/customer"
	"mezani-resto-api/internal/shared/validation"
)

type createBookingUseCase interface {
	Execute(ctx context.Context, input usecase.CreateBookingInput) (domain.Booking, error)
}

type Handler struct {
	createBooking createBookingUseCase
	logger        *slog.Logger
}

func NewHandler(createBooking createBookingUseCase, logger *slog.Logger) Handler {
	return Handler{
		createBooking: createBooking,
		logger:        logger,
	}
}

func (h Handler) RegisterRoutes(router gin.IRoutes) {
	router.POST("/restaurants/:restaurant_id/table_bookings", h.Create)
}

type createRequest struct {
	Date           string                `json:"date"`
	Time           string                `json:"time"`
	NumberOfGuests int                   `json:"number_of_guests"`
	GuestDetails   customer.GuestDetails `json:"guest_details"`
}

type createResponse struct {
	BookingID string `json:"booking_id"`
	Status    string `json:"status"`
	Message   string `json:"message"`
}

func (h Handler) Create(c *gin.Context) {
	var body createRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		httpx.BadRequest(c, "invalid request body", map[string]string{"body": err.Error()})
		return
	}

	booking, err := h.createBooking.Execute(c.Request.Context(), usecase.CreateBookingInput{
		RestaurantID:   c.Param("restaurant_id"),
		Date:           body.Date,
		Time:           body.Time,
		NumberOfGuests: body.NumberOfGuests,
		GuestDetails:   body.GuestDetails,
	})
	if details, ok := err.(validation.Errors); ok {
		httpx.BadRequest(c, "invalid table booking", details)
		return
	}
	if err != nil {
		h.logger.Error("create table booking failed", "error", err)
		httpx.InternalServerError(c, "could not create table booking")
		return
	}

	httpx.Created(c, createResponse{
		BookingID: booking.ID,
		Status:    booking.Status,
		Message:   booking.Message,
	})
}
