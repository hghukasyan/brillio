package listing

import (
	"errors"
	"math"
	"strings"
	"testing"
)

func TestValidateParamsTable(t *testing.T) {
	neg := -1.0
	beds := -1
	inf := math.Inf(1)
	cases := []struct {
		name  string
		p     SearchParams
		field string
	}{
		{"budget0", SearchParams{TargetBudget: 0, Page: 1, PageSize: 10}, "targetBudget"},
		{"budgetInf", SearchParams{TargetBudget: inf, Page: 1, PageSize: 10}, "targetBudget"},
		{"minNeg", SearchParams{TargetBudget: 1, MinPrice: &neg, Page: 1, PageSize: 10}, "minPrice"},
		{"maxNeg", SearchParams{TargetBudget: 1, MaxPrice: &neg, Page: 1, PageSize: 10}, "maxPrice"},
		{"bedsNeg", SearchParams{TargetBudget: 1, MinBedrooms: &beds, Page: 1, PageSize: 10}, "minBedrooms"},
		{"page0", SearchParams{TargetBudget: 1, Page: 0, PageSize: 10}, "page"},
		{"size101", SearchParams{TargetBudget: 1, Page: 1, PageSize: 101}, "pageSize"},
		{"cityLong", SearchParams{TargetBudget: 1, City: strings.Repeat("ä", MaxQueryLen+1), Page: 1, PageSize: 10}, "city"},
		{"kwLong", SearchParams{TargetBudget: 1, Keyword: strings.Repeat("x", MaxQueryLen+1), Page: 1, PageSize: 10}, "keyword"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := tc.p
			err := ValidateParams(&p)
			var ve *ValidationError
			if !errors.As(err, &ve) || ve.Field != tc.field {
				t.Fatalf("got %v want field %s", err, tc.field)
			}
			_ = ve.Error()
		})
	}
}
