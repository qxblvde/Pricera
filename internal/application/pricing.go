package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/qxblvde/Pricera/internal/domain"
	"github.com/shopspring/decimal"
)

type Change struct {
	OldPrice, NewPrice decimal.Decimal
	Reason             string
	ChangedAt          time.Time
	Revision           *int64
}

type Price struct {
	ID       string
	Amount   decimal.Decimal
	Revision int64
}

func (s *Service) Recalculate(ctx context.Context, id, reason string) (domain.Product, error) {
	if uuid.Validate(id) != nil || len(reason) > 500 {
		return domain.Product{}, ErrInvalid
	}
	ctx, end := s.observer.StartCalculation(ctx)
	defer end()
	var p domain.Product
	changed := false
	err := s.repo.WithPriceTx(ctx, func(tx PriceTx) error {
		var err error
		p, err = tx.LockProduct(ctx, id)
		if err != nil {
			return err
		}
		rules, err := tx.Rules(ctx)
		if err != nil {
			return err
		}
		price, applied, err := domain.Calculate(p, rules)
		if err != nil {
			return err
		}
		if price.Equal(p.CurrentPrice) {
			return nil
		}
		changed = true
		event := domain.PriceChanged{
			EventID:      uuid.NewString(),
			ProductID:    p.ID,
			SKU:          p.SKU,
			OldPrice:     p.CurrentPrice,
			NewPrice:     price,
			Revision:     p.Revision + 1,
			AppliedRules: applied,
			ChangedAt:    time.Now().UTC(),
		}
		p.CurrentPrice, p.Version, p.Revision = price, uuid.NewString(), event.Revision
		if reason == "" {
			reason = fmt.Sprintf("Rules: %v", applied)
		}
		return tx.SaveChange(ctx, p, event, reason)
	})
	if err != nil {
		return domain.Product{}, err
	}
	if changed {
		s.observer.PriceChanged()
		_ = s.cache.Set(ctx, p.ID, p)
	}
	return p, nil
}

func (s *Service) History(ctx context.Context, id string, limit, offset int) ([]Change, error) {
	if uuid.Validate(id) != nil || limit < 1 || limit > 200 || offset < 0 {
		return nil, ErrInvalid
	}
	return s.repo.History(ctx, id, limit, offset)
}

func (s *Service) Prices(ctx context.Context, ids []string) ([]Price, error) {
	if err := validateIDs(ids); err != nil {
		return nil, err
	}
	return s.repo.Prices(ctx, ids)
}
