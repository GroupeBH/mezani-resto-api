package architecture_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMultiEstablishmentMigrationPreservesLegacyData(t *testing.T) {
	path := filepath.Join("..", "..", "migrations", "000004_multi_establishments.up.sql")
	payload, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	sql := strings.ToUpper(string(payload))
	for _, expected := range []string{
		"INSERT INTO USERS", "FROM RESTAURANT_STAFF", "INSERT INTO ORGANIZATIONS", "FROM RESTAURANTS",
		"INSERT INTO ESTABLISHMENT_MEMBERSHIPS", "ALTER TABLE RESTAURANTS", "ADD COLUMN IF NOT EXISTS ORGANIZATION_ID",
	} {
		if !strings.Contains(sql, expected) {
			t.Errorf("migration is missing %q", expected)
		}
	}
	if strings.Contains(sql, "DROP TABLE RESTAURANTS") || strings.Contains(sql, "TRUNCATE") {
		t.Fatal("up migration must not remove legacy restaurant data")
	}
}

func TestSubscriptionMigrationRequiresPaidCheckoutForKeys(t *testing.T) {
	path := filepath.Join("..", "..", "migrations", "000005_subscription_plans.up.sql")
	payload, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read subscription migration: %v", err)
	}
	sql := strings.ToUpper(string(payload))
	for _, expected := range []string{
		"CREATE TABLE IF NOT EXISTS SUBSCRIPTION_PLANS",
		"CREATE TABLE IF NOT EXISTS SUBSCRIPTION_CHECKOUTS",
		"CREATE TABLE IF NOT EXISTS ORGANIZATION_SUBSCRIPTIONS",
		"ADD COLUMN IF NOT EXISTS PLAN_ID",
		"ADD COLUMN IF NOT EXISTS CHECKOUT_ID",
		"ALTER COLUMN MAX_ESTABLISHMENTS DROP NOT NULL",
		"10000, 'USD', 1, NULL, 'ACTIVE'",
	} {
		if !strings.Contains(sql, expected) {
			t.Errorf("subscription migration is missing %q", expected)
		}
	}
	if strings.Contains(sql, "DROP TABLE RESTAURANTS") || strings.Contains(sql, "TRUNCATE") {
		t.Fatal("subscription migration must not remove legacy data")
	}
}

func TestDefaultSubscriptionPlanMigrationIncludesCommercialOffer(t *testing.T) {
	path := filepath.Join("..", "..", "migrations", "000006_default_subscription_plans.up.sql")
	payload, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read default plan migration: %v", err)
	}
	sql := strings.ToUpper(string(payload))
	for _, expected := range []string{
		"('PLAN_LITE', 'LITE'", "1000, 'USD', 1, 1, 'ACTIVE'",
		"('PLAN_STANDARD', 'STANDARD'", "3000, 'USD', 1, 3, 'ACTIVE'",
		"('PLAN_PRO', 'PRO'", "10000, 'USD', 1, NULL, 'ACTIVE'",
		"ALTER COLUMN MAX_ESTABLISHMENTS DROP NOT NULL",
	} {
		if !strings.Contains(sql, expected) {
			t.Errorf("default plan migration is missing %q", expected)
		}
	}
}
