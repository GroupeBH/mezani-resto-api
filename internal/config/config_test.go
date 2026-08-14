package config

import "testing"

func TestProductionRequiresJWTSecret(t *testing.T) {
	cfg := Config{AppEnv: "production"}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected production JWT secret validation error")
	}
	cfg.RestaurantAuth.JWTSecret = "a-production-secret"
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid production configuration, got %v", err)
	}
}

func TestDevelopmentAllowsDefaultJWTSecret(t *testing.T) {
	if err := (Config{AppEnv: "development"}).Validate(); err != nil {
		t.Fatalf("development configuration should remain convenient: %v", err)
	}
}

func TestProductionRejectsPaymentSandbox(t *testing.T) {
	cfg := Config{
		AppEnv:         "production",
		PaymentSandbox: PaymentSandboxConfig{Enabled: true},
		RestaurantAuth: RestaurantAuthConfig{JWTSecret: "a-production-secret"},
	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected production payment sandbox validation error")
	}
}
