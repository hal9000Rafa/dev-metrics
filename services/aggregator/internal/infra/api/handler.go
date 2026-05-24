package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/dev-metrics/aggregator/internal/domain"
	"github.com/dev-metrics/aggregator/internal/infra/repository"
)

type QueryRepository interface {
	GetEventsByDeveloper(ctx context.Context, developerID string) ([]domain.ProcessedEvent, error)
	GetSummary(ctx context.Context, developerID string) (*domain.DeveloperSummary, error)
	CheckHealth(ctx context.Context) error
}

type Handler struct {
	repo   QueryRepository
	logger *slog.Logger
}

func NewHandler(repo QueryRepository) *Handler {
	return &Handler{repo: repo, logger: slog.Default()}
}

func NewRouter(h *Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", h.Health)
	mux.HandleFunc("/metrics/", h.MetricsRouter)
	return mux
}

func (h *Handler) MetricsRouter(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/metrics/")
	parts := strings.Split(path, "/")

	if len(parts) == 0 || parts[0] == "" {
		http.Error(w, "developer_id obrigatório", http.StatusBadRequest)
		return
	}

	developerID := parts[0]
	if len(parts) == 2 && parts[1] == "summary" {
		h.GetSummary(w, r, developerID)
		return
	}
	if len(parts) == 1 {
		h.GetEvents(w, r, developerID)
		return
	}
	http.NotFound(w, r)
}

func (h *Handler) GetEvents(w http.ResponseWriter, r *http.Request, developerID string) {
	events, err := h.repo.GetEventsByDeveloper(r.Context(), developerID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "erro interno"})
		return
	}
	writeJSON(w, http.StatusOK, events)
}

func (h *Handler) GetSummary(w http.ResponseWriter, r *http.Request, developerID string) {
	summary, err := h.repo.GetSummary(r.Context(), developerID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "não encontrado"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "erro interno"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"developer_id":            summary.DeveloperID,
		"total_commits":           summary.TotalCommits,
		"total_pull_requests":     summary.TotalPullRequests,
		"avg_review_time_minutes": summary.AvgReviewTime,
		"events_processed":        summary.EventsProcessed,
		"last_activity":           summary.LastActivity,
	})
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	if err := h.repo.CheckHealth(r.Context()); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "degraded"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, code int, body interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(body)
}