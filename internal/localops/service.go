package localops

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"mezani-resto-api/internal/shared/money"
	"mezani-resto-api/internal/shared/validation"
)

var (
	ErrNotFound = errors.New("local operation not found")
	ErrConflict = errors.New("local operation conflict")
)

type IDGenerator interface{ New(prefix string) string }

type OpenCashInput struct {
	RestaurantID string
	Opening      MoneyBalance
	ActorID      string
}

type CloseCashInput struct {
	RestaurantID string
	SessionID    string
	Counted      MoneyBalance
	ActorID      string
	Reason       string
}

type RecordSaleInput struct {
	RestaurantID   string
	CashSessionID  string
	OrderID        string
	IdempotencyKey string
	TotalAmount    float64
	TotalCurrency  string
	CDFPerUSD      float64
	Tenders        []Tender
	Customer       *Customer
	DueDate        string
	Notes          string
	ActorID        string
}

type CreateStockItemInput struct {
	RestaurantID     string
	Name             string
	Category         string
	SaleUnit         string
	BaseUnit         string
	UnitsPerSaleUnit float64
	Quantity         float64
	AlertQuantity    float64
	ActorID          string
}

type MoveStockInput struct {
	RestaurantID string
	ItemID       string
	Type         string
	Quantity     float64
	Reason       string
	ActorID      string
}

type CreateDebtInput struct {
	RestaurantID string
	OrderID      string
	Customer     Customer
	Currency     string
	Amount       float64
	DueDate      string
	Notes        string
	ActorID      string
}

type PayDebtInput struct {
	RestaurantID string
	DebtID       string
	Amount       float64
	Method       string
	Reference    string
	ActorID      string
}

type restaurantState struct {
	settings     Settings
	cashSessions []CashSession
	sales        []Sale
	stock        []StockItem
	movements    []StockMovement
	debts        []Debt
	audit        []AuditEntry
}

type Service struct {
	mu     sync.RWMutex
	ids    IDGenerator
	states map[string]*restaurantState
}

func NewService(ids IDGenerator) *Service {
	return &Service{ids: ids, states: make(map[string]*restaurantState)}
}

func defaultSettings(restaurantID string) Settings {
	return Settings{
		RestaurantID: restaurantID, Timezone: "Africa/Kinshasa", PrimaryCurrency: money.CurrencyCDF,
		AcceptedCurrencies: []string{money.CurrencyCDF, money.CurrencyUSD}, CDFPerUSD: 2800,
		PaymentMethods:       []string{"cash", "mobile_money", "card", "bank_transfer", "credit"},
		MobileMoneyProviders: []string{"mpesa", "airtel_money", "orange_money"},
		UpdatedAt:            time.Now().UTC(),
	}
}

func (s *Service) state(restaurantID string) *restaurantState {
	state := s.states[restaurantID]
	if state == nil {
		state = &restaurantState{settings: defaultSettings(restaurantID)}
		s.states[restaurantID] = state
	}
	return state
}

func (s *Service) GetSettings(_ context.Context, restaurantID string) Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state(restaurantID).settings
}

func (s *Service) UpdateSettings(_ context.Context, settings Settings, actorID string) (Settings, error) {
	details := validation.NewErrors()
	settings.RestaurantID = strings.TrimSpace(settings.RestaurantID)
	settings.PrimaryCurrency = money.NormalizeCurrency(settings.PrimaryCurrency)
	if settings.RestaurantID == "" {
		details.Add("restaurant_id", "restaurant_id is required")
	}
	if !money.IsSupportedCurrency(settings.PrimaryCurrency) {
		details.Add("primary_currency", "must be CDF or USD")
	}
	if settings.CDFPerUSD <= 0 {
		details.Add("cdf_per_usd", "must be greater than zero")
	}
	if strings.TrimSpace(settings.Timezone) == "" {
		settings.Timezone = "Africa/Kinshasa"
	}
	accepted := make([]string, 0, len(settings.AcceptedCurrencies))
	seen := map[string]bool{}
	for _, value := range settings.AcceptedCurrencies {
		currency := money.NormalizeCurrency(value)
		if !money.IsSupportedCurrency(currency) {
			details.Add("accepted_currencies", "only CDF and USD are supported")
			continue
		}
		if !seen[currency] {
			accepted = append(accepted, currency)
			seen[currency] = true
		}
	}
	if len(accepted) == 0 {
		details.Add("accepted_currencies", "at least one currency is required")
	}
	if details.HasAny() {
		return Settings{}, details
	}
	settings.AcceptedCurrencies = accepted
	settings.UpdatedAt = time.Now().UTC()
	settings.UpdatedBy = actorID
	s.mu.Lock()
	defer s.mu.Unlock()
	state := s.state(settings.RestaurantID)
	state.settings = settings
	s.appendAudit(state, settings.RestaurantID, actorID, "settings.updated", "local_settings", settings.RestaurantID, "", map[string]any{"cdf_per_usd": settings.CDFPerUSD})
	return settings, nil
}

