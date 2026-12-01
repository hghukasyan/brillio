package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMalformedQueryReturns400(t *testing.T) {
	h := testHandler(t)
	cases := []struct {
		name string
		raw  string
	}{
		{"badPercent", "targetBudget=450000&minPrice=%ZZ"},
		{"semicolonSeparator", "targetBudget=450000&city=Springfield;minPrice=1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/listings/search", nil)
			req.URL.RawQuery = tc.raw
			rec := httptest.NewRecorder()
			h.Routes().ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
			}
			var body errorBody
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Detail == "" {
				t.Fatalf("expected validation JSON, got %s", rec.Body.String())
			}
		})
	}

	t.Run("validControl", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/listings/search?targetBudget=450000&city=Springfield&pageSize=2", nil)
		rec := httptest.NewRecorder()
		h.Routes().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
		}
	})
}
