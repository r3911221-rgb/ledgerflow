package httpadapter

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ledgerflow/payments/internal/domain"
	"github.com/ledgerflow/payments/internal/usecase"
)

// Handler wires HTTP routes to payment usecases
type Handler struct {
	uc *usecase.PaymentUsecase
	db *pgxpool.Pool
}

func NewHandler(uc *usecase.PaymentUsecase, db *pgxpool.Pool) *Handler {
	return &Handler{uc: uc, db: db}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("POST /payments", h.createIntent)
	mux.HandleFunc("GET /payments", h.listIntents)
	mux.HandleFunc("POST /payments/{id}/confirm", h.confirmIntent)
	return mux
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	if err := h.db.Ping(r.Context()); err != nil {
		http.Error(w, "db down", 503)
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok", "service": "payments"})
}

func (h *Handler) createIntent(w http.ResponseWriter, r *http.Request) {
	var in struct {
		InvoiceID      string `json:"invoice_id"`
		Amount         int64  `json:"amount"`
		Currency       string `json:"currency"`
		IdempotencyKey string `json:"idempotency_key"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", 400)
		return
	}
	intent, err := h.uc.CreateIntent(r.Context(), in.InvoiceID, in.Amount, in.Currency, in.IdempotencyKey)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 201, intent)
}

func (h *Handler) listIntents(w http.ResponseWriter, r *http.Request) {
	list, err := h.uc.ListIntents(r.Context())
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, 200, list)
}

func (h *Handler) confirmIntent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	intent, err := h.uc.ConfirmIntent(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, intent)
}

func writeErr(w http.ResponseWriter, err error) {
	if strings.Contains(err.Error(), "billing error") {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	switch {
	case errors.Is(err, domain.ErrNotFound):
		http.Error(w, err.Error(), 404)
	case errors.Is(err, domain.ErrDuplicateKey), errors.Is(err, domain.ErrAlreadyConfirmed):
		http.Error(w, err.Error(), 409)
	default:
		http.Error(w, err.Error(), 400)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
