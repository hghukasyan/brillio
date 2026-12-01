package listing

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestSearchDoesNotMutateInput(t *testing.T) {
	data := fixtures()
	before := slices.Clone(data)
	_, err := Search(data, SearchParams{TargetBudget: 500_000, Page: 1, PageSize: 10}, asOf())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, data) {
		t.Fatal("Search mutated input slice")
	}
}

func TestPagesConcatenateToFullOrderedSet(t *testing.T) {
	full, err := Search(fixtures(), SearchParams{TargetBudget: 500_000, Page: 1, PageSize: 10}, asOf())
	if err != nil {
		t.Fatal(err)
	}
	pageSize := 2
	pages := totalPages(full.TotalResults, pageSize)
	var got []string
	seen := map[string]bool{}
	for page := 1; page <= pages; page++ {
		res, err := Search(fixtures(), SearchParams{TargetBudget: 500_000, Page: page, PageSize: pageSize}, asOf())
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range res.Results {
			key := r.Source + ":" + r.ID
			if seen[key] {
				t.Fatalf("duplicate across pages: %s", key)
			}
			seen[key] = true
			got = append(got, key)
			if r.RelevanceScore < 0 || r.RelevanceScore > 1 {
				t.Fatalf("score out of range: %v", r.RelevanceScore)
			}
		}
	}
	if len(got) != full.TotalResults {
		t.Fatalf("lost listings: got %d want %d", len(got), full.TotalResults)
	}
	want := make([]string, 0, len(full.Results))
	for _, r := range full.Results {
		want = append(want, r.Source+":"+r.ID)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("order mismatch\ngot  %v\nwant %v", got, want)
	}
}

func TestReturnedRowsSatisfyFilters(t *testing.T) {
	minP, maxP := 400_000.0, 600_000.0
	beds := 2
	res, err := Search(fixtures(), SearchParams{
		TargetBudget: 500_000,
		MinPrice:     &minP,
		MaxPrice:     &maxP,
		MinBedrooms:  &beds,
		City:         "springfield",
		Keyword:      "kitchen",
		Page:         1,
		PageSize:     10,
	}, asOf())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Results) == 0 {
		t.Fatal("expected non-empty filtered results")
	}
	for _, r := range res.Results {
		if !strings.EqualFold(r.City, "springfield") {
			t.Fatalf("city filter violated: %+v", r)
		}
		if !strings.Contains(strings.ToLower(r.Description), "kitchen") {
			t.Fatalf("keyword filter violated: %+v", r)
		}
		if r.Price < minP || r.Price > maxP || r.Bedrooms < beds {
			t.Fatalf("price/beds filter violated: %+v", r)
		}
	}
}

func TestFixedAsOfIsDeterministic(t *testing.T) {
	p := SearchParams{TargetBudget: 450_000, Page: 1, PageSize: 20}
	a, errA := Search(fixtures(), p, asOf())
	b, errB := Search(fixtures(), p, asOf())
	if errA != nil || errB != nil {
		t.Fatalf("errors: %v %v", errA, errB)
	}
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("responses differ:\n%+v\n%+v", a, b)
	}
}
