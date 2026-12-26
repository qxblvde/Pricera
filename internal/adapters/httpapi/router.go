package httpapi

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func (s *Server) routes() {
	s.mux.HandleFunc("GET /health/live", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, map[string]string{"status": "alive"}) })
	s.mux.HandleFunc("GET /health/ready", s.ready)
	s.mux.Handle("GET /metrics", promhttp.Handler())
	api := http.NewServeMux()
	api.HandleFunc("POST /api/products", s.createProduct)
	api.HandleFunc("POST /api/products/batch", s.batch)
	api.HandleFunc("GET /api/products/{id}", s.getProduct)
	api.HandleFunc("POST /api/products/{id}/recalculate", s.recalculate)
	api.HandleFunc("GET /api/products/{id}/history", s.history)
	for _, pattern := range []string{"GET /api/rules", "POST /api/rules", "PUT /api/rules/{id}", "DELETE /api/rules/{id}"} {
		api.HandleFunc(pattern, s.rules)
	}
	s.mux.Handle("/api/", authenticated(s.auth, s.observeRequests(api)))
}

func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	err := s.pricing.Ready(r.Context())
	if err != nil {
		writeError(w, 503, "database unavailable")
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ready"})
}
