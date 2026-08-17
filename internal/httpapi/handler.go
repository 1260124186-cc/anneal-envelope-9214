package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/example/anneal-envelope/internal/domain"
	"github.com/example/anneal-envelope/internal/service"
)

type Handler struct {
	service *service.Service
}

func New(service *service.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", h.health)
	mux.HandleFunc("POST /v1/assessments", h.assess)
	mux.HandleFunc("GET /v1/history", h.history)
	return mux
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) assess(w http.ResponseWriter, r *http.Request) {
	var profile domain.AnnealProfile
	if err := json.NewDecoder(r.Body).Decode(&profile); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}
	assessment, err := h.service.Assess(r.Context(), profile)
	if err != nil {
		status := http.StatusUnprocessableEntity
		if errors.Is(err, domain.ErrUnknownAlloy) {
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, assessment)
}

func (h *Handler) history(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.service.History())
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
