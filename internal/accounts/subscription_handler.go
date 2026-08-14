package accounts

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"mezani-resto-api/internal/platform/httpx"
)

type createSubscriptionPlanRequest struct {
	Code                string `json:"code"`
	Name                string `json:"name"`
	Description         string `json:"description"`
	PriceAmountMinor    int64  `json:"price_amount_minor"`
	Currency            string `json:"currency"`
	BillingPeriodMonths int    `json:"billing_period_months"`
	MaxEstablishments   *int   `json:"max_establishments"`
	Status              string `json:"status"`
	SortOrder           int    `json:"sort_order"`
}

type updateSubscriptionPlanRequest struct {
	Name                *string `json:"name"`
	Description         *string `json:"description"`
	PriceAmountMinor    *int64  `json:"price_amount_minor"`
	Currency            *string `json:"currency"`
	BillingPeriodMonths *int    `json:"billing_period_months"`
	MaxEstablishments   *int    `json:"max_establishments"`
	Status              *string `json:"status"`
	SortOrder           *int    `json:"sort_order"`
}

type createSubscriptionCheckoutRequest struct {
	PlanID        string `json:"plan_id"`
	Email         string `json:"email"`
	Phone         string `json:"phone"`
	PaymentMethod string `json:"payment_method"`
}

type confirmSubscriptionCheckoutRequest struct {
	ProviderReference string `json:"provider_reference"`
}

type simulateSubscriptionPaymentRequest struct {
	ProviderReference string `json:"provider_reference"`
}

type activateSubscriptionRequest struct {
	Key string `json:"key"`
}

func (h *Handler) ListSubscriptionPlans(c *gin.Context) {
	items, err := h.service.ListSubscriptionPlans(c.Request.Context())
	if h.handleError(c, err, "list subscription plans") {
		return
	}
	responses := make([]subscriptionPlanResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, subscriptionPlanResponseFrom(item))
	}
	httpx.OK(c, gin.H{"plans": responses})
}

func (h *Handler) CreateSubscriptionCheckout(c *gin.Context) {
	var body createSubscriptionCheckoutRequest
	if !bindJSON(c, &body) {
		return
	}
	checkout, err := h.service.CreateSubscriptionCheckout(c.Request.Context(), CreateSubscriptionCheckoutInput(body))
	if h.handleError(c, err, "create subscription checkout") {
		return
	}
	httpx.Created(c, subscriptionCheckoutResponseFrom(checkout))
}

func (h *Handler) CurrentSubscription(c *gin.Context) {
	claims, ok := accountClaims(c)
	if !ok {
		return
	}
	entitlement, err := h.service.CurrentSubscription(c.Request.Context(), claims.Subject, claims.OrganizationID)
	if h.handleError(c, err, "get current subscription") {
		return
	}
	httpx.OK(c, subscriptionEntitlementResponseFrom(entitlement))
}

func (h *Handler) ActivateSubscription(c *gin.Context) {
	claims, ok := accountClaims(c)
	if !ok {
		return
	}
	var body activateSubscriptionRequest
	if !bindJSON(c, &body) {
		return
	}
	entitlement, err := h.service.ActivateSubscription(c.Request.Context(), claims.Subject, claims.OrganizationID, claims.Email, claims.Phone, body.Key)
	if h.handleError(c, err, "activate subscription") {
		return
	}
	httpx.OK(c, subscriptionEntitlementResponseFrom(entitlement))
}

func (h *Handler) CreateSubscriptionPlan(c *gin.Context) {
	var body createSubscriptionPlanRequest
	if !bindJSON(c, &body) {
		return
	}
	plan, err := h.service.CreateSubscriptionPlan(c.Request.Context(), CreateSubscriptionPlanInput(body))
	if h.handleError(c, err, "create subscription plan") {
		return
	}
	httpx.Created(c, subscriptionPlanResponseFrom(plan))
}

func (h *Handler) UpdateSubscriptionPlan(c *gin.Context) {
	var body updateSubscriptionPlanRequest
	maxEstablishmentsPresent, ok := jsonFieldPresent(c, "max_establishments")
	if !ok {
		return
	}
	if !bindJSON(c, &body) {
		return
	}
	input := UpdateSubscriptionPlanInput{
		Name:                 body.Name,
		Description:          body.Description,
		PriceAmountMinor:     body.PriceAmountMinor,
		Currency:             body.Currency,
		BillingPeriodMonths:  body.BillingPeriodMonths,
		MaxEstablishments:    body.MaxEstablishments,
		SetMaxEstablishments: maxEstablishmentsPresent,
		Status:               body.Status,
		SortOrder:            body.SortOrder,
	}
	plan, err := h.service.UpdateSubscriptionPlan(c.Request.Context(), c.Param("plan_id"), input)
	if h.handleError(c, err, "update subscription plan") {
		return
	}
	httpx.OK(c, subscriptionPlanResponseFrom(plan))
}

