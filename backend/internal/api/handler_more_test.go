package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestHealthAndEmptyNumericAndMinBedrooms(t *testing.T) {
	h := testHandler(t)
	h.Log = slog.New(slog.NewTextHandler(os.Stderr, nil))

	rec := httptest.NewRecorder()
	h.Routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != 200 {
		t.Fatal(rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.Routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/listings/search?targetBudget=450000&minBedrooms=abc", nil))
	if rec.Code != 400 {
		t.Fatal(rec.Body.String())
	}
	var body errorBody
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if body.Field != "minBedrooms" {
		t.Fatalf("%+v", body)
	}

	rec = httptest.NewRecorder()
	h.Routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/listings/search?minPrice=1", nil))
	if rec.Code != 400 {
		t.Fatal("targetBudget required")
	}

	rec = httptest.NewRecorder()
	h.Routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/listings/search?targetBudget=450000&minBedrooms=", nil))
	if rec.Code != 400 {
		t.Fatal("empty minBedrooms")
	}

	rec = httptest.NewRecorder()
	h.Routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/listings/search?targetBudget=450000&maxPrice=inf", nil))
	if rec.Code != 400 {
		t.Fatal("inf maxPrice")
	}
}
