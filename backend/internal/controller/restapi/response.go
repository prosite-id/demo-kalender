package restapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/prosite-id/demo-kalender/backend/internal/entity"
)

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("restapi - writeJSON: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// writeFailure maps a use-case error to a status code: rule violations are 400, unknown ids are 404, and anything else
// is a 500 that shows no detail to the client (the detail goes to the log).
func writeFailure(w http.ResponseWriter, err error) {
	var invalid entity.InvalidError
	switch {
	case errors.As(err, &invalid):
		writeError(w, http.StatusBadRequest, invalid.Message)
	case errors.Is(err, entity.ErrNotFound):
		writeError(w, http.StatusNotFound, "Acara tidak ditemukan.")
	default:
		log.Printf("restapi - %v", err)
		writeError(w, http.StatusInternalServerError, "Terjadi kesalahan di server.")
	}
}
