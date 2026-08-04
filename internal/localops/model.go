package localops

import "time"

const (
	CashStatusOpen   = "open"
	CashStatusClosed = "closed"

	PaymentStatusPaid          = "paid"
	PaymentStatusPartialCredit = "partial_credit"

	DebtStatusOpen = "open"
	DebtStatusPaid = "paid"
)

type Settings struct {
	RestaurantID         string    `json:"restaurant_id"`
	Commune              string    `json:"commune"`
	Quarter              string    `json:"quarter"`
	Timezone             string    `json:"timezone"`
	PrimaryCurrency      string    `json:"primary_currency"`
	AcceptedCurrencies   []string  `json:"accepted_currencies"`
	CDFPerUSD            float64   `json:"cdf_per_usd"`
	PaymentMethods       []string  `json:"payment_methods"`
	MobileMoneyProviders []string  `json:"mobile_money_providers"`
	UpdatedAt            time.Time `json:"updated_at"`
	UpdatedBy            string    `json:"updated_by"`
}

type MoneyBalance struct {
	CDF float64 `json:"cdf"`
	USD float64 `json:"usd"`
}

type CashSession struct {
	ID              string        `json:"id"`
	RestaurantID    string        `json:"restaurant_id"`
	Status          string        `json:"status"`
	OpeningBalance  MoneyBalance  `json:"opening_balance"`
	CashSales       MoneyBalance  `json:"cash_sales"`
	ExpectedBalance MoneyBalance  `json:"expected_balance"`
	CountedBalance  *MoneyBalance `json:"counted_balance,omitempty"`
	Variance        *MoneyBalance `json:"variance,omitempty"`
	OpenedBy        string        `json:"opened_by"`
	ClosedBy        string        `json:"closed_by,omitempty"`
	OpenedAt        time.Time     `json:"opened_at"`
	ClosedAt        *time.Time    `json:"closed_at,omitempty"`
}

type Tender struct {
	Method    string  `json:"method"`
	Currency  string  `json:"currency"`
	Amount    float64 `json:"amount"`
	Provider  string  `json:"provider,omitempty"`
	Reference string  `json:"reference,omitempty"`
}

type Customer struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

type Sale struct {
	ID             string    `json:"id"`
	RestaurantID   string    `json:"restaurant_id"`
	CashSessionID  string    `json:"cash_session_id"`
	OrderID        string    `json:"order_id"`
	IdempotencyKey string    `json:"idempotency_key"`
	TotalAmount    float64   `json:"total_amount"`
	TotalCurrency  string    `json:"total_currency"`
	CDFPerUSD      float64   `json:"cdf_per_usd"`
	Tenders        []Tender  `json:"tenders"`
	PaidAmount     float64   `json:"paid_amount"`
	CreditAmount   float64   `json:"credit_amount"`
	ChangeAmount   float64   `json:"change_amount"`
	PaymentStatus  string    `json:"payment_status"`
	Customer       *Customer `json:"customer,omitempty"`
	CreatedBy      string    `json:"created_by"`
	CreatedAt      time.Time `json:"created_at"`
}

type StockItem struct {
	ID               string    `json:"id"`
	RestaurantID     string    `json:"restaurant_id"`
	Name             string    `json:"name"`
	Category         string    `json:"category"`
	SaleUnit         string    `json:"sale_unit"`
	BaseUnit         string    `json:"base_unit"`
	UnitsPerSaleUnit float64   `json:"units_per_sale_unit"`
	Quantity         float64   `json:"quantity"`
	AlertQuantity    float64   `json:"alert_quantity"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type StockMovement struct {
	ID            string    `json:"id"`
	RestaurantID  string    `json:"restaurant_id"`
	ItemID        string    `json:"item_id"`
	Type          string    `json:"type"`
	Quantity      float64   `json:"quantity"`
	PreviousStock float64   `json:"previous_stock"`
	NewStock      float64   `json:"new_stock"`
	Reason        string    `json:"reason"`
	CreatedBy     string    `json:"created_by"`
	CreatedAt     time.Time `json:"created_at"`
}

type DebtPayment struct {
	ID        string    `json:"id"`
	Amount    float64   `json:"amount"`
	Method    string    `json:"method"`
	Reference string    `json:"reference,omitempty"`
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}

type Debt struct {
	ID             string        `json:"id"`
	RestaurantID   string        `json:"restaurant_id"`
	SaleID         string        `json:"sale_id,omitempty"`
	OrderID        string        `json:"order_id,omitempty"`
	Customer       Customer      `json:"customer"`
	Currency       string        `json:"currency"`
	OriginalAmount float64       `json:"original_amount"`
	PaidAmount     float64       `json:"paid_amount"`
	Balance        float64       `json:"balance"`
	Status         string        `json:"status"`
	DueDate        string        `json:"due_date,omitempty"`
	Notes          string        `json:"notes,omitempty"`
	Payments       []DebtPayment `json:"payments"`
	CreatedBy      string        `json:"created_by"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}

type AuditEntry struct {
	ID           string         `json:"id"`
	RestaurantID string         `json:"restaurant_id"`
	ActorID      string         `json:"actor_id"`
	Action       string         `json:"action"`
	Resource     string         `json:"resource"`
	ResourceID   string         `json:"resource_id"`
	Reason       string         `json:"reason,omitempty"`
	Details      map[string]any `json:"details,omitempty"`
	OccurredAt   time.Time      `json:"occurred_at"`
}

type DailySummary struct {
	Date              string       `json:"date"`
	SalesCount        int          `json:"sales_count"`
	Sales             MoneyBalance `json:"sales"`
	CashSales         MoneyBalance `json:"cash_sales"`
	OutstandingCredit MoneyBalance `json:"outstanding_credit"`
	LowStockCount     int          `json:"low_stock_count"`
	CurrentCash       *CashSession `json:"current_cash_session,omitempty"`
}
