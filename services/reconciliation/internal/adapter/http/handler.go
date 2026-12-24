package httpadapter

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ledgerflow/reconciliation/internal/domain"
	"github.com/ledgerflow/reconciliation/internal/usecase"
)

// Handler wires HTTP routes to reconciliation usecases
type Handler struct {
	uc *usecase.ReconciliationUsecase
	db *pgxpool.Pool
}

func NewHandler(uc *usecase.ReconciliationUsecase, db *pgxpool.Pool) *Handler {
	return &Handler{uc: uc, db: db}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("POST /reconciliation/import", h.importRecords)
	mux.HandleFunc("GET /reconciliation/records", h.listRecords)
	mux.HandleFunc("GET /reconciliation/exceptions", h.listExceptions)
	return mux
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	if err := h.db.Ping(r.Context()); err != nil {
		http.Error(w, "db down", 503)
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok", "service": "reconciliation"})
}

func (h *Handler) importRecords(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Records []domain.ExternalRecord `json:"records"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", 400)
		return
	}
	res, err := h.uc.ImportRecords(r.Context(), in.Records)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"records": res})
}

func (h *Handler) listRecords(w http.ResponseWriter, r *http.Request) {
	list, err := h.uc.ListRecords(r.Context())
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, 200, list)
}

func (h *Handler) listExceptions(w http.ResponseWriter, r *http.Request) {
	list, err := h.uc.ListExceptions(r.Context())
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, 200, list)
}

func writeErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		http.Error(w, err.Error(), 400)
	case errors.Is(err, domain.ErrNotFound):
		http.Error(w, err.Error(), 404)
	default:
		http.Error(w, err.Error(), 400)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
