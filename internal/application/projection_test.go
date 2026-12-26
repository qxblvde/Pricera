package application

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type fakeProjection struct {
	first, newer bool
	advanced     bool
}

func (f *fakeProjection) WithProjectionTx(_ context.Context, fn func(ProjectionTx) error) error {
	return fn(f)
}
func (f *fakeProjection) RecordOnce(context.Context, string) (bool, error) { return f.first, nil }
func (f *fakeProjection) Advance(context.Context, string, decimal.Decimal, int64) (bool, error) {
	f.advanced = true
	return f.newer, nil
}
func TestProjection(t *testing.T) {
	rev := int64(2)
	for _, tc := range []struct {
		outcome      string
		first, newer bool
		revision     *int64
		advance      bool
	}{
		{"duplicate", false, false, &rev, false}, {"legacy", true, false, nil, false}, {"stale", true, false, &rev, true}, {"applied", true, true, &rev, true},
	} {
		f := &fakeProjection{first: tc.first, newer: tc.newer}
		outcome, err := (Projector{Store: f}).Apply(t.Context(), ProjectionUpdate{EventID: uuid.NewString(), ProductID: uuid.NewString(), NewPrice: decimal.NewFromInt(50), Revision: tc.revision})
		if err != nil || outcome != tc.outcome || f.advanced != tc.advance {
			t.Fatal(tc.outcome, outcome, err)
		}
	}
}
