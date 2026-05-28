package bookings

import (
	"log/slog"

	bookinghttp "mezani-resto-api/internal/modules/bookings/delivery/http"
	"mezani-resto-api/internal/modules/bookings/usecase"
)

type IDGenerator interface {
	New(prefix string) string
}

type Dependencies struct {
	Logger *slog.Logger
	IDs    IDGenerator
}

func NewPublicModule(deps Dependencies) bookinghttp.Handler {
	return bookinghttp.NewHandler(
		usecase.NewCreateBooking(deps.IDs),
		loggerOrDefault(deps.Logger),
	)
}

func loggerOrDefault(logger *slog.Logger) *slog.Logger {
	if logger != nil {
		return logger
	}
	return slog.Default()
}
