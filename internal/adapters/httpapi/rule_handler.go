package httpapi

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/qxblvde/Pricera/internal/application"
	"github.com/qxblvde/Pricera/internal/domain"
)

func (s *Server) rules(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if r.Method == "GET" {
		rules, err := s.pricing.Rules(ctx)
		respond(w, 200, rules, err)
		return
	}
	if !HasWriteAccess(ctx) {
		writeError(w, 403, "write permission required")
		return
	}
	id := r.PathValue("id")
	if r.Method != "POST" && uuid.Validate(id) != nil {
		writeError(w, 400, "invalid rule id")
		return
	}
	if r.Method == "DELETE" {
		respond(w, 204, nil, s.pricing.DeleteRule(ctx, id))
		return
	}
	var rule domain.Rule
	if !decode(w, r, &rule) {
		return
	}
	if rule.ID != "" && rule.ID != id {
		writeError(w, 400, "invalid rule")
		return
	}
	rule.ID = id
	status := 200
	if id == "" {
		status = 201
	}
	saved, err := s.pricing.SaveRule(ctx, rule)
	if errors.Is(err, application.ErrInvalid) {
		writeError(w, 400, "invalid rule")
		return
	}
	respond(w, status, saved, err)
}
