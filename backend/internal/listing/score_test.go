package listing

import (
	"math"
	"testing"
	"time"
)

func TestPriceFit(t *testing.T) {
	if PriceFit(500_000, 500_000) != 1 {
		t.Fatal("exact match")
	}
	if PriceFit(700_000, 500_000) != 0.6 {
		t.Fatal("40% over budget should score 0.6")
	}
	if PriceFit(1_000_000, 500_000) != 0 {
		t.Fatal("clamp at 0")
	}
	if PriceFit(400_000, 500_000) <= PriceFit(300_000, 500_000) {
		t.Fatal("closer below should score higher")
	}
}

func TestRecencyHalfLifeAndFuture(t *testing.T) {
	asOf := time.Date(2026, 9, 5, 0, 0, 0, 0, time.UTC)
	sameDay := Recency(asOf, asOf)
	if sameDay != 1 {
		t.Fatalf("same day want 1 got %v", sameDay)
	}
	half := Recency(asOf.AddDate(0, 0, -14), asOf)
	if math.Abs(half-0.5) > 1e-9 {
		t.Fatalf("14-day half-life want 0.5 got %v", half)
	}
	future := Recency(asOf.AddDate(0, 0, 7), asOf)
	if future != 1 {
		t.Fatalf("future listed date should age 0, got %v", future)
	}
}

func TestRelevanceBoundsAndWeights(t *testing.T) {
	asOf := time.Date(2026, 9, 5, 0, 0, 0, 0, time.UTC)
	listed := asOf
	exact := Relevance(500_000, listed, asOf, 500_000)
	if exact != 1 {
		t.Fatalf("perfect fit+fresh want 1 got %v", exact)
	}
	far := Relevance(2_000_000, listed, asOf, 500_000)
	if far != RecencyWeight { // price fit 0, only recency remains
		t.Fatalf("want %v got %v", RecencyWeight, far)
	}
	if Relevance(500_000, listed, asOf, 500_000) <= Relevance(800_000, listed, asOf, 500_000) {
		t.Fatal("budget fit should dominate")
	}
}
