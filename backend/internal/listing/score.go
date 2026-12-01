package listing

import (
	"math"
	"time"
)

// targetBudget is a desired price for ranking — not a hard maximum filter.
const (
	PriceWeight   = 0.7
	RecencyWeight = 0.3
	HalfLifeDays  = 14.0
)

// PriceFit is 1.0 when price == budget; linearly falls to 0 at 100%+ distance.
func PriceFit(price, budget float64) float64 {
	return math.Max(0, 1-math.Abs(price-budget)/budget)
}

// Recency uses exponential decay: score halves every HalfLifeDays of age.
// Future listed dates (relative to asOf) are treated as age 0.
func Recency(listed, asOf time.Time) float64 {
	days := asOf.Sub(listed).Hours() / 24
	if days < 0 {
		days = 0
	}
	return math.Pow(0.5, days/HalfLifeDays)
}

// Relevance is the full-precision ranking score (not rounded).
func Relevance(price float64, listed, asOf time.Time, budget float64) float64 {
	return PriceWeight*PriceFit(price, budget) + RecencyWeight*Recency(listed, asOf)
}

func roundScore(score float64) float64 {
	return math.Round(score*1e4) / 1e4
}
