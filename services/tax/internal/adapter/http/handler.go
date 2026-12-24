package httpadapter

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ledgerflow/tax/internal/domain"
	"github.com/ledgerflow/tax/internal/usecase"
)

// Handler wires HTTP routes to tax usecases
type Handler struct {
	uc *usecase.TaxUsecase
	db *pgxpool.Pool
}

func NewHandler(uc *usecase.TaxUsecase, db *pgxpool.Pool) *Handler {
	return &Handler{uc: uc, db: db}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("GET /tax/rules", h.listRules)
	mux.HandleFunc("POST /tax/rules", h.upsertRule)
	mux.HandleFunc("POST /tax/calculate", h.calculate)
	return mux
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	if err := h.db.Ping(r.Context()); err != nil {
		http.Error(w, "db down", 503)
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok", "service": "tax"})
}

func (h *Handler) listRules(w http.ResponseWriter, r *http.Request) {
	list, err := h.uc.ListRules(r.Context())
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, 200, list)
}

func (h *Handler) upsertRule(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Country string `json:"country"`
		TaxName string `json:"tax_name"`
		RateBps int    `json:"rate_bps"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", 400)
		return
	}
	rule, err := h.uc.UpsertRule(r.Context(), in.Country, in.TaxName, in.RateBps)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 201, rule)
}

func (h *Handler) calculate(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Country string `json:"country"`
		Amount  int64  `json:"amount"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", 400)
		return
	}
	calc, err := h.uc.Calculate(r.Context(), in.Country, in.Amount)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, calc)
}

func writeErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrRuleNotFound):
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
