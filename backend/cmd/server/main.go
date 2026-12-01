package main

import (
	"context"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"listing-search/internal/api"
	"listing-search/internal/listing"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8000", "HTTP listen address")
	data := flag.String("data", "", "Path to sample_listings.json")
	asOfStr := flag.String("as-of", "", "Evaluation date YYYY-MM-DD (UTC); default today UTC")
	staticDir := flag.String("static", "", "Optional directory of built frontend assets to serve")
	flag.Parse()

	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	path := *data
	if path == "" {
		path = findData()
	}

	listings, err := listing.Load(path)
	if err != nil {
		log.Error("load listings", "err", err)
		os.Exit(1)
	}

	var asOf time.Time
	if *asOfStr != "" {
		asOf, err = time.Parse("2006-01-02", *asOfStr)
		if err != nil {
			log.Error("invalid --as-of", "value", *asOfStr, "err", err)
			os.Exit(1)
		}
		asOf = time.Date(asOf.Year(), asOf.Month(), asOf.Day(), 0, 0, 0, 0, time.UTC)
	}

	apiHandler := &api.Handler{Listings: listings, AsOf: asOf, Log: log}
	var handler http.Handler = apiHandler.Routes()
	if *staticDir != "" {
		handler = withStatic(*staticDir, apiHandler.Routes())
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Info("listening",
			"addr", *addr,
			"listings", len(listings),
			"asOf", asOfLabel(asOf),
			"static", *staticDir,
		)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("server stopped", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("shutdown", "err", err)
		os.Exit(1)
	}
	log.Info("shutdown complete")
}

func asOfLabel(t time.Time) string {
	if t.IsZero() {
		return "now"
	}
	return t.Format("2006-01-02")
}

func withStatic(dir string, apiMux http.Handler) http.Handler {
	files := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" || strings.HasPrefix(r.URL.Path, "/api/") {
			apiMux.ServeHTTP(w, r)
			return
		}
		// No SPA fallback: missing files return FileServer's 404, not index.html.
		files.ServeHTTP(w, r)
	})
}

func findData() string {
	for _, p := range []string{
		"sample_listings.json",
		filepath.Join("..", "sample_listings.json"),
		filepath.Join("..", "..", "sample_listings.json"),
	} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return filepath.Join("..", "..", "sample_listings.json")
}
