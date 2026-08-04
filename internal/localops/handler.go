package localops

import (
	"errors"
	"log/slog"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"mezani-resto-api/internal/platform/httpserver"
	"mezani-resto-api/internal/platform/httpx"
	"mezani-resto-api/internal/platform/jwt"
	"mezani-resto-api/internal/shared/validation"
)

type Handler struct {
	service *Service
	logger  *slog.Logger
}

func NewHandler(service *Service, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

func (h *Handler) GetSettings(c *gin.Context) {
	httpx.OK(c, h.service.GetSettings(c.Request.Context(), c.Param("restaurant_id")))
}

func (h *Handler) UpdateSettings(c *gin.Context) {
	var body Settings
	if !bind(c, &body) {
		return
	}
	body.RestaurantID = c.Param("restaurant_id")
	settings, err := h.service.UpdateSettings(c.Request.Context(), body, actorID(c))
	if h.handleError(c, err, "update local settings") {
		return
	}
	httpx.OK(c, settings)
}

type openCashRequest struct {
	OpeningBalance MoneyBalance `json:"opening_balance"`
}

func (h *Handler) OpenCash(c *gin.Context) {
	var body openCashRequest
	if !bind(c, &body) {
		return
	}
	session, err := h.service.OpenCash(c.Request.Context(), OpenCashInput{RestaurantID: c.Param("restaurant_id"), Opening: body.OpeningBalance, ActorID: actorID(c)})
	if h.handleError(c, err, "open cash session") {
		return
	}
	httpx.Created(c, session)
}

func (h *Handler) CurrentCash(c *gin.Context) {
	session, err := h.service.CurrentCash(c.Request.Context(), c.Param("restaurant_id"))
	if h.handleError(c, err, "get current cash session") {
		return
	}
	httpx.OK(c, session)
}

func (h *Handler) ListCash(c *gin.Context) {
	httpx.OK(c, gin.H{"cash_sessions": h.service.ListCash(c.Request.Context(), c.Param("restaurant_id"))})
}

type closeCashRequest struct {
	CountedBalance MoneyBalance `json:"counted_balance"`
	Reason         string       `json:"reason"`
}

func (h *Handler) CloseCash(c *gin.Context) {
	var body closeCashRequest
	if !bind(c, &body) {
		return
	}
	session, err := h.service.CloseCash(c.Request.Context(), CloseCashInput{RestaurantID: c.Param("restaurant_id"), SessionID: c.Param("cash_session_id"), Counted: body.CountedBalance, ActorID: actorID(c), Reason: body.Reason})
	if h.handleError(c, err, "close cash session") {
		return
	}
	httpx.OK(c, session)
}

type recordSaleRequest struct {
	CashSessionID  string    `json:"cash_session_id"`
	OrderID        string    `json:"order_id"`
	IdempotencyKey string    `json:"idempotency_key"`
	TotalAmount    float64   `json:"total_amount"`
	TotalCurrency  string    `json:"total_currency"`
	CDFPerUSD      float64   `json:"cdf_per_usd"`
	Tenders        []Tender  `json:"tenders"`
	Customer       *Customer `json:"customer,omitempty"`
	DueDate        string    `json:"due_date,omitempty"`
	Notes          string    `json:"notes,omitempty"`
}

func (h *Handler) RecordSale(c *gin.Context) {
	var body recordSaleRequest
	if !bind(c, &body) {
		return
	}
	sale, debt, err := h.service.RecordSale(c.Request.Context(), RecordSaleInput{RestaurantID: c.Param("restaurant_id"), CashSessionID: body.CashSessionID, OrderID: body.OrderID, IdempotencyKey: body.IdempotencyKey, TotalAmount: body.TotalAmount, TotalCurrency: body.TotalCurrency, CDFPerUSD: body.CDFPerUSD, Tenders: body.Tenders, Customer: body.Customer, DueDate: body.DueDate, Notes: body.Notes, ActorID: actorID(c)})
	if h.handleError(c, err, "record sale") {
		return
	}
	httpx.Created(c, gin.H{"sale": sale, "debt": debt})
}

func (h *Handler) ListSales(c *gin.Context) {
	httpx.OK(c, gin.H{"sales": h.service.ListSales(c.Request.Context(), c.Param("restaurant_id"))})
}

type createStockItemRequest struct {
	Name             string  `json:"name"`
	Category         string  `json:"category"`
	SaleUnit         string  `json:"sale_unit"`
	BaseUnit         string  `json:"base_unit"`
	UnitsPerSaleUnit float64 `json:"units_per_sale_unit"`
	Quantity         float64 `json:"quantity"`
	AlertQuantity    float64 `json:"alert_quantity"`
}

func (h *Handler) CreateStockItem(c *gin.Context) {
	var body createStockItemRequest
	if !bind(c, &body) {
		return
	}
	item, err := h.service.CreateStockItem(c.Request.Context(), CreateStockItemInput{RestaurantID: c.Param("restaurant_id"), Name: body.Name, Category: body.Category, SaleUnit: body.SaleUnit, BaseUnit: body.BaseUnit, UnitsPerSaleUnit: body.UnitsPerSaleUnit, Quantity: body.Quantity, AlertQuantity: body.AlertQuantity, ActorID: actorID(c)})
	if h.handleError(c, err, "create stock item") {
		return
	}
	httpx.Created(c, item)
}

func (h *Handler) ListStock(c *gin.Context) {
	items, movements := h.service.ListStock(c.Request.Context(), c.Param("restaurant_id"))
	httpx.OK(c, gin.H{"items": items, "movements": movements})
}

type moveStockRequest struct {
	ItemID   string  `json:"item_id"`
	Type     string  `json:"type"`
	Quantity float64 `json:"quantity"`
	Reason   string  `json:"reason"`
}

func (h *Handler) MoveStock(c *gin.Context) {
	var body moveStockRequest
	if !bind(c, &body) {
		return
	}
	movement, err := h.service.MoveStock(c.Request.Context(), MoveStockInput{RestaurantID: c.Param("restaurant_id"), ItemID: body.ItemID, Type: body.Type, Quantity: body.Quantity, Reason: body.Reason, ActorID: actorID(c)})
	if h.handleError(c, err, "move stock") {
		return
	}
	httpx.Created(c, movement)
}

type createDebtRequest struct {
	OrderID  string   `json:"order_id"`
	Customer Customer `json:"customer"`
	Currency string   `json:"currency"`
	Amount   float64  `json:"amount"`
	DueDate  string   `json:"due_date"`
	Notes    string   `json:"notes"`
}

func (h *Handler) CreateDebt(c *gin.Context) {
	var body createDebtRequest
	if !bind(c, &body) {
		return
	}
	debt, err := h.service.CreateDebt(c.Request.Context(), CreateDebtInput{RestaurantID: c.Param("restaurant_id"), OrderID: body.OrderID, Customer: body.Customer, Currency: body.Currency, Amount: body.Amount, DueDate: body.DueDate, Notes: body.Notes, ActorID: actorID(c)})
	if h.handleError(c, err, "create debt") {
		return
	}
	httpx.Created(c, debt)
}

func (h *Handler) ListDebts(c *gin.Context) {
	httpx.OK(c, gin.H{"debts": h.service.ListDebts(c.Request.Context(), c.Param("restaurant_id"))})
}

type payDebtRequest struct {
	Amount    float64 `json:"amount"`
	Method    string  `json:"method"`
	Reference string  `json:"reference"`
}

func (h *Handler) PayDebt(c *gin.Context) {
	var body payDebtRequest
	if !bind(c, &body) {
		return
	}
	debt, err := h.service.PayDebt(c.Request.Context(), PayDebtInput{RestaurantID: c.Param("restaurant_id"), DebtID: c.Param("debt_id"), Amount: body.Amount, Method: body.Method, Reference: body.Reference, ActorID: actorID(c)})
	if h.handleError(c, err, "pay debt") {
		return
	}
	httpx.OK(c, debt)
}

func (h *Handler) ListAudit(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	httpx.OK(c, gin.H{"entries": h.service.ListAudit(c.Request.Context(), c.Param("restaurant_id"), limit)})
}

func (h *Handler) DailySummary(c *gin.Context) {
	location := time.FixedZone("Africa/Kinshasa", 60*60)
	date := time.Now().In(location)
	if raw := c.Query("date"); raw != "" {
		if parsed, err := time.ParseInLocation(time.DateOnly, raw, location); err == nil {
			date = parsed
		}
	}
	httpx.OK(c, h.service.DailySummary(c.Request.Context(), c.Param("restaurant_id"), date))
}

func bind(c *gin.Context, destination any) bool {
	if err := c.ShouldBindJSON(destination); err != nil {
		httpx.BadRequest(c, "invalid request body", map[string]string{"body": err.Error()})
		return false
	}
	return true
}

func actorID(c *gin.Context) string {
	raw, ok := c.Get(httpserver.RestaurantClaimsContextKey)
	if !ok {
		return "unknown"
	}
	claims, ok := raw.(jwt.RestaurantClaims)
	if !ok {
		return "unknown"
	}
	return claims.StaffID
}

func (h *Handler) handleError(c *gin.Context, err error, operation string) bool {
	if err == nil {
		return false
	}
	if details, ok := err.(validation.Errors); ok {
		httpx.BadRequest(c, "invalid local operation", details)
		return true
	}
	if errors.Is(err, ErrNotFound) {
		httpx.NotFound(c, "resource not found")
		return true
	}
	if errors.Is(err, ErrConflict) {
		httpx.BadRequest(c, "operation conflicts with the current restaurant state", nil)
		return true
	}
	h.logger.Error(operation+" failed", "error", err)
	httpx.InternalServerError(c, "could not "+operation)
	return true
}
