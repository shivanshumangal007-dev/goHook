package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/shivanshumangal007-dev/gohook/internal/api"
	"github.com/shivanshumangal007-dev/gohook/internal/store"
)

// 1. Custom Syslog-formatted slog handler
type SyslogTextHandler struct {
	out io.Writer
	tag string
}

func (h *SyslogTextHandler) Enabled(_ context.Context, _ slog.Level) bool { return true }
func (h *SyslogTextHandler) WithAttrs(attrs []slog.Attr) slog.Handler     { return h }
func (h *SyslogTextHandler) WithGroup(name string) slog.Handler           { return h }

func (h *SyslogTextHandler) Handle(_ context.Context, r slog.Record) error {
	host, _ := os.Hostname()
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s %s: [%s] %s",
		r.Time.Format(time.Stamp), host, h.tag, r.Level.String(), r.Message)
	r.Attrs(func(a slog.Attr) bool {
		fmt.Fprintf(&b, " %s=%v", a.Key, a.Value)
		return true
	})
	b.WriteByte('\n')
	_, err := io.WriteString(h.out, b.String())
	return err
}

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
	// 2. Initialize syslog-formatted logger first (so startup logs use it too)
	logger := slog.New(&SyslogTextHandler{out: os.Stdout, tag: "gohook"})
	slog.SetDefault(logger)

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

	apiHandlers := &api.Api{Db: *postgresStore}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /endpoints", apiHandlers.CreateEndpoint)
	mux.HandleFunc("GET /endpoints/{id}", apiHandlers.GetEndpoint)
	mux.HandleFunc("PUT /endpoints/{id}", apiHandlers.UpdateEndpoint)
	mux.HandleFunc("GET /endpoints", apiHandlers.GetEndpoints)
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

	// 3. Fresh timeout context for shutdown (instead of reusing startup ctx)
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("forced shutdown", "err", err)
		os.Exit(1)
	}
	slog.Info("server stopped cleanly")
}
