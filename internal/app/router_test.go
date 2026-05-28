package app

import (
	"bytes"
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

func TestOrderStatusUpdateRequiresRealtime(t *testing.T) {
	router := NewRouter(config.Config{AppEnv: "test"}, slog.Default())

	req := httptest.NewRequest(
		http.MethodPatch,
		"/api/v1/admin/restaurants/resto_1/orders/order_1/status",
		bytes.NewBufferString(`{"status":"preparing"}`),
	)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected status %d, got %d", http.StatusServiceUnavailable, rec.Code)
	}
}

func TestClientCannotUpdateOrderStatus(t *testing.T) {
	router := NewRouter(config.Config{AppEnv: "test"}, slog.Default())

	req := httptest.NewRequest(
		http.MethodPatch,
		"/api/v1/restaurants/resto_1/orders/order_1/status",
		bytes.NewBufferString(`{"status":"preparing"}`),
	)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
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
