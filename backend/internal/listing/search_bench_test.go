package listing

import (
	"fmt"
	"testing"
	"time"
)

func syntheticListings(n int) []Listing {
	out := make([]Listing, n)
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < n; i++ {
		src := "MLS_A"
		if i%2 == 0 {
			src = "MLS_B"
		}
		city := "Springfield"
		if i%5 == 0 {
			city = "Fairfax"
		}
		out[i] = Listing{
			ID:          fmt.Sprintf("%d", i),
			Source:      src,
			Address:     fmt.Sprintf("%d Main St", i),
			City:        city,
			State:       "VA",
			Zip:         "22150",
			Price:       float64(300_000 + (i%200)*1000),
			Bedrooms:    1 + i%5,
			Bathrooms:   1,
			Sqft:        800 + i%500,
			Latitude:    38.7,
			Longitude:   -77.1,
			ListedDate:  Date{Time: base.AddDate(0, 0, i%120)},
			Status:      "active",
			Description: "Kitchen near metro pets welcome renovated yard",
		}
	}
	return out
}

func benchmarkSearch(b *testing.B, n int, selective bool) {
	data := syntheticListings(n)
	asOf := time.Date(2026, 9, 5, 0, 0, 0, 0, time.UTC)
	minP := 400_000.0
	maxP := 550_000.0
	beds := 3
	params := SearchParams{TargetBudget: 450_000, Page: 1, PageSize: 20}
	if selective {
		params.MinPrice = &minP
		params.MaxPrice = &maxP
		params.MinBedrooms = &beds
		params.City = "Springfield"
		params.Keyword = "kitchen"
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Search(data, params, asOf); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSearch12Broad(b *testing.B)      { benchmarkSearch(b, 12, false) }
func BenchmarkSearch12Selective(b *testing.B)  { benchmarkSearch(b, 12, true) }
func BenchmarkSearch1kBroad(b *testing.B)      { benchmarkSearch(b, 1_000, false) }
func BenchmarkSearch1kSelective(b *testing.B)  { benchmarkSearch(b, 1_000, true) }
func BenchmarkSearch10kBroad(b *testing.B)     { benchmarkSearch(b, 10_000, false) }
func BenchmarkSearch10kSelective(b *testing.B) { benchmarkSearch(b, 10_000, true) }
func BenchmarkSearch100kBroad(b *testing.B)    { benchmarkSearch(b, 100_000, false) }
func BenchmarkSearch100kSelective(b *testing.B) {
	benchmarkSearch(b, 100_000, true)
}
