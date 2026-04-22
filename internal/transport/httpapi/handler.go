package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"kafka-event-bus/internal/domain"
)

type Handler struct {
	publisher Publisher
}

func NewHandler(p Publisher) *Handler {
	return &Handler{publisher: p}
}

func (h *Handler) PublishEvent(w http.ResponseWriter, r *http.Request) {
	var req PublishRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err := dec.Decode(&req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	e := domain.Event{
		ID:         req.ID,
		Type:       req.Type,
		Source:     req.Source,
		Key:        req.Key,
		Payload:    req.Payload,
		OccurredAt: req.OccurredAt,
	}
	if e.OccurredAt.IsZero() {
		e.OccurredAt = time.Now().UTC()
	}
	if err := h.publisher.Publish(r.Context(), e); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusAccepted, PublishResponse{Status: "accepted", ID: e.ID})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
