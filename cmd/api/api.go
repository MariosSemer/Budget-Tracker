package main

import (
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
	store := budget.NewMemoryStore()
	addHandler := &handlers.AddHandler{
		Logger: slog.Default(),
		Store:  store,
	}

	listHandler := &handlers.ListHandler{
		Logger: slog.Default(),
		Store:  store,
	}

	balanceHandler := &handlers.BalanceHandler{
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
	r.Get("/health", healthHandler.Check)
	r.Post("/transactions", addHandler.AddFunc)
	r.Get("/transactions", listHandler.ListFunc)
	r.Get("/balance", balanceHandler.BalanceFunc)

	return r
}

// run
func (app *application) run(h http.Handler) error {
	srv := &http.Server{
		Addr:         app.config.addr,
		Handler:      h,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Second * 60,
	}

	slog.Info("server starting", "addr", app.config.addr)

	return srv.ListenAndServe()
}

type application struct {
	config config
}

type config struct {
	addr string
	db   dbConfig
}

type dbConfig struct {
	dsn string
}
