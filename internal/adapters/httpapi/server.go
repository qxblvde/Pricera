package httpapi

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/qxblvde/Pricera/internal/adapters/auth"
	"github.com/qxblvde/Pricera/internal/application"
)

type Server struct {
	pricing application.Catalog
	auth    *auth.Auth

	mux      *http.ServeMux
	requests *prometheus.CounterVec
	latency  *prometheus.HistogramVec
}

func NewServer(pricing application.Catalog, auth *auth.Auth) http.Handler {
	requests := prometheus.NewCounterVec(prometheus.CounterOpts{Name: "pricera_http_requests_total", Help: "HTTP requests handled by Pricera."}, []string{"method", "route", "status"})
	latency := prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "pricera_http_request_duration_seconds", Help: "HTTP request duration."}, []string{"method", "route"})
	registerMetric(requests)
	registerMetric(latency)
	s := &Server{pricing: pricing, auth: auth, mux: http.NewServeMux(), requests: requests, latency: latency}
	s.routes()
	return s.mux
}

func registerMetric(collector prometheus.Collector) {
	if err := prometheus.Register(collector); err != nil {
		if already, ok := err.(prometheus.AlreadyRegisteredError); ok {
			_ = already.ExistingCollector
		}
	}
}
