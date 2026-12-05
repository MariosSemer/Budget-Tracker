package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"budgettracker/internal/budget"
	"budgettracker/internal/jsons"
)

type Handler struct {
	Logger *slog.Logger
	Store  budget.Service
}

func NewHandler(logger *slog.Logger, store budget.Service) *Handler {
	return &Handler{
		Logger: logger,
		Store:  store,
	}
}

func (h *Handler) AddFunc(w http.ResponseWriter, r *http.Request) {

	var t budget.Transaction

	dec := json.NewDecoder((http.MaxBytesReader(w, r.Body, 1<<20)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&t); err != nil {
		http.Error(w, "Invalid JSON body.", http.StatusBadRequest)
		return
	}

	y, m, d := time.Now().Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)

	if err := budget.AddValidation(r.Context(), h.Store, &t, today); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	added, err := h.Store.Add(r.Context(), t)
	if err != nil {
		h.Logger.Error("add failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	slog.Info("transaction added", "id", added.ID)

	if err := jsons.Write(w, http.StatusOK, added); err != nil {
		h.Logger.Error("add response write failed", "error", err)
	}
}

func (h *Handler) ListFunc(w http.ResponseWriter, r *http.Request) {

	listed, err := h.Store.List(r.Context())
	if err != nil {
		h.Logger.Error("list failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if err := jsons.Write(w, http.StatusOK, listed); err != nil {
		h.Logger.Error("Listing items failed", "error", err)
	}
}

func (h *Handler) BalanceFunc(w http.ResponseWriter, r *http.Request) {

	balance, err := budget.Balance(r.Context(), h.Store)
	if err != nil {
		h.Logger.Error("balance failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if err := jsons.Write(w, http.StatusOK, balance); err != nil {
		h.Logger.Error("Balance result failed", "error", err)
	}
}
