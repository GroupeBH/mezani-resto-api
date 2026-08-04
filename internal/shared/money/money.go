package money

import (
	"math"
	"strings"
)

const (
	CurrencyCDF = "CDF"
	CurrencyUSD = "USD"
)

func NormalizeCurrency(value string) string {
	return strings.ToUpper(strings.TrimSpace(value))
}

func IsSupportedCurrency(value string) bool {
	switch NormalizeCurrency(value) {
	case CurrencyCDF, CurrencyUSD:
		return true
	default:
		return false
	}
}

// Round applies the precision normally used at the point of sale in Kinshasa:
// whole francs for CDF and cents for USD.
func Round(amount float64, currency string) float64 {
	if NormalizeCurrency(currency) == CurrencyCDF {
		return math.Round(amount)
	}
	return math.Round(amount*100) / 100
}

// Convert uses a rate expressed as CDF for one USD.
func Convert(amount float64, from string, to string, cdfPerUSD float64) (float64, bool) {
	from = NormalizeCurrency(from)
	to = NormalizeCurrency(to)
	if !IsSupportedCurrency(from) || !IsSupportedCurrency(to) || cdfPerUSD <= 0 {
		return 0, false
	}
	if from == to {
		return Round(amount, to), true
	}
	if from == CurrencyUSD {
		return Round(amount*cdfPerUSD, to), true
	}
	return Round(amount/cdfPerUSD, to), true
}
