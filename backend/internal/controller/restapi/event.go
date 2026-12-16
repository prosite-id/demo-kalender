package restapi

import (
	"encoding/json"
	"net/http"

	"github.com/prosite-id/demo-kalender/backend/internal/usecase"
)

// maxBodyBytes caps a request body; an event is a few hundred bytes at most.
const maxBodyBytes = 1 << 16

type eventHandler struct {
	events usecase.Event
}

type createEventRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Date        string `json:"date"`
}

// create answers POST /v1/events.
func (h *eventHandler) create(w http.ResponseWriter, r *http.Request) {
	var in createEventRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "Isi permintaan harus JSON dengan title, description, dan date.")
		return
	}
	e, err := h.events.Create(r.Context(), in.Title, in.Description, in.Date)
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, e)
}

// listMonth answers GET /v1/events?month=YYYY-MM.
func (h *eventHandler) listMonth(w http.ResponseWriter, r *http.Request) {
	month := r.URL.Query().Get("month")
	events, err := h.events.ListMonth(r.Context(), month)
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"month": month, "events": events})
}

// remove answers DELETE /v1/events/{id}.
func (h *eventHandler) remove(w http.ResponseWriter, r *http.Request) {
	if err := h.events.Delete(r.Context(), r.PathValue("id")); err != nil {
		writeFailure(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
