package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"mezani-resto-api/internal/config"
)

func TestHealthz(t *testing.T) {
	router := NewRouter(config.Config{AppEnv: "test"}, slog.Default())

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestCreateTableBookingValidation(t *testing.T) {
	router := NewRouter(config.Config{AppEnv: "test"}, slog.Default())

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/restaurants/resto_1/table_bookings",
		bytes.NewBufferString(`{"date":"bad","time":"19:00","number_of_guests":0,"guest_details":{}}`),
	)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestAPIKeyRequiredWhenConfigured(t *testing.T) {
	router := NewRouter(config.Config{
		AppEnv:  "test",
		APIKeys: map[string]struct{}{"secret": {}},
	}, slog.Default())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/restaurants/resto_1/menu", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
}

func TestListRestaurants(t *testing.T) {
	router := NewRouter(config.Config{AppEnv: "test"}, slog.Default())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/restaurants", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestAdminListRestaurantRoles(t *testing.T) {
	router := NewRouter(config.Config{AppEnv: "test"}, slog.Default())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/restaurants/restaurant_demo/roles", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestAdminListRestaurantGrades(t *testing.T) {
	router := NewRouter(config.Config{AppEnv: "test"}, slog.Default())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/restaurants/restaurant_demo/grades", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestPlatformCreatesRestaurantWithInitialAdmin(t *testing.T) {
	router := NewRouter(config.Config{AppEnv: "test"}, slog.Default())

	body := `{
		"name":"Cafe Platform",
		"slug":"cafe-platform",
		"type":"bar",
		"description":"Created by platform owners",
		"contact":{"email":"owner@example.com","phone":"+243000000002"},
		"address":{"line1":"2 Avenue Test","city":"Kinshasa","country":"CD"},
		"initial_admin":{
			"user_id":"user_initial_admin",
			"first_name":"Initial",
			"last_name":"Admin",
			"email":"initial@example.com",
			"phone":"+243000000003"
		}
	}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/platform/restaurants", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}
}

func TestRestaurantAdminCannotCreateRestaurant(t *testing.T) {
	router := NewRouter(config.Config{AppEnv: "test"}, slog.Default())

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/restaurants", bytes.NewBufferString(`{}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestRestaurantAdminAssignsStaffRole(t *testing.T) {
	router := NewRouter(config.Config{AppEnv: "test"}, slog.Default())

	body := `{
		"user_id":"user_waiter",
		"role_id":"restaurant_demo_role_waiter",
		"first_name":"Jean",
		"last_name":"Serveur",
		"email":"waiter@example.com",
		"phone":"+243000000004"
	}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/restaurants/restaurant_demo/staff", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}
}

func TestRestaurantOwnerRegistersWithCodeAndReceivesTokens(t *testing.T) {
	router := NewRouter(config.Config{AppEnv: "test"}, slog.Default())

	code := issueRestaurantRegistrationCode(t, router)

	body := `{
		"code":"` + code + `",
		"email":"owner.registered@example.com",
		"username":"owner_demo",
		"phone":"+243000000010",
		"password":"secret-password"
	}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/restaurants/restaurant_demo/auth/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d with body %s", http.StatusCreated, rec.Code, rec.Body.String())
	}

	var response authResponse
	decodeJSON(t, rec, &response)
	if response.Tokens.AccessToken == "" || response.Tokens.RefreshToken == "" {
		t.Fatalf("expected access and refresh tokens, got %+v", response.Tokens)
	}
	if response.Staff.Username != "owner_demo" {
		t.Fatalf("expected registered username, got %q", response.Staff.Username)
	}
}

func TestRestaurantStaffLoginReturnsTokens(t *testing.T) {
	router := NewRouter(config.Config{AppEnv: "test"}, slog.Default())

	code := issueRestaurantRegistrationCode(t, router)
	registerRestaurantOwner(t, router, code)

	body := `{
		"phone":"+243000000010",
		"password":"secret-password"
	}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/restaurants/restaurant_demo/auth/login", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d with body %s", http.StatusOK, rec.Code, rec.Body.String())
	}

	var response authResponse
	decodeJSON(t, rec, &response)
	if response.Tokens.AccessToken == "" || response.Tokens.RefreshToken == "" {
		t.Fatalf("expected access and refresh tokens, got %+v", response.Tokens)
	}
}

func TestRestaurantOwnerCreatesStaffUserWithToken(t *testing.T) {
	router := NewRouter(config.Config{AppEnv: "test"}, slog.Default())

	code := issueRestaurantRegistrationCode(t, router)
	owner := registerRestaurantOwner(t, router, code)

	body := `{
		"role":"restaurant_demo_role_waiter",
		"first_name":"Claire",
		"last_name":"Service",
		"position":"waiter",
		"phone":"+243000000011",
		"password":"secret-password"
	}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/restaurants/restaurant_demo/users", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+owner.Tokens.AccessToken)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d with body %s", http.StatusCreated, rec.Code, rec.Body.String())
	}

	var response authResponse
	decodeJSON(t, rec, &response)
	if response.Staff.Position != "Serveur" {
		t.Fatalf("expected created position, got %q", response.Staff.Position)
	}
	if response.Staff.GradeID != "restaurant_demo_grade_waiter" {
		t.Fatalf("expected created grade_id, got %q", response.Staff.GradeID)
	}
	if response.Tokens.AccessToken == "" || response.Tokens.RefreshToken == "" {
		t.Fatalf("expected access and refresh tokens, got %+v", response.Tokens)
	}
}

