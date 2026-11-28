package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"budgettracker/internal/budget"
)

type AddHandler struct {
	Logger *slog.Logger
	Store  budget.Store
}

type ListHandler struct {
	Logger *slog.Logger
	Store  budget.Store
}

type BalanceHandler struct {
	Logger *slog.Logger
	Store  budget.Store
}

func (h *AddHandler) AddFunc(w http.ResponseWriter, r *http.Request) {

	var t budget.Transaction

	dec := json.NewDecoder((http.MaxBytesReader(w, r.Body, 1<<20)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&t); err != nil {
		http.Error(w, "Invalid JSON body.", http.StatusBadRequest)
		return
	}

	y, m, d := time.Now().Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)

	if err := budget.AddValidation(h.Store, &t, today); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	created := h.Store.Add(t)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(created); err != nil {
		h.Logger.Error("add response write failed", "error", err)
	}
}

func (h *ListHandler) ListFunc(w http.ResponseWriter, r *http.Request) {

	created := h.Store.List()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(created); err != nil {
		h.Logger.Error("Health check write failed", "error", err)
	}
}

func (h *BalanceHandler) BalanceFunc(w http.ResponseWriter, r *http.Request) {

	created := budget.Balance(h.Store)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(created); err != nil {
		h.Logger.Error("Health check write failed", "error", err)
	}
}
