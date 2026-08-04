package bookings

import (
	"errors"
	"log/slog"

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

type createRequest struct {
	Date           string                `json:"date"`
	Time           string                `json:"time"`
	TableNumber    string                `json:"table_number"`
	NumberOfGuests int                   `json:"number_of_guests"`
	GuestDetails   customer.GuestDetails `json:"guest_details"`
}

type createResponse struct {
	BookingID string `json:"booking_id"`
	Status    string `json:"status"`
	Message   string `json:"message"`
}

func (h *Handler) Create(c *gin.Context) {
	var body createRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		httpx.BadRequest(c, "invalid request body", map[string]string{"body": err.Error()})
		return
	}

	booking, err := h.service.Create(c.Request.Context(), CreateInput{
		RestaurantID:   c.Param("restaurant_id"),
		Date:           body.Date,
		Time:           body.Time,
		TableNumber:    body.TableNumber,
		NumberOfGuests: body.NumberOfGuests,
		GuestDetails:   body.GuestDetails,
	})
	if details, ok := err.(validation.Errors); ok {
		httpx.BadRequest(c, "invalid table booking", details)
		return
	}
	if errors.Is(err, ErrConflict) {
		httpx.BadRequest(c, "table is already booked for this time", nil)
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

func (h *Handler) List(c *gin.Context) {
	httpx.OK(c, gin.H{"bookings": h.service.List(c.Request.Context(), c.Param("restaurant_id"))})
}

type updateStatusRequest struct {
	Status string `json:"status"`
}

func (h *Handler) UpdateStatus(c *gin.Context) {
	var body updateStatusRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		httpx.BadRequest(c, "invalid request body", map[string]string{"body": err.Error()})
		return
	}
	booking, err := h.service.UpdateStatus(c.Request.Context(), UpdateStatusInput{
		RestaurantID: c.Param("restaurant_id"),
		BookingID:    c.Param("booking_id"),
		Status:       body.Status,
	})
	if details, ok := err.(validation.Errors); ok {
		httpx.BadRequest(c, "invalid booking status", details)
		return
	}
	if errors.Is(err, ErrNotFound) {
		httpx.NotFound(c, "booking not found")
		return
	}
	if errors.Is(err, ErrConflict) {
		httpx.BadRequest(c, "invalid booking status transition", nil)
		return
	}
	if err != nil {
		h.logger.Error("update booking status failed", "error", err)
		httpx.InternalServerError(c, "could not update booking status")
		return
	}
	httpx.OK(c, booking)
}
