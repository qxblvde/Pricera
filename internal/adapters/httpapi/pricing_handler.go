package httpapi

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/qxblvde/Pricera/internal/application"
)

func (s *Server) recalculate(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !HasWriteAccess(r.Context()) {
		writeError(w, http.StatusForbidden, "write permission required")
		return
	}
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, 400, "invalid product id")
		return
	}
	var req recalculateRequest
	if !decode(w, r, &req) {
		return
	}
	if len(req.Reason) > 500 {
		writeError(w, http.StatusBadRequest, "reason is too long")
		return
	}
	updated, err := s.pricing.Recalculate(r.Context(), id, req.Reason)
	respond(w, 200, updated, err)
}

func (s *Server) batch(w http.ResponseWriter, r *http.Request) {
	if !HasWriteAccess(r.Context()) {
		writeError(w, 403, "write permission required")
		return
	}
	var body batchRequest
	if !decode(w, r, &body) {
		return
	}
	results, err := s.pricing.Batch(r.Context(), body.IDs)
	if errors.Is(err, application.ErrBatchSize) {
		writeError(w, 400, "expected 1..1000 ids")
		return
	}
	if errors.Is(err, application.ErrInvalid) {
		writeError(w, 400, "invalid id")
		return
	}
	if err != nil {
		respond(w, 200, nil, err)
		return
	}
	response := make([]batchItem, len(results))
	for i, r := range results {
		response[i] = batchItem(r)
	}
	writeJSON(w, 200, response)
}
