package listing

import (
	"errors"
	"math"
	"slices"
	"sync"
	"testing"
	"time"
)

func fixtures() []Listing {
	return []Listing{
		{ID: "new-fit", Source: "MLS_A", City: "Springfield", Price: 500_000, Bedrooms: 3,
			ListedDate:  Date{Time: time.Date(2026, 9, 4, 0, 0, 0, 0, time.UTC)},
			Description: "Pet friendly kitchen near metro"},
		{ID: "old-fit", Source: "MLS_A", City: "Springfield", Price: 500_000, Bedrooms: 3,
			ListedDate:  Date{Time: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)},
			Description: "Quiet home with garage"},
		{ID: "pricey", Source: "MLS_B", City: "Fairfax", Price: 800_000, Bedrooms: 4,
			ListedDate:  Date{Time: time.Date(2026, 9, 3, 0, 0, 0, 0, time.UTC)},
			Description: "Luxury renovated kitchen"},
		{ID: "studio", Source: "MLS_B", City: "Reston", Price: 350_000, Bedrooms: 1,
			ListedDate:  Date{Time: time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)},
			Description: "Compact loft downtown"},
	}
}

func asOf() time.Time { return time.Date(2026, 9, 5, 0, 0, 0, 0, time.UTC) }

func TestFiltersCombinedAndBoundaries(t *testing.T) {
	minP, maxP := 500_000.0, 500_000.0
	beds := 3
	res, err := Search(fixtures(), SearchParams{
		TargetBudget: 500_000, MinPrice: &minP, MaxPrice: &maxP, MinBedrooms: &beds,
		City: "  Springfield ", Keyword: " kitchen ", Page: 1, PageSize: 10,
	}, asOf())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Results) != 1 || res.Results[0].ID != "new-fit" {
		t.Fatalf("inclusive bounds + trim/case: %+v", res.Results)
	}

	cityOnly, err := Search(fixtures(), SearchParams{
		TargetBudget: 500_000, City: "springfield", Page: 1, PageSize: 10,
	}, asOf())
	if err != nil || len(cityOnly.Results) != 2 {
		t.Fatalf("case-insensitive city: %+v %v", cityOnly, err)
	}

	emptyKW, err := Search(fixtures(), SearchParams{TargetBudget: 500_000, Keyword: "   ", Page: 1, PageSize: 10}, asOf())
	if err != nil || emptyKW.TotalResults != 4 {
		t.Fatalf("empty keyword should not filter: %+v %v", emptyKW, err)
	}
}

func TestNoMatchesAndEmptyDataset(t *testing.T) {
	res, err := Search(fixtures(), SearchParams{TargetBudget: 500_000, City: "Nowhere", Page: 1, PageSize: 10}, asOf())
	if err != nil || res.TotalResults != 0 || res.TotalPages != 0 || len(res.Results) != 0 {
		t.Fatalf("no matches: %+v %v", res, err)
	}
	empty, err := Search(nil, SearchParams{TargetBudget: 500_000, Page: 1, PageSize: 10}, asOf())
	if err != nil || empty.TotalResults != 0 || len(empty.Results) != 0 {
		t.Fatalf("empty dataset: %+v %v", empty, err)
	}
}

func TestValidationErrors(t *testing.T) {
	cases := []SearchParams{
		{TargetBudget: 0, Page: 1, PageSize: 10},
		{TargetBudget: math.NaN(), Page: 1, PageSize: 10},
		{TargetBudget: 100, Page: 0, PageSize: 10},
		{TargetBudget: 100, Page: 1, PageSize: 0},
		{TargetBudget: 100, Page: 1, PageSize: 101},
	}
	for _, p := range cases {
		_, err := Search(fixtures(), p, asOf())
		var ve *ValidationError
		if !errors.As(err, &ve) {
			t.Fatalf("want ValidationError for %+v got %v", p, err)
		}
	}
	lo, hi := 600_000.0, 400_000.0
	_, err := Search(fixtures(), SearchParams{TargetBudget: 500_000, MinPrice: &lo, MaxPrice: &hi, Page: 1, PageSize: 10}, asOf())
	var ve *ValidationError
	if !errors.As(err, &ve) || ve.Field != "minPrice" {
		t.Fatalf("price range: %v", err)
	}
}

