package application

import (
	"context"

	"github.com/google/uuid"
	"github.com/qxblvde/Pricera/internal/domain"
	"github.com/shopspring/decimal"
)

// ProjectionUpdate keeps revision optional for events preceding migration 003.
type ProjectionUpdate struct {
	EventID, ProductID string
	Revision           *int64
	NewPrice           decimal.Decimal
}

type EventHandler interface {
	Apply(context.Context, ProjectionUpdate) (string, error)
}

type ProjectionStore interface {
	WithProjectionTx(context.Context, func(ProjectionTx) error) error
}

type ProjectionTx interface {
	RecordOnce(context.Context, string) (bool, error)
	Advance(context.Context, string, decimal.Decimal, int64) (bool, error)
}

type Projector struct{ Store ProjectionStore }

func (p Projector) Apply(ctx context.Context, e ProjectionUpdate) (string, error) {
	if uuid.Validate(e.EventID) != nil || uuid.Validate(e.ProductID) != nil || !domain.ValidMoney(e.NewPrice) || (e.Revision != nil && *e.Revision < 1) {
		return "invalid", nil
	}
	outcome := "duplicate"
	err := p.Store.WithProjectionTx(ctx, func(tx ProjectionTx) error {
		first, err := tx.RecordOnce(ctx, e.EventID)
		if err != nil || !first {
			return err
		}
		if e.Revision == nil {
			outcome = "legacy"
			return nil
		}
		applied, err := tx.Advance(ctx, e.ProductID, e.NewPrice, *e.Revision)
		if err != nil {
			return err
		}
		outcome = "stale"
		if applied {
			outcome = "applied"
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return outcome, nil
}
