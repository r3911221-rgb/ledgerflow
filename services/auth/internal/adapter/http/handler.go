package httpadapter

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ledgerflow/auth/internal/domain"
	"github.com/ledgerflow/auth/internal/usecase"
)

// Handler wires HTTP routes to auth usecases
type Handler struct {
	uc *usecase.AuthUsecase
	db *pgxpool.Pool
}

func NewHandler(uc *usecase.AuthUsecase, db *pgxpool.Pool) *Handler {
	return &Handler{uc: uc, db: db}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("POST /tenants", h.createTenant)
	mux.HandleFunc("GET /tenants", h.listTenants)
	mux.HandleFunc("POST /tenants/{id}/api-keys", h.createAPIKey)
	mux.HandleFunc("GET /tenants/{id}/api-keys", h.listKeys)
	mux.HandleFunc("POST /auth/verify", h.verifyKey)
	return mux
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	if err := h.db.Ping(r.Context()); err != nil {
		http.Error(w, "db down", 503)
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok", "service": "auth"})
}

func (h *Handler) createTenant(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", 400)
		return
	}
	t, err := h.uc.CreateTenant(r.Context(), in.Name)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 201, t)
}

func (h *Handler) listTenants(w http.ResponseWriter, r *http.Request) {
	list, err := h.uc.ListTenants(r.Context())
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, 200, list)
}

func (h *Handler) createAPIKey(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	k, err := h.uc.CreateAPIKey(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 201, k)
}

func (h *Handler) listKeys(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	list, err := h.uc.ListKeysByTenant(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, list)
}

func (h *Handler) verifyKey(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("X-API-Key")
	var in struct {
		APIKey string `json:"api_key"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	if key == "" {
		key = in.APIKey
	}
	tenantID, err := h.uc.VerifyAPIKey(r.Context(), key)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]string{"tenant_id": tenantID})
}

func writeErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrUnauthorized):
		http.Error(w, err.Error(), 401)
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
