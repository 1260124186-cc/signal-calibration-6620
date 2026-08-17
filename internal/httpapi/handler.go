package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/example/signal-calibration/internal/domain"
	"github.com/example/signal-calibration/internal/service"
)

type Handler struct {
	service *service.Service
}

func NewHandler(service *service.Service) http.Handler {
	handler := &Handler{service: service}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/evaluations", handler.evaluate)
	mux.HandleFunc("GET /healthz", handler.health)
	return mux
}

type readingRequest struct {
	ID     string   `json:"id"`
	Channel string   `json:"channel"`
	Value  float64  `json:"value"`
	Labels []string `json:"labels"`
}

func (h *Handler) evaluate(writer http.ResponseWriter, request *http.Request) {
	defer request.Body.Close()
	var payload readingRequest
	if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	result, err := h.service.Evaluate(request.Context(), domain.Reading{
		ID:         payload.ID,
		Channel:    payload.Channel,
		Value:      payload.Value,
		Labels:     payload.Labels,
		CapturedAt: time.Now().UTC(),
	})
	if err != nil {
		writeJSON(writer, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(writer, http.StatusOK, result)
}

func (h *Handler) health(writer http.ResponseWriter, _ *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}
