package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"budgettracker/internal/budget"
	handlers "budgettracker/internal/httpapi"
)

// middleware logger
func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

		next.ServeHTTP(ww, r)

		status := ww.Status()

		level := slog.LevelInfo
		switch {
		case status >= 500:
			level = slog.LevelError
		case status >= 400:
			level = slog.LevelWarn
		}

		slog.Log(r.Context(), level, "request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", status,
			"duration", time.Since(start),
			"request_id", middleware.GetReqID(r.Context()),
		)
	})
}

// mount
func (app *application) mount() http.Handler {
	r := chi.NewRouter()
	store := budget.New()
	handler := &handlers.Handler{
		Logger: slog.Default(),
		Store:  store,
	}

	// A good base middleware stack
	r.Use(middleware.RequestID)
	r.Use(middleware.ClientIPFromRemoteAddr) // pick one ClientIPFrom* based on your infra, see below
	r.Use(requestLogger)
	r.Use(middleware.Recoverer)

	// Set a timeout value on the request context (ctx), that will signal
	// through ctx.Done() that the request has timed out and further
	// processing should be stopped.
	r.Use(middleware.Timeout(60 * time.Second))

	healthHandler := &handlers.HealthHandler{}
	// Shutdown testing
	r.Get("/slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(5 * time.Second)
		w.Write([]byte("done\n"))
	})
	r.Get("/health", healthHandler.Check)
	r.Post("/transactions", handler.AddFunc)
	r.Get("/transactions", handler.ListFunc)
	r.Get("/balance", handler.BalanceFunc)

	return r
}

// run
func (app *application) run(ctx context.Context, h http.Handler) error {
	srv := &http.Server{
		Addr:         app.config.addr,
		Handler:      h,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Second * 60,
	}

	serverErr := make(chan error, 1)
	go func() {
		slog.Info("server starting", "addr", app.config.addr)
		serverErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
		slog.Info("shutting down")
	}

	// ctx is already cancelled, so use a fresh parent
	shutdownCtx, cancel := context.WithTimeout(context.Background(), app.config.Web.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		srv.Close()
		return fmt.Errorf("graceful shutdown: %w", err)
	}

	if err := <-serverErr; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

type application struct {
	config config
}

type config struct {
	addr string
	db   dbConfig
	Web  webConfig
}

type dbConfig struct {
	dsn string
}

type webConfig struct {
	ShutdownTimeout time.Duration
}
