package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/qxblvde/Pricera/internal/application"
	"github.com/shopspring/decimal"
)

type projectionTx struct{ tx pgx.Tx }

func (r *Repository) WithProjectionTx(ctx context.Context, fn func(application.ProjectionTx) error) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error { return fn(projectionTx{tx}) })
}

func (t projectionTx) RecordOnce(ctx context.Context, id string) (bool, error) {
	tag, err := t.tx.Exec(ctx, "INSERT INTO processed_events(event_id) VALUES($1) ON CONFLICT DO NOTHING", id)
	return tag.RowsAffected() > 0, err
}

func (t projectionTx) Advance(ctx context.Context, id string, price decimal.Decimal, revision int64) (bool, error) {
	tag, err := t.tx.Exec(ctx, `INSERT INTO price_projection(product_id,price,revision) VALUES($1,$2,$3)
 ON CONFLICT(product_id) DO UPDATE SET price=excluded.price,revision=excluded.revision
 WHERE price_projection.revision < excluded.revision`, id, price, revision)
	return tag.RowsAffected() > 0, err
}
