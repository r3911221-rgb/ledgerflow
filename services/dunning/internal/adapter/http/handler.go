package httpadapter

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ledgerflow/dunning/internal/domain"
	"github.com/ledgerflow/dunning/internal/usecase"
)

// Handler wires HTTP routes to dunning usecases
type Handler struct {
	uc *usecase.DunningUsecase
	db *pgxpool.Pool
}

func NewHandler(uc *usecase.DunningUsecase, db *pgxpool.Pool) *Handler {
	return &Handler{uc: uc, db: db}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("POST /dunning/cases", h.startCase)
	mux.HandleFunc("GET /dunning/cases", h.listCases)
	mux.HandleFunc("POST /dunning/cases/{id}/retry", h.retryCase)
	mux.HandleFunc("POST /dunning/cases/{id}/resolve", h.resolveCase)
	return mux
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	if err := h.db.Ping(r.Context()); err != nil {
		http.Error(w, "db down", 503)
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok", "service": "dunning"})
}

func (h *Handler) startCase(w http.ResponseWriter, r *http.Request) {
	var in struct {
		InvoiceID   string `json:"invoice_id"`
		MaxAttempts int    `json:"max_attempts"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", 400)
		return
	}
	c, err := h.uc.StartCase(r.Context(), in.InvoiceID, in.MaxAttempts)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 201, c)
}

func (h *Handler) listCases(w http.ResponseWriter, r *http.Request) {
	list, err := h.uc.ListCases(r.Context())
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, 200, list)
}

func (h *Handler) retryCase(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var in struct {
		Error string `json:"error"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	c, err := h.uc.RetryCase(r.Context(), id, in.Error)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, c)
}

func (h *Handler) resolveCase(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := h.uc.ResolveCase(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, c)
}

func writeErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		http.Error(w, err.Error(), 404)
	case errors.Is(err, domain.ErrNotActive):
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
