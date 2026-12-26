package observability

import (
	"context"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"go.opentelemetry.io/otel"
)

var Tracer = otel.Tracer("pricera")
var Changes = promauto.NewCounter(prometheus.CounterOpts{Name: "pricera_price_changes_total", Help: "Committed price changes."})
var Delivery = promauto.NewCounterVec(prometheus.CounterOpts{Name: "pricera_delivery_total", Help: "Delivery outcomes."}, []string{"result"})
var Pending = promauto.NewGauge(prometheus.GaugeOpts{Name: "pricera_outbox_pending", Help: "Unpublished events excluding dead letters."})
var Dead = promauto.NewGauge(prometheus.GaugeOpts{Name: "pricera_outbox_dead", Help: "Dead letters."})

type Pricing struct{}

func (Pricing) StartCalculation(ctx context.Context) (context.Context, func()) {
	ctx, span := Tracer.Start(ctx, "pricing.recalculate")
	return ctx, func() { span.End() }
}

func (Pricing) PriceChanged() { Changes.Inc() }
