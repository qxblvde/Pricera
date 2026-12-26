package outbox

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/qxblvde/Pricera/internal/application"
	obs "github.com/qxblvde/Pricera/internal/observability"
)

func Run(ctx context.Context, dispatch application.Dispatch, logger *slog.Logger) {
	var next time.Time
	for ctx.Err() == nil {
		if time.Now().After(next) {
			if pending, dead, err := dispatch.Counts(ctx); err == nil {
				obs.Pending.Set(float64(pending))
				obs.Dead.Set(float64(dead))
			}
			next = time.Now().Add(5 * time.Second)
		}
		outcome, err := dispatch.Next(ctx)
		if outcome != "" {
			obs.Delivery.WithLabelValues(outcome).Inc()
		}
		if err == nil {
			continue
		}
		if !errors.Is(err, application.ErrNotFound) {
			logger.Error("outbox failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(250 * time.Millisecond):
		}
	}
}