func TestPlatformTokenRequiredWhenConfigured(t *testing.T) {
	router := NewRouter(config.Config{
		AppEnv:         "test",
		PlatformTokens: map[string]struct{}{"platform-secret": {}},
	}, slog.Default())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/platform/restaurants", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
}

func TestPlatformTokenCannotBeDisabledInProduction(t *testing.T) {
	router := NewRouter(config.Config{AppEnv: "production"}, slog.Default())
	req := httptest.NewRequest(http.MethodPost, "/api/v1/platform/activation-keys", bytes.NewBufferString(`{"max_uses":1}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected production platform auth status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
}

type authResponse struct {
	Staff struct {
		Username string `json:"username"`
		GradeID  string `json:"grade_id"`
		Position string `json:"position"`
	} `json:"staff"`
	Tokens struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	} `json:"tokens"`
}

type issueRegistrationCodeResponse struct {
	Code string `json:"code"`
}

func issueRestaurantRegistrationCode(t *testing.T, router http.Handler) string {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/platform/restaurants/restaurant_demo/auth/registration-codes", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d with body %s", http.StatusCreated, rec.Code, rec.Body.String())
	}

	var response issueRegistrationCodeResponse
	decodeJSON(t, rec, &response)
	if response.Code == "" {
		t.Fatal("expected registration code in response")
	}

	return response.Code
}

func registerRestaurantOwner(t *testing.T, router http.Handler, code string) authResponse {
	t.Helper()

	body := `{
		"code":"` + code + `",
		"email":"owner.registered@example.com",
		"username":"owner_demo",
		"phone":"+243000000010",
		"password":"secret-password"
	}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/restaurants/restaurant_demo/auth/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d with body %s", http.StatusCreated, rec.Code, rec.Body.String())
	}

	var response authResponse
	decodeJSON(t, rec, &response)
	return response
}

func decodeJSON(t *testing.T, rec *httptest.ResponseRecorder, destination any) {
	t.Helper()

	if err := json.Unmarshal(rec.Body.Bytes(), destination); err != nil {
		t.Fatalf("decode response body %q: %v", rec.Body.String(), err)
	}
}

func TestOrderStatusUpdateRequiresExistingOrder(t *testing.T) {
	router := NewRouter(config.Config{AppEnv: "test"}, slog.Default())

	req := httptest.NewRequest(
		http.MethodPatch,
		"/api/v1/admin/restaurants/resto_1/orders/order_1/status",
		bytes.NewBufferString(`{"status":"preparing"}`),
	)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestWorkspaceOrderStatusRequiresRestaurantToken(t *testing.T) {
	router := NewRouter(config.Config{AppEnv: "test"}, slog.Default())

	req := httptest.NewRequest(
		http.MethodPatch,
		"/api/v1/restaurants/resto_1/orders/order_1/status",
		bytes.NewBufferString(`{"status":"preparing"}`),
	)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
}

func TestOwnerCreatesAndMovesOrderToKitchen(t *testing.T) {
	router := NewRouter(config.Config{AppEnv: "test"}, slog.Default())
	code := issueRestaurantRegistrationCode(t, router)
	owner := registerRestaurantOwner(t, router, code)

	orderBody := `{
		"client_order_id":"android-device-001",
		"items":[{"item_id":"item_signature_burger","quantity":2,"note":"sans piment"}],
		"order_type":"table_order",
		"table_number":"T4",
		"guest_details":{"first_name":"Client","last_name":"Comptoir","email":"client@example.com","phone":"+243810000000"}
	}`
	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/restaurants/restaurant_demo/orders", bytes.NewBufferString(orderBody))
	createReq.Header.Set("Content-Type", "application/json")
	createReq.Header.Set("Authorization", "Bearer "+owner.Tokens.AccessToken)
	createRec := httptest.NewRecorder()
	router.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected create status %d, got %d with body %s", http.StatusCreated, createRec.Code, createRec.Body.String())
	}
	var created struct {
		OrderID string `json:"order_id"`
	}
	decodeJSON(t, createRec, &created)

	updateReq := httptest.NewRequest(http.MethodPatch, "/api/v1/restaurants/restaurant_demo/orders/"+created.OrderID+"/status", bytes.NewBufferString(`{"status":"preparing"}`))
	updateReq.Header.Set("Content-Type", "application/json")
	updateReq.Header.Set("Authorization", "Bearer "+owner.Tokens.AccessToken)
	updateRec := httptest.NewRecorder()
	router.ServeHTTP(updateRec, updateReq)
	if updateRec.Code != http.StatusOK {
		t.Fatalf("expected update status %d, got %d with body %s", http.StatusOK, updateRec.Code, updateRec.Body.String())
	}

	listReq := httptest.NewRequest(http.MethodGet, "/api/v1/restaurants/restaurant_demo/orders", nil)
	listReq.Header.Set("Authorization", "Bearer "+owner.Tokens.AccessToken)
	listRec := httptest.NewRecorder()
	router.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK || !bytes.Contains(listRec.Body.Bytes(), []byte(`"status":"preparing"`)) {
		t.Fatalf("expected stored preparing order, got status %d body %s", listRec.Code, listRec.Body.String())
	}
}

func TestAdminTokenRequiredWhenConfigured(t *testing.T) {
	router := NewRouter(config.Config{
		AppEnv:      "test",
		AdminTokens: map[string]struct{}{"admin-secret": {}},
	}, slog.Default())

	req := httptest.NewRequest(
		http.MethodPatch,
		"/api/v1/admin/restaurants/resto_1/orders/order_1/status",
		bytes.NewBufferString(`{"status":"preparing"}`),
	)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
}

func TestMultiEstablishmentOwnerEndToEndIsolation(t *testing.T) {
	router := NewRouter(config.Config{AppEnv: "test"}, slog.Default())

	keyRequest := httptest.NewRequest(http.MethodPost, "/api/v1/platform/activation-keys", bytes.NewBufferString(`{"assigned_email":"owner.multi@example.com","max_uses":1,"max_establishments":3}`))
	keyRequest.Header.Set("Content-Type", "application/json")
	keyRecorder := httptest.NewRecorder()
	router.ServeHTTP(keyRecorder, keyRequest)
	if keyRecorder.Code != http.StatusCreated {
		t.Fatalf("issue activation key: status=%d body=%s", keyRecorder.Code, keyRecorder.Body.String())
	}
	var issued struct {
		Key string `json:"key"`
	}
	decodeJSON(t, keyRecorder, &issued)

	registerBody := `{"key":"` + issued.Key + `","name":"Amina Owner","email":"owner.multi@example.com","phone":"+243810000100","password":"password-123","organization_name":"Groupe Amina"}`
	registerRequest := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register-with-activation-key", bytes.NewBufferString(registerBody))
	registerRequest.Header.Set("Content-Type", "application/json")
	registerRecorder := httptest.NewRecorder()
	router.ServeHTTP(registerRecorder, registerRequest)
	if registerRecorder.Code != http.StatusCreated {
		t.Fatalf("register owner: status=%d body=%s", registerRecorder.Code, registerRecorder.Body.String())
	}
	var session struct {
		Tokens struct {
			AccessToken string `json:"access_token"`
		} `json:"tokens"`
	}
	decodeJSON(t, registerRecorder, &session)
	if session.Tokens.AccessToken == "" {
		t.Fatal("expected account access token")
	}

	create := func(name string) string {
		t.Helper()
		body := `{"name":"` + name + `","type":"RESTAURANT","city":"Kinshasa","country":"CD","primary_currency":"CDF","accepted_currencies":["CDF","USD"]}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/establishments", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+session.Tokens.AccessToken)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create %s: status=%d body=%s", name, rec.Code, rec.Body.String())
		}
		var response struct {
			ID string `json:"id"`
		}
		decodeJSON(t, rec, &response)
		return response.ID
	}
	firstID := create("Maison Amina Gombe")
	secondID := create("Maison Amina Limete")

	listRequest := httptest.NewRequest(http.MethodGet, "/api/v1/establishments", nil)
	listRequest.Header.Set("Authorization", "Bearer "+session.Tokens.AccessToken)
	listRecorder := httptest.NewRecorder()
	router.ServeHTTP(listRecorder, listRequest)
	if listRecorder.Code != http.StatusOK {
		t.Fatalf("list establishments: %s", listRecorder.Body.String())
	}
	var list struct {
		Establishments []struct {
			ID string `json:"id"`
		} `json:"establishments"`
	}
	decodeJSON(t, listRecorder, &list)
	if len(list.Establishments) != 2 {
		t.Fatalf("expected two establishments, got %d", len(list.Establishments))
	}

	orderBody := `{"client_order_id":"multi-establishment-e2e","items":[{"item_id":"item_test","quantity":1}],"order_type":"table_order","table_number":"T2","guest_details":{"first_name":"Client","last_name":"Test","email":"client@example.com","phone":"+243810000200"}}`
	orderRequest := httptest.NewRequest(http.MethodPost, "/api/v1/restaurants/"+secondID+"/orders", bytes.NewBufferString(orderBody))
	orderRequest.Header.Set("Content-Type", "application/json")
	orderRequest.Header.Set("Authorization", "Bearer "+session.Tokens.AccessToken)
	orderRecorder := httptest.NewRecorder()
	router.ServeHTTP(orderRecorder, orderRequest)
	if orderRecorder.Code != http.StatusCreated {
		t.Fatalf("create second establishment order: status=%d body=%s", orderRecorder.Code, orderRecorder.Body.String())
	}

	listOrders := func(establishmentID string) []byte {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/restaurants/"+establishmentID+"/orders", nil)
		req.Header.Set("Authorization", "Bearer "+session.Tokens.AccessToken)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("list orders for %s: status=%d body=%s", establishmentID, rec.Code, rec.Body.String())
		}
		return rec.Body.Bytes()
	}
	if !bytes.Contains(listOrders(secondID), []byte("multi-establishment-e2e")) {
		t.Fatal("second establishment should contain its order")
	}
	if bytes.Contains(listOrders(firstID), []byte("multi-establishment-e2e")) {
		t.Fatal("first establishment must not contain second establishment data")
	}
}

func TestDefaultSubscriptionPlansExposeConfiguredPricesAndUnlimitedPro(t *testing.T) {
	router := NewRouter(config.Config{AppEnv: "test"}, slog.Default())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/subscription-plans", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list default plans: status=%d body=%s", rec.Code, rec.Body.String())
	}
	var response struct {
		Plans []struct {
			Code              string `json:"code"`
			PriceAmountMinor  int64  `json:"price_amount_minor"`
			MaxEstablishments *int   `json:"max_establishments"`
		} `json:"plans"`
	}
	decodeJSON(t, rec, &response)
	expectedPrices := map[string]int64{"LITE": 1000, "STANDARD": 3000, "PRO": 10000}
	if len(response.Plans) != len(expectedPrices) {
		t.Fatalf("expected three default plans, got %+v", response.Plans)
	}
	for _, plan := range response.Plans {
		if expectedPrices[plan.Code] != plan.PriceAmountMinor {
			t.Fatalf("unexpected price for %s: %d", plan.Code, plan.PriceAmountMinor)
		}
		if plan.Code == "PRO" && plan.MaxEstablishments != nil {
			t.Fatalf("PRO must be unlimited, got %d", *plan.MaxEstablishments)
		}
	}
}

func TestPaidSubscriptionEndToEndUnlocksConfiguredQuota(t *testing.T) {
	router := NewRouter(config.Config{AppEnv: "test"}, slog.Default())

	planRequest := httptest.NewRequest(http.MethodPost, "/api/v1/platform/subscription-plans", bytes.NewBufferString(`{"code":"PAID_TWO","name":"Deux sites","price_amount_minor":2500,"currency":"USD","billing_period_months":1,"max_establishments":2,"status":"ACTIVE"}`))
	planRequest.Header.Set("Content-Type", "application/json")
	planRecorder := httptest.NewRecorder()
	router.ServeHTTP(planRecorder, planRequest)
	if planRecorder.Code != http.StatusCreated {
		t.Fatalf("create subscription plan: status=%d body=%s", planRecorder.Code, planRecorder.Body.String())
	}
	var plan struct {
		ID string `json:"id"`
	}
	decodeJSON(t, planRecorder, &plan)

	checkoutRequest := httptest.NewRequest(http.MethodPost, "/api/v1/subscription-checkouts", bytes.NewBufferString(`{"plan_id":"`+plan.ID+`","email":"paid.e2e@example.com","payment_method":"mobile_money"}`))
	checkoutRequest.Header.Set("Content-Type", "application/json")
	checkoutRecorder := httptest.NewRecorder()
	router.ServeHTTP(checkoutRecorder, checkoutRequest)
	if checkoutRecorder.Code != http.StatusCreated {
		t.Fatalf("create checkout: status=%d body=%s", checkoutRecorder.Code, checkoutRecorder.Body.String())
	}
	var checkout struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	decodeJSON(t, checkoutRecorder, &checkout)
	if checkout.Status != "PENDING" {
		t.Fatalf("key must not exist before paid confirmation, status=%s", checkout.Status)
	}

	confirmRequest := httptest.NewRequest(http.MethodPost, "/api/v1/platform/subscription-checkouts/"+checkout.ID+"/confirm", bytes.NewBufferString(`{"provider_reference":"paid-e2e-provider-reference"}`))
	confirmRequest.Header.Set("Content-Type", "application/json")
	confirmRecorder := httptest.NewRecorder()
	router.ServeHTTP(confirmRecorder, confirmRequest)
	if confirmRecorder.Code != http.StatusOK {
		t.Fatalf("confirm checkout: status=%d body=%s", confirmRecorder.Code, confirmRecorder.Body.String())
	}
	var confirmed struct {
		ActivationKey string `json:"activation_key"`
	}
	decodeJSON(t, confirmRecorder, &confirmed)
	if confirmed.ActivationKey == "" {
		t.Fatal("paid confirmation must return the one-time activation key")
	}

	registerRequest := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register-with-activation-key", bytes.NewBufferString(`{"key":"`+confirmed.ActivationKey+`","name":"Paid Owner","email":"paid.e2e@example.com","password":"password-123","organization_name":"Paid Group"}`))
	registerRequest.Header.Set("Content-Type", "application/json")
	registerRecorder := httptest.NewRecorder()
	router.ServeHTTP(registerRecorder, registerRequest)
	if registerRecorder.Code != http.StatusCreated {
		t.Fatalf("register paid owner: status=%d body=%s", registerRecorder.Code, registerRecorder.Body.String())
	}
	var session struct {
		Tokens struct {
			AccessToken string `json:"access_token"`
		} `json:"tokens"`
	}
	decodeJSON(t, registerRecorder, &session)

	for index, expectedStatus := range []int{http.StatusCreated, http.StatusCreated, http.StatusConflict} {
		body := fmt.Sprintf(`{"name":"Paid Site %d","type":"RESTAURANT","city":"Kinshasa","country":"CD","primary_currency":"CDF"}`, index+1)
		request := httptest.NewRequest(http.MethodPost, "/api/v1/establishments", bytes.NewBufferString(body))
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Authorization", "Bearer "+session.Tokens.AccessToken)
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)
		if recorder.Code != expectedStatus {
			t.Fatalf("paid quota request %d: expected=%d got=%d body=%s", index+1, expectedStatus, recorder.Code, recorder.Body.String())
		}
	}
}

func TestSandboxSubscriptionPaymentIssuesActivationKeyInDevelopment(t *testing.T) {
	router := NewRouter(config.Config{
		AppEnv:         "development",
		PaymentSandbox: config.PaymentSandboxConfig{Enabled: true},
	}, slog.Default())

	plansRequest := httptest.NewRequest(http.MethodGet, "/api/v1/subscription-plans", nil)
	plansRecorder := httptest.NewRecorder()
	router.ServeHTTP(plansRecorder, plansRequest)
	if plansRecorder.Code != http.StatusOK {
		t.Fatalf("list plans: status=%d body=%s", plansRecorder.Code, plansRecorder.Body.String())
	}
	var plansResponse struct {
		Plans []struct {
			ID   string `json:"id"`
			Code string `json:"code"`
		} `json:"plans"`
	}
	decodeJSON(t, plansRecorder, &plansResponse)
	var standardPlanID string
	for _, plan := range plansResponse.Plans {
		if plan.Code == "STANDARD" {
			standardPlanID = plan.ID
			break
		}
	}
	if standardPlanID == "" {
		t.Fatal("expected STANDARD plan")
	}

	checkoutRequest := httptest.NewRequest(http.MethodPost, "/api/v1/subscription-checkouts", bytes.NewBufferString(`{"plan_id":"`+standardPlanID+`","email":"sandbox@example.com","payment_method":"sandbox"}`))
	checkoutRequest.Header.Set("Content-Type", "application/json")
	checkoutRecorder := httptest.NewRecorder()
	router.ServeHTTP(checkoutRecorder, checkoutRequest)
	if checkoutRecorder.Code != http.StatusCreated {
		t.Fatalf("create sandbox checkout: status=%d body=%s", checkoutRecorder.Code, checkoutRecorder.Body.String())
	}
	var checkout struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	decodeJSON(t, checkoutRecorder, &checkout)
	if checkout.Status != "PENDING" {
		t.Fatalf("expected pending checkout before simulation, got %s", checkout.Status)
	}

	simulateRequest := httptest.NewRequest(http.MethodPost, "/api/v1/dev/subscription-checkouts/"+checkout.ID+"/simulate-payment", nil)
	simulateRecorder := httptest.NewRecorder()
	router.ServeHTTP(simulateRecorder, simulateRequest)
	if simulateRecorder.Code != http.StatusOK {
		t.Fatalf("simulate payment: status=%d body=%s", simulateRecorder.Code, simulateRecorder.Body.String())
	}
	var simulated struct {
		Mode          string `json:"mode"`
		ActivationKey string `json:"activation_key"`
		Checkout      struct {
			Status string `json:"status"`
		} `json:"checkout"`
	}
	decodeJSON(t, simulateRecorder, &simulated)
	if simulated.Mode != "sandbox" || simulated.ActivationKey == "" || simulated.Checkout.Status != "PAID" {
		t.Fatalf("unexpected sandbox response: %+v", simulated)
	}

	registerRequest := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register-with-activation-key", bytes.NewBufferString(`{"key":"`+simulated.ActivationKey+`","name":"Sandbox Owner","email":"sandbox@example.com","password":"password-123","organization_name":"Sandbox Group"}`))
	registerRequest.Header.Set("Content-Type", "application/json")
	registerRecorder := httptest.NewRecorder()
	router.ServeHTTP(registerRecorder, registerRequest)
	if registerRecorder.Code != http.StatusCreated {
		t.Fatalf("register sandbox owner: status=%d body=%s", registerRecorder.Code, registerRecorder.Body.String())
	}
}

func TestSandboxSubscriptionPaymentRouteIsDisabledWhenNotConfigured(t *testing.T) {
	router := NewRouter(config.Config{
		AppEnv:         "development",
		PaymentSandbox: config.PaymentSandboxConfig{Enabled: false},
	}, slog.Default())

	request := httptest.NewRequest(http.MethodPost, "/api/v1/dev/subscription-checkouts/subscription_checkout_test/simulate-payment", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expected sandbox route disabled with 404, got %d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestSandboxSubscriptionPaymentRouteIsNeverEnabledInProduction(t *testing.T) {
	router := NewRouter(config.Config{
		AppEnv:         "production",
		PaymentSandbox: config.PaymentSandboxConfig{Enabled: true},
		RestaurantAuth: config.RestaurantAuthConfig{JWTSecret: "production-secret"},
	}, slog.Default())

	request := httptest.NewRequest(http.MethodPost, "/api/v1/dev/subscription-checkouts/subscription_checkout_test/simulate-payment", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expected production sandbox route disabled with 404, got %d body=%s", recorder.Code, recorder.Body.String())
	}
}
