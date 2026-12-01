package api

import (
	"math"
	"net/http"
	"net/url"
	"strconv"

	"listing-search/internal/listing"
)

var knownQueryKeys = map[string]struct{}{
	"targetBudget": {},
	"minPrice":     {},
	"maxPrice":     {},
	"minBedrooms":  {},
	"city":         {},
	"keyword":      {},
	"page":         {},
	"pageSize":     {},
}

// ParseSearchParams maps HTTP query values into SearchParams.
// Uses url.ParseQuery on RawQuery so malformed escapes / semicolon separators fail loudly.
// Domain ValidateParams owns semantic rules; this layer owns wire-format parsing.
func ParseSearchParams(r *http.Request) (listing.SearchParams, error) {
	q, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return listing.SearchParams{}, &listing.ValidationError{
			Field:   "query",
			Message: "malformed query string",
		}
	}

	for key := range q {
		if _, ok := knownQueryKeys[key]; !ok {
			return listing.SearchParams{}, &listing.ValidationError{
				Field: key, Message: "unknown query parameter",
			}
		}
		if len(q[key]) > 1 {
			return listing.SearchParams{}, &listing.ValidationError{
				Field: key, Message: "duplicate query parameter",
			}
		}
	}

	budget, err := requireFloat(q, "targetBudget")
	if err != nil {
		return listing.SearchParams{}, err
	}

	page, err := optionalIntDefault(q, "page", listing.DefaultPage)
	if err != nil {
		return listing.SearchParams{}, err
	}
	pageSize, err := optionalIntDefault(q, "pageSize", listing.DefaultSize)
	if err != nil {
		return listing.SearchParams{}, err
	}

	city, err := optionalText(q, "city")
	if err != nil {
		return listing.SearchParams{}, err
	}
	keyword, err := optionalText(q, "keyword")
	if err != nil {
		return listing.SearchParams{}, err
	}

	params := listing.SearchParams{
		TargetBudget: budget,
		City:         city,
		Keyword:      keyword,
		Page:         page,
		PageSize:     pageSize,
	}

	if hasKey(q, "minPrice") {
		v, err := requireFloat(q, "minPrice")
		if err != nil {
			return listing.SearchParams{}, err
		}
		params.MinPrice = &v
	}
	if hasKey(q, "maxPrice") {
		v, err := requireFloat(q, "maxPrice")
		if err != nil {
			return listing.SearchParams{}, err
		}
		params.MaxPrice = &v
	}
	if hasKey(q, "minBedrooms") {
		v, err := requireInt(q, "minBedrooms")
		if err != nil {
			return listing.SearchParams{}, err
		}
		params.MinBedrooms = &v
	}

	// Semantic validation is owned by listing.Search → ValidateParams.
	return params, nil
}

func hasKey(q url.Values, key string) bool {
	_, ok := q[key]
	return ok
}

func requireFloat(q url.Values, key string) (float64, error) {
	vals, ok := q[key]
	if !ok {
		return 0, &listing.ValidationError{Field: key, Message: "is required"}
	}
	if vals[0] == "" {
		return 0, &listing.ValidationError{Field: key, Message: "must not be empty"}
	}
	v, err := strconv.ParseFloat(vals[0], 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, &listing.ValidationError{Field: key, Message: "must be a finite number"}
	}
	return v, nil
}

func requireInt(q url.Values, key string) (int, error) {
	vals, ok := q[key]
	if !ok {
		return 0, &listing.ValidationError{Field: key, Message: "is required"}
	}
	if vals[0] == "" {
		return 0, &listing.ValidationError{Field: key, Message: "must not be empty"}
	}
	v, err := strconv.Atoi(vals[0])
	if err != nil {
		return 0, &listing.ValidationError{Field: key, Message: "must be an integer"}
	}
	return v, nil
}

func optionalIntDefault(q url.Values, key string, def int) (int, error) {
	if !hasKey(q, key) {
		return def, nil
	}
	return requireInt(q, key)
}

func optionalText(q url.Values, key string) (string, error) {
	if !hasKey(q, key) {
		return "", nil
	}
	return q[key][0], nil
}
