package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/shivanshumangal007-dev/gohook/internal/api"
	"github.com/shivanshumangal007-dev/gohook/internal/store"
)

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		slog.Info("http request",
			"method", r.Method,
			"path", r.URL.Path,
			"duration", time.Since(start).String(),
		)
	})
}
func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file loaded; using process environment")
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	postgresStore, err := store.NewPostgresStore(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer postgresStore.Close()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	apiHandlers := &api.Api{Db: *postgresStore}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /endpoint", apiHandlers.CreateEndpoint)
	mux.HandleFunc("GET /endpoint/{id}", apiHandlers.GetEndpoint)
	mux.HandleFunc("POST /event", apiHandlers.CreateEvent)
	mux.HandleFunc("GET /event/{id}", apiHandlers.GetEventById)
	mux.HandleFunc("POST /delivery", apiHandlers.CreateDelivery)
	mux.HandleFunc("GET /delivery/{delivery_id}", apiHandlers.GetDeliveryByID)
	mux.HandleFunc("PUT /delivery/{delivery_id}", apiHandlers.UpdateDelivery)

	handler := loggingMiddleware(mux)
	srv := &http.Server{
		Addr:         ":8080",
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		slog.Info("server starting", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed", "err", err)
			os.Exit(1)
		}
	}()

	// Graceful shutdown on SIGINT / SIGTERM
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down server...")

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("forced shutdown", "err", err)
		os.Exit(1)
	}
	slog.Info("server stopped cleanly")

}
