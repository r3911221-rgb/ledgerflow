package httpadapter

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ledgerflow/webhook/internal/domain"
	"github.com/ledgerflow/webhook/internal/usecase"
)

// Handler wires HTTP routes to webhook usecases
type Handler struct {
	uc *usecase.WebhookUsecase
	db *pgxpool.Pool
}

func NewHandler(uc *usecase.WebhookUsecase, db *pgxpool.Pool) *Handler {
	return &Handler{uc: uc, db: db}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("POST /endpoints", h.createEndpoint)
	mux.HandleFunc("GET /endpoints", h.listEndpoints)
	mux.HandleFunc("POST /events", h.triggerEvent)
	mux.HandleFunc("GET /deliveries", h.listDeliveries)
	return mux
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	if err := h.db.Ping(r.Context()); err != nil {
		http.Error(w, "db down", 503)
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok", "service": "webhook"})
}

func (h *Handler) createEndpoint(w http.ResponseWriter, r *http.Request) {
	var in struct {
		URL    string `json:"url"`
		Secret string `json:"secret"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", 400)
		return
	}
	ep, err := h.uc.CreateEndpoint(r.Context(), in.URL, in.Secret)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 201, ep)
}

func (h *Handler) listEndpoints(w http.ResponseWriter, r *http.Request) {
	list, err := h.uc.ListEndpoints(r.Context())
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, 200, list)
}

func (h *Handler) triggerEvent(w http.ResponseWriter, r *http.Request) {
	var in struct {
		EventType string          `json:"event_type"`
		Payload   json.RawMessage `json:"payload"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", 400)
		return
	}
	deliveries, err := h.uc.TriggerEvent(r.Context(), in.EventType, in.Payload)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{
		"event_type": in.EventType,
		"deliveries": deliveries,
	})
}

func (h *Handler) listDeliveries(w http.ResponseWriter, r *http.Request) {
	list, err := h.uc.ListDeliveries(r.Context())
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
