package httpapi

import (
	"net/http"
	"time"

	obs "github.com/qxblvde/Pricera/internal/observability"
	"go.opentelemetry.io/otel/propagation"
)

func (s *Server) observeRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ctx := propagation.TraceContext{}.Extract(r.Context(), propagation.HeaderCarrier(r.Header))
		ctx, span := obs.Tracer.Start(ctx, "http.request")
		defer span.End()
		r = r.WithContext(ctx)
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)
		span.SetName(r.Pattern)
		s.requests.WithLabelValues(r.Method, r.Pattern, http.StatusText(recorder.status)).Inc()
		s.latency.WithLabelValues(r.Method, r.Pattern).Observe(time.Since(start).Seconds())
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(body []byte) (int, error) { return r.ResponseWriter.Write(body) }
