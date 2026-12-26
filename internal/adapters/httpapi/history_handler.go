package httpapi

import (
	"net/http"
	"strconv"

	"github.com/google/uuid"
)

func (s *Server) history(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	q := r.URL.Query()
	limit, offset := 50, 0
	var err error
	if q.Has("limit") {
		limit, err = strconv.Atoi(q.Get("limit"))
	}
	if err == nil && q.Has("offset") {
		offset, err = strconv.Atoi(q.Get("offset"))
	}
	if err != nil || limit < 1 || limit > 200 || offset < 0 || uuid.Validate(id) != nil {
		writeError(w, 400, "invalid history request")
		return
	}
	changes, err := s.pricing.History(r.Context(), id, limit, offset)
	respond(w, 200, changes, err)
}