func (h *Handler) ConfirmSubscriptionCheckout(c *gin.Context) {
	var body confirmSubscriptionCheckoutRequest
	if !bindJSON(c, &body) {
		return
	}
	confirmed, err := h.service.ConfirmSubscriptionCheckout(c.Request.Context(), c.Param("checkout_id"), ConfirmSubscriptionCheckoutInput(body))
	if h.handleError(c, err, "confirm subscription checkout") {
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"checkout":                  subscriptionCheckoutResponseFrom(confirmed.Checkout),
		"plan":                      subscriptionPlanResponseFrom(confirmed.Plan),
		"activation_key":            confirmed.Key.Key,
		"activation_key_expires_at": confirmed.Key.ActivationKey.ExpiresAt,
	})
}

func (h *Handler) SimulateSubscriptionPayment(c *gin.Context) {
	if !h.paymentSandbox {
		httpx.NotFound(c, "payment sandbox is not enabled")
		return
	}
	var body simulateSubscriptionPaymentRequest
	if !bindOptionalJSON(c, &body) {
		return
	}
	reference := body.ProviderReference
	if reference == "" {
		reference = "sandbox-" + c.Param("checkout_id")
	}
	confirmed, err := h.service.ConfirmSubscriptionCheckout(c.Request.Context(), c.Param("checkout_id"), ConfirmSubscriptionCheckoutInput{
		ProviderReference: reference,
	})
	if h.handleError(c, err, "simulate subscription payment") {
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"mode":                      "sandbox",
		"checkout":                  subscriptionCheckoutResponseFrom(confirmed.Checkout),
		"plan":                      subscriptionPlanResponseFrom(confirmed.Plan),
		"activation_key":            confirmed.Key.Key,
		"activation_key_expires_at": confirmed.Key.ActivationKey.ExpiresAt,
	})
}

type subscriptionPlanResponse struct {
	ID                  string    `json:"id"`
	Code                string    `json:"code"`
	Name                string    `json:"name"`
	Description         string    `json:"description"`
	PriceAmountMinor    int64     `json:"price_amount_minor"`
	Currency            string    `json:"currency"`
	BillingPeriodMonths int       `json:"billing_period_months"`
	MaxEstablishments   *int      `json:"max_establishments"`
	Status              string    `json:"status"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

func subscriptionPlanResponseFrom(item SubscriptionPlan) subscriptionPlanResponse {
	return subscriptionPlanResponse{ID: item.ID, Code: item.Code, Name: item.Name, Description: item.Description, PriceAmountMinor: item.PriceAmountMinor, Currency: item.Currency, BillingPeriodMonths: item.BillingPeriodMonths, MaxEstablishments: cloneInt(item.MaxEstablishments), Status: item.Status, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt}
}

type subscriptionCheckoutResponse struct {
	ID            string                   `json:"id"`
	PlanID        string                   `json:"plan_id"`
	PaymentMethod string                   `json:"payment_method"`
	AmountMinor   int64                    `json:"amount_minor"`
	Currency      string                   `json:"currency"`
	Status        string                   `json:"status"`
	PaidAt        *time.Time               `json:"paid_at,omitempty"`
	CreatedAt     time.Time                `json:"created_at"`
	Plan          subscriptionPlanResponse `json:"plan"`
}

func subscriptionCheckoutResponseFrom(item SubscriptionCheckout) subscriptionCheckoutResponse {
	return subscriptionCheckoutResponse{ID: item.ID, PlanID: item.PlanID, PaymentMethod: item.PaymentMethod, AmountMinor: item.AmountMinor, Currency: item.Currency, Status: item.Status, PaidAt: item.PaidAt, CreatedAt: item.CreatedAt, Plan: subscriptionPlanResponseFrom(item.Plan)}
}

type subscriptionEntitlementResponse struct {
	Status            string                    `json:"status"`
	MaxEstablishments *int                      `json:"max_establishments"`
	ExpiresAt         *time.Time                `json:"expires_at,omitempty"`
	Plan              *subscriptionPlanResponse `json:"plan,omitempty"`
}

func subscriptionEntitlementResponseFrom(item SubscriptionEntitlement) subscriptionEntitlementResponse {
	response := subscriptionEntitlementResponse{Status: item.Status, MaxEstablishments: item.MaxEstablishments, ExpiresAt: item.ExpiresAt}
	if item.Plan != nil {
		plan := subscriptionPlanResponseFrom(*item.Plan)
		response.Plan = &plan
	}
	return response
}

func jsonFieldPresent(c *gin.Context, field string) (bool, bool) {
	raw, err := io.ReadAll(c.Request.Body)
	if err != nil {
		httpx.BadRequest(c, "invalid request body", map[string]string{"body": err.Error()})
		return false, false
	}
	c.Request.Body = io.NopCloser(bytes.NewReader(raw))
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(raw, &payload); err != nil {
		httpx.BadRequest(c, "invalid request body", map[string]string{"body": err.Error()})
		return false, false
	}
	_, ok := payload[field]
	return ok, true
}
