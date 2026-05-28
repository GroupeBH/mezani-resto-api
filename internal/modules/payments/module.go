package payments

import (
	"log/slog"

	paymenthttp "mezani-resto-api/internal/modules/payments/delivery/http"
	"mezani-resto-api/internal/modules/payments/usecase"
)

type IDGenerator interface {
	New(prefix string) string
}

type Dependencies struct {
	Logger *slog.Logger
	IDs    IDGenerator
}

func NewPublicModule(deps Dependencies) paymenthttp.Handler {
	return paymenthttp.NewHandler(
		usecase.NewProcessPayment(deps.IDs),
		loggerOrDefault(deps.Logger),
	)
}

func loggerOrDefault(logger *slog.Logger) *slog.Logger {
	if logger != nil {
		return logger
	}
	return slog.Default()
}