func TestPaginationBoundariesAndOverflow(t *testing.T) {
	t.Run("pages", func(t *testing.T) {
		p1, _ := Search(fixtures(), SearchParams{TargetBudget: 500_000, Page: 1, PageSize: 2}, asOf())
		p2, _ := Search(fixtures(), SearchParams{TargetBudget: 500_000, Page: 2, PageSize: 2}, asOf())
		p3, _ := Search(fixtures(), SearchParams{TargetBudget: 500_000, Page: 3, PageSize: 2}, asOf())
		if p1.TotalResults != 4 || p1.TotalPages != 2 || len(p1.Results) != 2 || len(p2.Results) != 2 || len(p3.Results) != 0 {
			t.Fatalf("bad pages %+v %+v %+v", p1, p2, p3)
		}
		if p3.TotalResults != 4 || p3.TotalPages != 2 {
			t.Fatal("out-of-range must keep metadata")
		}
	})

	t.Run("partialLastPage", func(t *testing.T) {
		res, err := Search(fixtures(), SearchParams{TargetBudget: 500_000, Page: 2, PageSize: 3}, asOf())
		if err != nil || len(res.Results) != 1 || res.TotalPages != 2 {
			t.Fatalf("%+v %v", res, err)
		}
	})

	t.Run("maxIntPageNoPanic", func(t *testing.T) {
		res, err := Search(fixtures(), SearchParams{TargetBudget: 500_000, Page: math.MaxInt, PageSize: 10}, asOf())
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Results) != 0 || res.TotalResults != 4 || res.TotalPages != 1 {
			t.Fatalf("%+v", res)
		}
	})
}

func TestDeterministicOrdering(t *testing.T) {
	same := []Listing{
		{ID: "b", Source: "MLS_B", City: "X", Price: 500_000,
			ListedDate: Date{Time: time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)}, Description: "a"},
		{ID: "a", Source: "MLS_A", City: "X", Price: 500_000,
			ListedDate: Date{Time: time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)}, Description: "a"},
		{ID: "a", Source: "MLS_B", City: "X", Price: 500_000,
			ListedDate: Date{Time: time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)}, Description: "a"},
	}
	shuffled := slices.Clone(same)
	slices.Reverse(shuffled)

	a, _ := Search(same, SearchParams{TargetBudget: 500_000, Page: 1, PageSize: 10}, asOf())
	b, _ := Search(shuffled, SearchParams{TargetBudget: 500_000, Page: 1, PageSize: 10}, asOf())
	if len(a.Results) != 3 {
		t.Fatal(a.Results)
	}
	// same score+date → source ASC then id ASC: (MLS_A,a), (MLS_B,a), (MLS_B,b)
	want := [][2]string{{"MLS_A", "a"}, {"MLS_B", "a"}, {"MLS_B", "b"}}
	for i, w := range want {
		if a.Results[i].Source != w[0] || a.Results[i].ID != w[1] {
			t.Fatalf("order[%d]=%s/%s want %v", i, a.Results[i].Source, a.Results[i].ID, w)
		}
		if b.Results[i].Source != w[0] || b.Results[i].ID != w[1] {
			t.Fatalf("shuffled order differs at %d", i)
		}
	}
}

func TestFullPrecisionSortBeforeRound(t *testing.T) {
	// Tiny price difference that may collapse after 4-decimal rounding but should still order.
	as := asOf()
	listings := []Listing{
		{ID: "near", Source: "A", City: "X", Price: 500_000.01,
			ListedDate: Date{Time: as}, Description: "x"},
		{ID: "exact", Source: "A", City: "X", Price: 500_000,
			ListedDate: Date{Time: as}, Description: "x"},
	}
	res, err := Search(listings, SearchParams{TargetBudget: 500_000, Page: 1, PageSize: 10}, as)
	if err != nil {
		t.Fatal(err)
	}
	if res.Results[0].ID != "exact" {
		t.Fatalf("full precision should prefer exact, got %s", res.Results[0].ID)
	}
}

func TestParallelSearch(t *testing.T) {
	data := fixtures()
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := Search(data, SearchParams{TargetBudget: 450_000, Page: 1, PageSize: 5}, asOf())
			if err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
}

func TestPageBoundsOverflowGuard(t *testing.T) {
	s, e := pageBounds(4, math.MaxInt, 10)
	if s != 0 || e != 0 {
		t.Fatalf("got %d %d", s, e)
	}
	// pageSize 0 handled by totalPages
	if totalPages(10, 0) != 0 {
		t.Fatal("pageSize 0")
	}
}

func TestSearchDefaultAsOfAndMaxFilter(t *testing.T) {
	maxP := 500_000.0
	res, err := Search(fixtures(), SearchParams{TargetBudget: 500_000, MaxPrice: &maxP, Page: 1, PageSize: 10}, time.Time{})
	if err != nil || res.TotalResults == 0 {
		t.Fatalf("%+v %v", res, err)
	}
}

func TestValidationErrorMessageWithoutField(t *testing.T) {
	err := validation("", "plain")
	if err.Error() != "plain" {
		t.Fatal(err)
	}
}
