//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/qxblvde/Pricera/internal/adapters/kafka"
	"github.com/qxblvde/Pricera/internal/adapters/postgres"
	"github.com/qxblvde/Pricera/internal/adapters/redis"
	"github.com/qxblvde/Pricera/internal/application"
	"github.com/qxblvde/Pricera/internal/domain"
	"github.com/qxblvde/Pricera/internal/observability"
	"github.com/shopspring/decimal"
)

func TestPricing(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	db, err := postgres.Open(ctx, "postgres://postgres:test@"+start(t, ctx, "postgres:16-alpine", "5432/tcp")+"/postgres?sslmode=disable")
	check(t, err)
	defer db.Close()
	cache := redis.New("redis://" + start(t, ctx, "redis:7-alpine", "6379/tcp"))
	check(t, postgres.Migrate(ctx, db))
	check(t, postgres.Migrate(ctx, db))
	repo := postgres.New(db)
	s := application.New(repo, cache, observability.Pricing{})
	p := domain.Product{SKU: "A", Name: "apple", BasePrice: decimal.NewFromInt(100), MinPrice: decimal.NewFromInt(60), StockQuantity: 20}
	p, err = s.CreateProduct(ctx, p)
	check(t, err)
	old, err := s.GetProduct(ctx, p.ID)
	check(t, err)
	ids := make([]string, 32)
	for i := range ids {
		ids[i] = p.ID
	}
	results, err := s.Batch(ctx, ids)
	check(t, err)
	for _, r := range results {
		if r.Error != "" {
			t.Fatal(r)
		}
	}
	history, err := s.History(ctx, p.ID, 10, 0)
	check(t, err)
	if len(history) != 1 || history[0].NewPrice.String() != "93" {
		t.Fatal(history)
	}
	check(t, cache.Set(ctx, p.ID, old))
	current, err := cache.Get(ctx, p.ID)
	check(t, err)
	if current.Revision != 1 {
		t.Fatal(current)
	}
	var data []byte
	check(t, db.QueryRow(ctx, "SELECT payload FROM outbox_messages").Scan(&data))
	c := kafka.NewConsumer(nil, application.Projector{Store: repo}, slog.Default())
	check(t, c.Apply(ctx, data))
	check(t, c.Apply(ctx, data))
	fresh := []byte(fmt.Sprintf(`{"eventId":"%s","productId":"%s","revision":2,"newPrice":"85"}`, uuid.NewString(), p.ID))
	check(t, c.Apply(ctx, fresh))
	var stale map[string]any
	check(t, json.Unmarshal(data, &stale))
	stale["eventId"] = uuid.NewString()
	data, err = json.Marshal(stale)
	check(t, err)
	check(t, c.Apply(ctx, data))
	var ok bool
	check(t, db.QueryRow(ctx, "SELECT price=85 AND revision=2 AND (SELECT count(*) FROM processed_events)=3 FROM price_projection WHERE product_id=$1", p.ID).Scan(&ok))
	if !ok {
		t.Fatal("projection regressed or duplicate persisted")
	}
	_, err = db.Exec(ctx, "UPDATE products SET base_price=150; ALTER TABLE outbox_messages ADD CONSTRAINT force_failure CHECK(false) NOT VALID")
	check(t, err)
	if _, err = s.Recalculate(ctx, p.ID, "rollback"); err == nil {
		t.Fatal("expected outbox failure")
	}
	prices, err := s.Prices(ctx, []string{p.ID})
	check(t, err)
	if len(prices) != 1 || prices[0].Revision != 1 || prices[0].Amount.String() != "93" {
		t.Fatal(prices)
	}
}
