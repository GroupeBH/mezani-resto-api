package money

import "testing"

func TestConvertBetweenCDFAndUSD(t *testing.T) {
	cdf, ok := Convert(10, CurrencyUSD, CurrencyCDF, 2800)
	if !ok || cdf != 28000 {
		t.Fatalf("expected 28000 CDF, got %v (ok=%v)", cdf, ok)
	}

	usd, ok := Convert(5600, CurrencyCDF, CurrencyUSD, 2800)
	if !ok || usd != 2 {
		t.Fatalf("expected 2 USD, got %v (ok=%v)", usd, ok)
	}
}

func TestRoundUsesLocalCurrencyPrecision(t *testing.T) {
	if got := Round(1500.6, CurrencyCDF); got != 1501 {
		t.Fatalf("expected whole CDF, got %v", got)
	}
	if got := Round(12.345, CurrencyUSD); got != 12.35 {
		t.Fatalf("expected USD cents, got %v", got)
	}
}
