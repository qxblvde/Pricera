package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/qxblvde/Pricera/internal/application"
)

type batchItem struct {
	ID    string
	Error string `json:",omitempty"`
}

func respond(w http.ResponseWriter, status int, value any, err error) {
	if errors.Is(err, application.ErrInvalid) {
		writeError(w, 400, "invalid request")
		return
	}
	if errors.Is(err, application.ErrNotFound) {
		writeError(w, 404, "not found")
		return
	}
	if err != nil {
		writeError(w, 500, "operation failed")
		return
	}
	if status == 204 {
		w.WriteHeader(status)
		return
	}
	writeJSON(w, status, value)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]any{"error": map[string]any{"code": http.StatusText(status), "message": message}})
}
