package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"listing-search/internal/listing"
)

type Handler struct {
	Listings []listing.Listing
	AsOf     time.Time // zero => now UTC; set in tests / --as-of
	Log      *slog.Logger
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("GET /api/listings/search", h.search)
	return secureHeaders(mux)
}

func (h *Handler) logger() *slog.Logger {
	if h.Log != nil {
		return h.Log
	}
	return slog.Default()
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(h.logger(), w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) search(w http.ResponseWriter, r *http.Request) {
	params, err := ParseSearchParams(r)
	if err != nil {
		writeValidationError(h.logger(), w, err)
		return
	}

	asOf := h.AsOf
	if asOf.IsZero() {
		asOf = time.Now().UTC()
	}

	res, err := listing.Search(h.Listings, params, asOf)
	if err != nil {
		writeValidationError(h.logger(), w, err)
		return
	}
	writeJSON(h.logger(), w, http.StatusOK, res)
}

type errorBody struct {
	Detail string `json:"detail"`
	Field  string `json:"field,omitempty"`
}

func writeValidationError(log *slog.Logger, w http.ResponseWriter, err error) {
	var ve *listing.ValidationError
	if errors.As(err, &ve) {
		writeJSON(log, w, http.StatusBadRequest, errorBody{Detail: ve.Error(), Field: ve.Field})
		return
	}
	log.Error("search failed", "err", err)
	writeJSON(log, w, http.StatusInternalServerError, errorBody{Detail: "internal error"})
}

func writeJSON(log *slog.Logger, w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Error("encode response", "err", err)
	}
}

func secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}
