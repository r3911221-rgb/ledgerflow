package httpadapter

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ledgerflow/metering/internal/domain"
	"github.com/ledgerflow/metering/internal/usecase"
)

// Handler wires HTTP routes to metering usecases
type Handler struct {
	uc *usecase.MeteringUsecase
	db *pgxpool.Pool
}

func NewHandler(uc *usecase.MeteringUsecase, db *pgxpool.Pool) *Handler {
	return &Handler{uc: uc, db: db}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("POST /usage/events", h.ingestEvents)
	mux.HandleFunc("GET /usage/events", h.listEvents)
	mux.HandleFunc("GET /usage/summary", h.getSummary)
	return mux
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	if err := h.db.Ping(r.Context()); err != nil {
		http.Error(w, "db down", 503)
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok", "service": "metering"})
}

func (h *Handler) ingestEvents(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Events []domain.UsageEvent `json:"events"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", 400)
		return
	}
	accepted, skipped, err := h.uc.IngestEvents(r.Context(), in.Events)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 201, map[string]int{
		"accepted": accepted,
		"skipped":  skipped,
	})
}

func (h *Handler) listEvents(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	list, err := h.uc.ListEvents(r.Context(), limit, offset)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, 200, list)
}

func (h *Handler) getSummary(w http.ResponseWriter, r *http.Request) {
	accountID := r.URL.Query().Get("account_id")
	metric := r.URL.Query().Get("metric")
	sum, err := h.uc.GetSummary(r.Context(), accountID, metric)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, sum)
}

func writeErr(w http.ResponseWriter, err error) {
	switch {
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
