package httpadapter

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ledgerflow/ledger/internal/domain"
	"github.com/ledgerflow/ledger/internal/usecase"
)

// Handler wires HTTP routes to the usecase layer
type Handler struct {
	uc *usecase.LedgerUsecase
	db *pgxpool.Pool
}

func NewHandler(uc *usecase.LedgerUsecase, db *pgxpool.Pool) *Handler {
	return &Handler{uc: uc, db: db}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("POST /accounts", h.createAccount)
	mux.HandleFunc("GET /accounts", h.listAccounts)
	mux.HandleFunc("GET /accounts/{id}/balance", h.getAccountBalance)
	mux.HandleFunc("GET /accounts/{id}/entries", h.listAccountEntries)
	mux.HandleFunc("POST /transactions", h.postTransaction)
	mux.HandleFunc("GET /transactions", h.listTransactions)
	mux.HandleFunc("POST /transactions/{id}/reverse", h.reverseTransaction)

	return Chain(mux, RecoveryMiddleware, RequestIDMiddleware, LoggingMiddleware)
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	if err := h.db.Ping(r.Context()); err != nil {
		http.Error(w, "db down", 503)
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok", "service": "ledger"})
}

func (h *Handler) createAccount(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name     string `json:"name"`
		Type     string `json:"type"`
		Currency string `json:"currency"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", 400)
		return
	}
	acc, err := h.uc.CreateAccount(r.Context(), in.Name, in.Type, in.Currency)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	writeJSON(w, 201, acc)
}

func (h *Handler) listAccounts(w http.ResponseWriter, r *http.Request) {
	accs, err := h.uc.ListAccounts(r.Context())
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, 200, accs)
}

func (h *Handler) getAccountBalance(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	acc, err := h.uc.GetAccountBalance(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, 200, acc)
}

func (h *Handler) listAccountEntries(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	limit, offset := parsePagination(r)
	entries, err := h.uc.ListAccountEntries(r.Context(), id, limit, offset)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, 200, entries)
}

func (h *Handler) postTransaction(w http.ResponseWriter, r *http.Request) {
	var in domain.Transaction
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", 400)
		return
	}
	id, err := h.uc.PostTransaction(r.Context(), in)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, 201, map[string]string{"transaction_id": id})
}

func (h *Handler) listTransactions(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)
	list, err := h.uc.ListTransactions(r.Context(), limit, offset)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, 200, list)
}

func (h *Handler) reverseTransaction(w http.ResponseWriter, r *http.Request) {
	origID := r.PathValue("id")
	revID, err := h.uc.ReverseTransaction(r.Context(), origID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, 201, map[string]string{
		"original_transaction_id": origID,
		"reversal_transaction_id": revID,
	})
}

func writeDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrDuplicateRef), errors.Is(err, domain.ErrAlreadyReversed):
		http.Error(w, err.Error(), 409)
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

// parsePagination extracts limit and offset query params with defaults
func parsePagination(r *http.Request) (int, int) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}
