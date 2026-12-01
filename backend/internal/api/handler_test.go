package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"listing-search/internal/listing"
)

func testHandler(t *testing.T) *Handler {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	path := filepath.Join(filepath.Dir(file), "..", "..", "..", "sample_listings.json")
	listings, err := listing.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return &Handler{Listings: listings, AsOf: time.Date(2026, 9, 5, 0, 0, 0, 0, time.UTC)}
}

func TestSearchOK(t *testing.T) {
	h := testHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/listings/search?targetBudget=450000&city=Springfield&pageSize=2", nil)
	rec := httptest.NewRecorder()
	h.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("missing security header")
	}
	var body listing.SearchResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || len(body.Results) == 0 {
		t.Fatalf("bad body: %s", rec.Body.String())
	}
	if body.Results[0].Address == "" || body.Results[0].RelevanceScore == 0 {
		t.Fatalf("missing fields: %+v", body.Results[0])
	}
}

func TestParseValidationMatrix(t *testing.T) {
	h := testHandler(t)
	cases := []struct {
		url    string
		status int
		field  string
	}{
		{"/api/listings/search?targetBudget=450000&minPrice=600000&maxPrice=400000", 400, "minPrice"},
		{"/api/listings/search?targetBudget=450000&pageSize=0", 400, "pageSize"},
		{"/api/listings/search?targetBudget=nan", 400, "targetBudget"},
		{"/api/listings/search?targetBudget=450000&minPrice=", 400, "minPrice"},
		{"/api/listings/search?targetBudget=450000&page=1&page=2", 400, "page"},
		{"/api/listings/search?targetBudget=450000&foo=1", 400, "foo"},
		{"/api/listings/search?targetBudget=450000&city=" + strings.Repeat("x", listing.MaxQueryLen+1), 400, "city"},
		{"/api/listings/search?targetBudget=450000&page=" + "9223372036854775807", 200, ""},
	}
	for _, tc := range cases {
		rec := httptest.NewRecorder()
		h.Routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.url, nil))
		if rec.Code != tc.status {
			t.Fatalf("%s => %d want %d body=%s", tc.url, rec.Code, tc.status, rec.Body.String())
		}
		if tc.status == 400 {
			var body errorBody
			_ = json.Unmarshal(rec.Body.Bytes(), &body)
			if body.Detail == "" || (tc.field != "" && body.Field != tc.field) {
				t.Fatalf("%s body=%s", tc.url, rec.Body.String())
			}
		}
	}
}

func TestParseSearchParamsUnit(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/x?targetBudget=100&pageSize=5", nil)
	p, err := ParseSearchParams(req)
	if err != nil || p.PageSize != 5 || p.Page != 1 {
		t.Fatalf("%+v %v", p, err)
	}
}
