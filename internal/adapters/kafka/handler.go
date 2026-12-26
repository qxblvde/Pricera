package kafka

import (
	"context"
	"encoding/json"

	"github.com/qxblvde/Pricera/internal/adapters/events"
	"github.com/qxblvde/Pricera/internal/application"
	obs "github.com/qxblvde/Pricera/internal/observability"
)

func (c *Consumer) Apply(ctx context.Context, data []byte) error {
	var e events.Message
	result := "invalid"
	if json.Unmarshal(data, &e) == nil {
		ctx, span := obs.Tracer.Start(e.Context(ctx), "projection.apply")
		defer span.End()
		var err error
		result, err = c.handler.Apply(ctx, application.ProjectionUpdate{EventID: e.EventID, ProductID: e.ProductID, Revision: e.Revision, NewPrice: e.NewPrice})
		if err != nil {
			return err
		}
	}
	if result == "invalid" {
		c.logger.Warn("skipping malformed price event")
	}
	obs.Delivery.WithLabelValues(result).Inc()
	return nil
}
