package kafka

import (
	"context"
	"log/slog"
	"time"

	"github.com/qxblvde/Pricera/internal/adapters/events"
	"github.com/qxblvde/Pricera/internal/application"
	kafkago "github.com/segmentio/kafka-go"
)

type Consumer struct {
	brokers []string
	handler application.EventHandler
	logger  *slog.Logger
}

func NewConsumer(brokers []string, handler application.EventHandler, logger *slog.Logger) *Consumer {
	return &Consumer{brokers, handler, logger}
}

func (c *Consumer) Run(ctx context.Context) {
	r := kafkago.NewReader(kafkago.ReaderConfig{Brokers: c.brokers, Topic: events.Topic, GroupID: "pricera-audit-v1", MinBytes: 1, MaxBytes: 10e6})
	defer r.Close()
	for ctx.Err() == nil {
		m, err := r.FetchMessage(ctx)
		if err != nil {
			c.retry(ctx, "fetch", err)
			continue
		}
		// Never advance to a higher offset while this message is outstanding.
		for ctx.Err() == nil {
			if err = c.Apply(ctx, m.Value); err != nil {
				c.retry(ctx, "persist", err)
				continue
			}
			break
		}
		for ctx.Err() == nil {
			if err = r.CommitMessages(ctx, m); err != nil {
				c.retry(ctx, "commit", err)
				continue
			}
			break
		}
	}
}

func (c *Consumer) retry(ctx context.Context, step string, err error) {
	if ctx.Err() != nil {
		return
	}
	c.logger.Warn("consumer retry", "step", step, "error", err)
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
	}
}