func (s *Service) OpenCash(_ context.Context, input OpenCashInput) (CashSession, error) {
	details := validation.NewErrors()
	if strings.TrimSpace(input.RestaurantID) == "" {
		details.Add("restaurant_id", "restaurant_id is required")
	}
	if input.Opening.CDF < 0 || input.Opening.USD < 0 {
		details.Add("opening_balance", "balances cannot be negative")
	}
	if details.HasAny() {
		return CashSession{}, details
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	state := s.state(input.RestaurantID)
	for _, session := range state.cashSessions {
		if session.Status == CashStatusOpen {
			return CashSession{}, ErrConflict
		}
	}
	now := time.Now().UTC()
	session := CashSession{ID: s.ids.New("cash"), RestaurantID: input.RestaurantID, Status: CashStatusOpen, OpeningBalance: input.Opening, ExpectedBalance: input.Opening, OpenedBy: input.ActorID, OpenedAt: now}
	state.cashSessions = append(state.cashSessions, session)
	s.appendAudit(state, input.RestaurantID, input.ActorID, "cash.opened", "cash_session", session.ID, "", map[string]any{"opening_balance": input.Opening})
	return session, nil
}

func (s *Service) CurrentCash(_ context.Context, restaurantID string) (CashSession, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	state := s.states[restaurantID]
	if state == nil {
		return CashSession{}, ErrNotFound
	}
	for index := len(state.cashSessions) - 1; index >= 0; index-- {
		if state.cashSessions[index].Status == CashStatusOpen {
			return state.cashSessions[index], nil
		}
	}
	return CashSession{}, ErrNotFound
}

func (s *Service) ListCash(_ context.Context, restaurantID string) []CashSession {
	s.mu.RLock()
	defer s.mu.RUnlock()
	state := s.states[restaurantID]
	if state == nil {
		return []CashSession{}
	}
	return append([]CashSession(nil), state.cashSessions...)
}

func (s *Service) CloseCash(_ context.Context, input CloseCashInput) (CashSession, error) {
	if input.Counted.CDF < 0 || input.Counted.USD < 0 {
		details := validation.NewErrors()
		details.Add("counted_balance", "balances cannot be negative")
		return CashSession{}, details
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	state := s.state(input.RestaurantID)
	for index := range state.cashSessions {
		session := &state.cashSessions[index]
		if session.ID != input.SessionID {
			continue
		}
		if session.Status != CashStatusOpen {
			return CashSession{}, ErrConflict
		}
		now := time.Now().UTC()
		variance := MoneyBalance{CDF: money.Round(input.Counted.CDF-session.ExpectedBalance.CDF, money.CurrencyCDF), USD: money.Round(input.Counted.USD-session.ExpectedBalance.USD, money.CurrencyUSD)}
		session.Status = CashStatusClosed
		session.CountedBalance = &input.Counted
		session.Variance = &variance
		session.ClosedBy = input.ActorID
		session.ClosedAt = &now
		s.appendAudit(state, input.RestaurantID, input.ActorID, "cash.closed", "cash_session", session.ID, input.Reason, map[string]any{"variance": variance})
		return *session, nil
	}
	return CashSession{}, ErrNotFound
}

func (s *Service) RecordSale(_ context.Context, input RecordSaleInput) (Sale, *Debt, error) {
	details := validateSale(input)
	if details.HasAny() {
		return Sale{}, nil, details
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	state := s.state(input.RestaurantID)
	for _, sale := range state.sales {
		if input.IdempotencyKey != "" && sale.IdempotencyKey == input.IdempotencyKey {
			return sale, findDebtForSale(state.debts, sale.ID), nil
		}
	}
	var session *CashSession
	for index := range state.cashSessions {
		if state.cashSessions[index].ID == input.CashSessionID && state.cashSessions[index].Status == CashStatusOpen {
			session = &state.cashSessions[index]
			break
		}
	}
	if session == nil {
		return Sale{}, nil, ErrConflict
	}
	rate := input.CDFPerUSD
	if rate <= 0 {
		rate = state.settings.CDFPerUSD
	}
	totalCurrency := money.NormalizeCurrency(input.TotalCurrency)
	paid := 0.0
	for _, tender := range input.Tenders {
		converted, ok := money.Convert(tender.Amount, tender.Currency, totalCurrency, rate)
		if !ok {
			return Sale{}, nil, ErrConflict
		}
		paid += converted
		if tender.Method == "cash" {
			if money.NormalizeCurrency(tender.Currency) == money.CurrencyCDF {
				session.CashSales.CDF += money.Round(tender.Amount, money.CurrencyCDF)
			} else {
				session.CashSales.USD += money.Round(tender.Amount, money.CurrencyUSD)
			}
		}
	}
	paid = money.Round(paid, totalCurrency)
	credit := money.Round(math.Max(input.TotalAmount-paid, 0), totalCurrency)
	change := money.Round(math.Max(paid-input.TotalAmount, 0), totalCurrency)
	if credit > 0 && (input.Customer == nil || strings.TrimSpace(input.Customer.Name) == "" || strings.TrimSpace(input.Customer.Phone) == "") {
		return Sale{}, nil, ErrConflict
	}
	status := PaymentStatusPaid
	if credit > 0 {
		status = PaymentStatusPartialCredit
	}
	now := time.Now().UTC()
	sale := Sale{ID: s.ids.New("sale"), RestaurantID: input.RestaurantID, CashSessionID: session.ID, OrderID: input.OrderID, IdempotencyKey: input.IdempotencyKey, TotalAmount: money.Round(input.TotalAmount, totalCurrency), TotalCurrency: totalCurrency, CDFPerUSD: rate, Tenders: append([]Tender(nil), input.Tenders...), PaidAmount: math.Min(paid, input.TotalAmount), CreditAmount: credit, ChangeAmount: change, PaymentStatus: status, Customer: input.Customer, CreatedBy: input.ActorID, CreatedAt: now}
	state.sales = append(state.sales, sale)
	session.ExpectedBalance = MoneyBalance{CDF: money.Round(session.OpeningBalance.CDF+session.CashSales.CDF, money.CurrencyCDF), USD: money.Round(session.OpeningBalance.USD+session.CashSales.USD, money.CurrencyUSD)}
	var debt *Debt
	if credit > 0 {
		created := Debt{ID: s.ids.New("debt"), RestaurantID: input.RestaurantID, SaleID: sale.ID, OrderID: input.OrderID, Customer: *input.Customer, Currency: totalCurrency, OriginalAmount: credit, Balance: credit, Status: DebtStatusOpen, DueDate: input.DueDate, Notes: input.Notes, Payments: []DebtPayment{}, CreatedBy: input.ActorID, CreatedAt: now, UpdatedAt: now}
		state.debts = append(state.debts, created)
		debt = &created
	}
	s.appendAudit(state, input.RestaurantID, input.ActorID, "sale.recorded", "sale", sale.ID, "", map[string]any{"total": sale.TotalAmount, "currency": sale.TotalCurrency, "credit": credit})
	return sale, debt, nil
}

func validateSale(input RecordSaleInput) validation.Errors {
	details := validation.NewErrors()
	if strings.TrimSpace(input.RestaurantID) == "" {
		details.Add("restaurant_id", "restaurant_id is required")
	}
	if strings.TrimSpace(input.CashSessionID) == "" {
		details.Add("cash_session_id", "cash_session_id is required")
	}
	if input.TotalAmount <= 0 {
		details.Add("total_amount", "must be greater than zero")
	}
	if !money.IsSupportedCurrency(input.TotalCurrency) {
		details.Add("total_currency", "must be CDF or USD")
	}
	for index, tender := range input.Tenders {
		if tender.Amount <= 0 {
			details.Add(fmt.Sprintf("tenders[%d].amount", index), "must be greater than zero")
		}
		if !money.IsSupportedCurrency(tender.Currency) {
			details.Add(fmt.Sprintf("tenders[%d].currency", index), "must be CDF or USD")
		}
		if !isPaymentMethod(tender.Method) {
			details.Add(fmt.Sprintf("tenders[%d].method", index), "unsupported payment method")
		}
		if tender.Method == "mobile_money" && strings.TrimSpace(tender.Provider) == "" {
			details.Add(fmt.Sprintf("tenders[%d].provider", index), "provider is required for mobile money")
		}
	}
	return details
}

func isPaymentMethod(value string) bool {
	switch value {
	case "cash", "mobile_money", "card", "bank_transfer":
		return true
	default:
		return false
	}
}

func (s *Service) ListSales(_ context.Context, restaurantID string) []Sale {
	s.mu.RLock()
	defer s.mu.RUnlock()
	state := s.states[restaurantID]
	if state == nil {
		return []Sale{}
	}
	return append([]Sale(nil), state.sales...)
}

func (s *Service) CreateStockItem(_ context.Context, input CreateStockItemInput) (StockItem, error) {
	details := validation.NewErrors()
	if strings.TrimSpace(input.Name) == "" {
		details.Add("name", "name is required")
	}
	if strings.TrimSpace(input.SaleUnit) == "" {
		details.Add("sale_unit", "sale_unit is required")
	}
	if strings.TrimSpace(input.BaseUnit) == "" {
		details.Add("base_unit", "base_unit is required")
	}
	if input.UnitsPerSaleUnit <= 0 {
		details.Add("units_per_sale_unit", "must be greater than zero")
	}
	if input.Quantity < 0 || input.AlertQuantity < 0 {
		details.Add("quantity", "quantities cannot be negative")
	}
	if details.HasAny() {
		return StockItem{}, details
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	state := s.state(input.RestaurantID)
	now := time.Now().UTC()
	item := StockItem{ID: s.ids.New("stock"), RestaurantID: input.RestaurantID, Name: strings.TrimSpace(input.Name), Category: strings.TrimSpace(input.Category), SaleUnit: strings.TrimSpace(input.SaleUnit), BaseUnit: strings.TrimSpace(input.BaseUnit), UnitsPerSaleUnit: input.UnitsPerSaleUnit, Quantity: input.Quantity, AlertQuantity: input.AlertQuantity, UpdatedAt: now}
	state.stock = append(state.stock, item)
	s.appendAudit(state, input.RestaurantID, input.ActorID, "stock.item_created", "stock_item", item.ID, "", map[string]any{"quantity": item.Quantity})
	return item, nil
}

func (s *Service) ListStock(_ context.Context, restaurantID string) ([]StockItem, []StockMovement) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	state := s.states[restaurantID]
	if state == nil {
		return []StockItem{}, []StockMovement{}
	}
	return append([]StockItem(nil), state.stock...), append([]StockMovement(nil), state.movements...)
}

func (s *Service) MoveStock(_ context.Context, input MoveStockInput) (StockMovement, error) {
	details := validation.NewErrors()
	if input.Quantity <= 0 {
		details.Add("quantity", "must be greater than zero")
	}
	if !isMovementType(input.Type) {
		details.Add("type", "must be entry, exit, loss, breakage or correction")
	}
	if (input.Type == "loss" || input.Type == "breakage" || input.Type == "correction") && strings.TrimSpace(input.Reason) == "" {
		details.Add("reason", "reason is required")
	}
	if details.HasAny() {
		return StockMovement{}, details
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	state := s.state(input.RestaurantID)
	for index := range state.stock {
		item := &state.stock[index]
		if item.ID != input.ItemID {
			continue
		}
		previous := item.Quantity
		delta := input.Quantity
		if input.Type != "entry" {
			delta = -input.Quantity
		}
		if previous+delta < 0 {
			return StockMovement{}, ErrConflict
		}
		item.Quantity = previous + delta
		item.UpdatedAt = time.Now().UTC()
		movement := StockMovement{ID: s.ids.New("move"), RestaurantID: input.RestaurantID, ItemID: item.ID, Type: input.Type, Quantity: input.Quantity, PreviousStock: previous, NewStock: item.Quantity, Reason: input.Reason, CreatedBy: input.ActorID, CreatedAt: item.UpdatedAt}
		state.movements = append(state.movements, movement)
		s.appendAudit(state, input.RestaurantID, input.ActorID, "stock."+input.Type, "stock_item", item.ID, input.Reason, map[string]any{"previous": previous, "new": item.Quantity})
		return movement, nil
	}
	return StockMovement{}, ErrNotFound
}

func isMovementType(value string) bool {
	switch value {
	case "entry", "exit", "loss", "breakage", "correction":
		return true
	default:
		return false
	}
}

func (s *Service) CreateDebt(_ context.Context, input CreateDebtInput) (Debt, error) {
	details := validation.NewErrors()
	if strings.TrimSpace(input.Customer.Name) == "" {
		details.Add("customer.name", "name is required")
	}
	if strings.TrimSpace(input.Customer.Phone) == "" {
		details.Add("customer.phone", "phone is required")
	}
	if !money.IsSupportedCurrency(input.Currency) {
		details.Add("currency", "must be CDF or USD")
	}
	if input.Amount <= 0 {
		details.Add("amount", "must be greater than zero")
	}
	if details.HasAny() {
		return Debt{}, details
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	state := s.state(input.RestaurantID)
	now := time.Now().UTC()
	currency := money.NormalizeCurrency(input.Currency)
	debt := Debt{ID: s.ids.New("debt"), RestaurantID: input.RestaurantID, OrderID: input.OrderID, Customer: input.Customer, Currency: currency, OriginalAmount: money.Round(input.Amount, currency), Balance: money.Round(input.Amount, currency), Status: DebtStatusOpen, DueDate: input.DueDate, Notes: input.Notes, Payments: []DebtPayment{}, CreatedBy: input.ActorID, CreatedAt: now, UpdatedAt: now}
	state.debts = append(state.debts, debt)
	s.appendAudit(state, input.RestaurantID, input.ActorID, "debt.created", "debt", debt.ID, input.Notes, map[string]any{"amount": debt.OriginalAmount, "currency": currency})
	return debt, nil
}

func (s *Service) ListDebts(_ context.Context, restaurantID string) []Debt {
	s.mu.RLock()
	defer s.mu.RUnlock()
	state := s.states[restaurantID]
	if state == nil {
		return []Debt{}
	}
	return append([]Debt(nil), state.debts...)
}

func (s *Service) PayDebt(_ context.Context, input PayDebtInput) (Debt, error) {
	details := validation.NewErrors()
	if input.Amount <= 0 {
		details.Add("amount", "must be greater than zero")
	}
	if !isPaymentMethod(input.Method) {
		details.Add("method", "unsupported payment method")
	}
	if details.HasAny() {
		return Debt{}, details
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	state := s.state(input.RestaurantID)
	for index := range state.debts {
		debt := &state.debts[index]
		if debt.ID != input.DebtID {
			continue
		}
		if debt.Status == DebtStatusPaid {
			return Debt{}, ErrConflict
		}
		amount := money.Round(input.Amount, debt.Currency)
		if amount > debt.Balance {
			return Debt{}, ErrConflict
		}
		payment := DebtPayment{ID: s.ids.New("debtpay"), Amount: amount, Method: input.Method, Reference: input.Reference, CreatedBy: input.ActorID, CreatedAt: time.Now().UTC()}
		debt.Payments = append(debt.Payments, payment)
		debt.PaidAmount = money.Round(debt.PaidAmount+amount, debt.Currency)
		debt.Balance = money.Round(debt.OriginalAmount-debt.PaidAmount, debt.Currency)
		if debt.Balance <= 0 {
			debt.Status = DebtStatusPaid
		}
		debt.UpdatedAt = payment.CreatedAt
		s.appendAudit(state, input.RestaurantID, input.ActorID, "debt.payment_recorded", "debt", debt.ID, "", map[string]any{"amount": amount, "method": input.Method})
		return *debt, nil
	}
	return Debt{}, ErrNotFound
}

func (s *Service) ListAudit(_ context.Context, restaurantID string, limit int) []AuditEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	state := s.states[restaurantID]
	if state == nil {
		return []AuditEntry{}
	}
	entries := append([]AuditEntry(nil), state.audit...)
	sort.Slice(entries, func(i, j int) bool { return entries[i].OccurredAt.After(entries[j].OccurredAt) })
	if limit > 0 && len(entries) > limit {
		entries = entries[:limit]
	}
	return entries
}

func (s *Service) DailySummary(_ context.Context, restaurantID string, date time.Time) DailySummary {
	s.mu.RLock()
	defer s.mu.RUnlock()
	summary := DailySummary{Date: date.Format(time.DateOnly)}
	state := s.states[restaurantID]
	if state == nil {
		return summary
	}
	settings := state.settings
	for _, sale := range state.sales {
		if sale.CreatedAt.In(date.Location()).Format(time.DateOnly) != summary.Date {
			continue
		}
		summary.SalesCount++
		if sale.TotalCurrency == money.CurrencyCDF {
			summary.Sales.CDF += sale.TotalAmount
		} else {
			summary.Sales.USD += sale.TotalAmount
		}
		for _, tender := range sale.Tenders {
			if tender.Method != "cash" {
				continue
			}
			if money.NormalizeCurrency(tender.Currency) == money.CurrencyCDF {
				summary.CashSales.CDF += tender.Amount
			} else {
				summary.CashSales.USD += tender.Amount
			}
		}
	}
	for _, debt := range state.debts {
		if debt.Status == DebtStatusPaid {
			continue
		}
		if debt.Currency == money.CurrencyCDF {
			summary.OutstandingCredit.CDF += debt.Balance
		} else {
			summary.OutstandingCredit.USD += debt.Balance
		}
	}
	for _, item := range state.stock {
		if item.Quantity <= item.AlertQuantity {
			summary.LowStockCount++
		}
	}
	for index := len(state.cashSessions) - 1; index >= 0; index-- {
		if state.cashSessions[index].Status == CashStatusOpen {
			current := state.cashSessions[index]
			summary.CurrentCash = &current
			break
		}
	}
	summary.Sales.CDF = money.Round(summary.Sales.CDF, money.CurrencyCDF)
	summary.Sales.USD = money.Round(summary.Sales.USD, money.CurrencyUSD)
	summary.CashSales.CDF = money.Round(summary.CashSales.CDF, money.CurrencyCDF)
	summary.CashSales.USD = money.Round(summary.CashSales.USD, money.CurrencyUSD)
	_ = settings
	return summary
}

func (s *Service) appendAudit(state *restaurantState, restaurantID, actorID, action, resource, resourceID, reason string, details map[string]any) {
	state.audit = append(state.audit, AuditEntry{ID: s.ids.New("audit"), RestaurantID: restaurantID, ActorID: actorID, Action: action, Resource: resource, ResourceID: resourceID, Reason: reason, Details: details, OccurredAt: time.Now().UTC()})
}

func findDebtForSale(debts []Debt, saleID string) *Debt {
	for _, debt := range debts {
		if debt.SaleID == saleID {
			copy := debt
			return &copy
		}
	}
	return nil
}
