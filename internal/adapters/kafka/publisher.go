package kafka

import (
	"context"
	"encoding/json"
	"time"

	"github.com/qxblvde/Pricera/internal/adapters/events"
	obs "github.com/qxblvde/Pricera/internal/observability"
	kafkago "github.com/segmentio/kafka-go"
)

type Publisher struct{ writer *kafkago.Writer }

func NewPublisher(brokers []string) *Publisher {
	return &Publisher{writer: &kafkago.Writer{Addr: kafkago.TCP(brokers...), Topic: events.Topic, RequiredAcks: kafkago.RequireAll, Balancer: &kafkago.Hash{}, BatchSize: 1, MaxAttempts: 2, WriteTimeout: 3 * time.Second, AllowAutoTopicCreation: true}}
}

func (p *Publisher) Close() error { return p.writer.Close() }

func (p *Publisher) Publish(ctx context.Context, data []byte) error {
	var e events.Message
	if err := json.Unmarshal(data, &e); err != nil {
		return err
	}
	ctx, span := obs.Tracer.Start(e.Context(ctx), "outbox.publish")
	defer span.End()
	return p.writer.WriteMessages(ctx, kafkago.Message{Key: []byte(e.ProductID), Value: data})
}
