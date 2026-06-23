package handler

import (
	"net/http"
)

type HealthHandler struct {
	ready func(*http.Request) error
}

func NewHealthHandler(readyCheck func(*http.Request) error) *HealthHandler {
	return &HealthHandler{ready: readyCheck}
}

func (h *HealthHandler) Health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	if h.ready != nil {
		if err := h.ready(r); err != nil {
			writeError(w, http.StatusServiceUnavailable, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}
