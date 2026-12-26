package application

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/qxblvde/Pricera/internal/domain"
	"github.com/shopspring/decimal"
)

// Only implement the ports involved in a recalculation. A read outside
// the transaction or an unexpected cache lookup fails the test.
type priceFixture struct {
	Repository
	Cache
	product              domain.Product
	event                domain.PriceChanged
	failCommit           bool
	committed            bool
	cacheWrites, changes int
}

func (f *priceFixture) WithPriceTx(_ context.Context, fn func(PriceTx) error) error {
	if err := fn(f); err != nil {
		return err
	}
	if f.failCommit {
		return errors.New("commit failed")
	}
	f.committed = true
	return nil
}
func (f *priceFixture) LockProduct(context.Context, string) (domain.Product, error) {
	return f.product, nil
}
func (f *priceFixture) Rules(context.Context) ([]domain.Rule, error) {
	return []domain.Rule{{Type: domain.CampaignDiscount, Active: true, Name: "sale", Percentage: decimal.NewFromInt(7)}}, nil
}
func (f *priceFixture) SaveChange(_ context.Context, p domain.Product, e domain.PriceChanged, reason string) error {
	if e.ProductID != p.ID || e.Revision != p.Revision || !e.NewPrice.Equal(p.CurrentPrice) || reason != "Rules: [sale]" {
		return errors.New("inconsistent change")
	}
	f.event = e
	return nil
}
func (f *priceFixture) Set(_ context.Context, id string, p domain.Product) error {
	if !f.committed || p.ID != id {
		panic("cache write before commit or wrong key")
	}
	f.cacheWrites++
	return errors.New("cache offline")
}
func (f *priceFixture) StartCalculation(ctx context.Context) (context.Context, func()) {
	return ctx, func() {}
}
func (f *priceFixture) PriceChanged() { f.changes++ }

func TestRecalculate(t *testing.T) {
	for _, tc := range []struct {
		name    string
		current int64
		fail    bool
		writes  int
	}{
		{"change despite cache failure", 100, false, 1},
		{"unchanged", 93, false, 0},
		{"failed commit", 100, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &priceFixture{failCommit: tc.fail, product: domain.Product{ID: uuid.NewString(), BasePrice: decimal.NewFromInt(100), CurrentPrice: decimal.NewFromInt(tc.current), MinPrice: decimal.NewFromInt(50), Revision: 3}}
			product, err := New(f, f, f).Recalculate(t.Context(), f.product.ID, "")
			if (err != nil) != tc.fail || f.changes != tc.writes || f.cacheWrites != tc.writes {
				t.Fatalf("err=%v changes=%d writes=%d", err, f.changes, f.cacheWrites)
			}
			if !tc.fail && (product.Revision != 3+int64(tc.writes) || product.CurrentPrice.String() != "93") {
				t.Fatal(product)
			}
			if tc.current == 93 && f.event.EventID != "" {
				t.Fatal("unexpected event")
			}
			if tc.writes == 1 && (uuid.Validate(f.event.EventID) != nil || f.event.OldPrice.String() != "100") {
				t.Fatal(f.event)
			}
		})
	}
}
