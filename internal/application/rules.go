package application

import (
	"context"

	"github.com/google/uuid"
	"github.com/qxblvde/Pricera/internal/domain"
)

func (s *Service) Rules(ctx context.Context) ([]domain.Rule, error) { return s.repo.Rules(ctx) }

func (s *Service) SaveRule(ctx context.Context, r domain.Rule) (domain.Rule, error) {
	if !r.Valid() {
		return domain.Rule{}, ErrInvalid
	}
	if r.ID == "" {
		r.ID = uuid.NewString()
		return r, s.repo.InsertRule(ctx, r)
	}
	if uuid.Validate(r.ID) != nil {
		return domain.Rule{}, ErrInvalid
	}
	return r, s.repo.UpdateRule(ctx, r)
}

func (s *Service) DeleteRule(ctx context.Context, id string) error {
	if uuid.Validate(id) != nil {
		return ErrInvalid
	}
	return s.repo.DeleteRule(ctx, id)
}
