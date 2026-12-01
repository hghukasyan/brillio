package api

import (
	"net/http"
	"net/url"
	"testing"
)

func FuzzParseSearchParams(f *testing.F) {
	f.Add("targetBudget=450000&page=1&pageSize=10")
	f.Add("targetBudget=&page=0")
	f.Add("targetBudget=1&page=1&page=2")
	f.Add("targetBudget=1&unknown=1")
	f.Fuzz(func(t *testing.T, rawQuery string) {
		// Build a Request without httptest.NewRequest so malformed strings cannot panic the harness.
		u := &url.URL{Scheme: "http", Host: "example.com", Path: "/api/listings/search"}
		u.RawQuery = rawQuery
		req := &http.Request{Method: http.MethodGet, URL: u}
		_, _ = ParseSearchParams(req) // must not panic
	})
}
