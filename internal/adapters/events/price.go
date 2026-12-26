// Package events owns the price.changed.v1 wire format shared by the outbox and broker.
package events

import (
	"context"
	"encoding/json"

	"github.com/qxblvde/Pricera/internal/domain"
	"github.com/shopspring/decimal"
	"go.opentelemetry.io/otel/propagation"
)

const Topic = "price.changed.v1"

type Message struct {
	EventID, ProductID, Traceparent string
	Revision                        *int64
	NewPrice                        decimal.Decimal
}

func Encode(ctx context.Context, e domain.PriceChanged) ([]byte, error) {
	carrier := propagation.MapCarrier{}
	propagation.TraceContext{}.Inject(ctx, carrier)
	return json.Marshal(map[string]any{"eventId": e.EventID, "revision": e.Revision, "traceparent": carrier["traceparent"], "productId": e.ProductID, "sku": e.SKU, "oldPrice": e.OldPrice, "newPrice": e.NewPrice, "appliedRules": e.AppliedRules, "changedAtUtc": e.ChangedAt})
}

func (m Message) Context(ctx context.Context) context.Context {
	return propagation.TraceContext{}.Extract(ctx, propagation.MapCarrier{"traceparent": m.Traceparent})
}
