package httpadapter

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ledgerflow/billing/internal/domain"
	"github.com/ledgerflow/billing/internal/usecase"
)

// Handler wires HTTP routes to billing usecases
type Handler struct {
	uc *usecase.BillingUsecase
	db *pgxpool.Pool
}

func NewHandler(uc *usecase.BillingUsecase, db *pgxpool.Pool) *Handler {
	return &Handler{uc: uc, db: db}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("POST /plans", h.createPlan)
	mux.HandleFunc("GET /plans", h.listPlans)
	mux.HandleFunc("POST /subscriptions", h.createSubscription)
	mux.HandleFunc("GET /subscriptions", h.listSubscriptions)
	mux.HandleFunc("POST /invoices/generate", h.generateInvoice)
	mux.HandleFunc("GET /invoices", h.listInvoices)
	mux.HandleFunc("POST /invoices/{id}/pay", h.payInvoice)
	return mux
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	if err := h.db.Ping(r.Context()); err != nil {
		http.Error(w, "db down", 503)
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok", "service": "billing"})
}

func (h *Handler) createPlan(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name     string `json:"name"`
		Amount   int64  `json:"amount"`
		Currency string `json:"currency"`
		Interval string `json:"interval"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", 400)
		return
	}
	p, err := h.uc.CreatePlan(r.Context(), in.Name, in.Currency, in.Interval, in.Amount)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 201, p)
}

func (h *Handler) listPlans(w http.ResponseWriter, r *http.Request) {
	list, err := h.uc.ListPlans(r.Context())
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, 200, list)
}

func (h *Handler) createSubscription(w http.ResponseWriter, r *http.Request) {
	var in struct {
		AccountID string `json:"account_id"`
		PlanID    string `json:"plan_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", 400)
		return
	}
	sub, err := h.uc.CreateSubscription(r.Context(), in.AccountID, in.PlanID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 201, sub)
}

func (h *Handler) listSubscriptions(w http.ResponseWriter, r *http.Request) {
	list, err := h.uc.ListSubscriptions(r.Context())
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, 200, list)
}

func (h *Handler) generateInvoice(w http.ResponseWriter, r *http.Request) {
	var in struct {
		SubscriptionID string `json:"subscription_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", 400)
		return
	}
	inv, err := h.uc.GenerateInvoice(r.Context(), in.SubscriptionID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 201, inv)
}

func (h *Handler) payInvoice(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	inv, err := h.uc.PayInvoice(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, inv)
}

func (h *Handler) listInvoices(w http.ResponseWriter, r *http.Request) {
	list, err := h.uc.ListInvoices(r.Context())
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, 200, list)
}

func writeErr(w http.ResponseWriter, err error) {
	if strings.Contains(err.Error(), "ledger error") {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	switch {
	case errors.Is(err, domain.ErrPlanNotFound), errors.Is(err, domain.ErrSubNotFound), errors.Is(err, domain.ErrInvoiceNotFound):
		http.Error(w, err.Error(), 404)
	case errors.Is(err, domain.ErrInvoiceAlreadyPaid), errors.Is(err, domain.ErrDuplicateInvoice):
		http.Error(w, err.Error(), 409)
	case errors.Is(err, domain.ErrInvalidInput):
		http.Error(w, err.Error(), 400)
	default:
		http.Error(w, err.Error(), 400)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
