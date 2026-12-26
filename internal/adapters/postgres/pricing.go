package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/qxblvde/Pricera/internal/adapters/events"
	"github.com/qxblvde/Pricera/internal/application"
	"github.com/qxblvde/Pricera/internal/domain"
)

type priceTx struct{ tx pgx.Tx }

func (s *Repository) WithPriceTx(ctx context.Context, fn func(application.PriceTx) error) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error { return fn(priceTx{tx}) })
}

func (t priceTx) LockProduct(ctx context.Context, id string) (domain.Product, error) {
	return scanProduct(t.tx.QueryRow(ctx, selectProduct+" FOR UPDATE", id))
}

func (t priceTx) Rules(ctx context.Context) ([]domain.Rule, error) { return readRules(ctx, t.tx) }

func (t priceTx) SaveChange(ctx context.Context, p domain.Product, e domain.PriceChanged, reason string) error {
	if _, err := t.tx.Exec(ctx, `UPDATE products SET current_price=$1,version=$2,revision=$3 WHERE id=$4`, p.CurrentPrice, p.Version, p.Revision, p.ID); err != nil {
		return err
	}
	if _, err := t.tx.Exec(ctx, `INSERT INTO price_history(id,product_id,old_price,new_price,reason,changed_at,revision) VALUES($1,$2,$3,$4,$5,$6,$7)`, uuid.New(), p.ID, e.OldPrice, e.NewPrice, reason, e.ChangedAt, e.Revision); err != nil {
		return err
	}
	payload, err := events.Encode(ctx, e)
	if err != nil {
		return err
	}
	_, err = t.tx.Exec(ctx, `INSERT INTO outbox_messages(id,event_type,payload,occurred_at,next_attempt_at) VALUES($1,$2,$3,$4,$4)`, e.EventID, events.Topic, payload, e.ChangedAt)
	return err
}

func (s *Repository) History(ctx context.Context, id string, limit, offset int) ([]application.Change, error) {
	rows, err := s.db.Query(ctx, `SELECT old_price,new_price,reason,changed_at,revision FROM price_history WHERE product_id=$1 ORDER BY revision DESC NULLS LAST,changed_at DESC,id LIMIT $2 OFFSET $3`, id, limit, offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[application.Change])
}
