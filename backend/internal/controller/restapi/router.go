// Package restapi serves the calendar over HTTP with JSON bodies.
package restapi

import (
	"net/http"

	"github.com/prosite-id/demo-kalender/backend/internal/usecase"
)

// NewRouter maps the routes onto the event use cases.
func NewRouter(events usecase.Event) http.Handler {
	h := &eventHandler{events: events}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/events", h.create)
	mux.HandleFunc("GET /v1/events", h.listMonth)
	mux.HandleFunc("DELETE /v1/events/{id}", h.remove)
	return mux
}
