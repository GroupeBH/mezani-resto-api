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
	} {
		if !strings.Contains(sql, expected) {
			t.Errorf("subscription migration is missing %q", expected)
		}
	}
	if strings.Contains(sql, "DROP TABLE RESTAURANTS") || strings.Contains(sql, "TRUNCATE") {
		t.Fatal("subscription migration must not remove legacy data")
	}
}
