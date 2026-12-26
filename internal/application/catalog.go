package application

import (
	"context"

	"github.com/google/uuid"
	"github.com/qxblvde/Pricera/internal/domain"
)

type Service struct {
	repo       Repository
	cache      Cache
	observer   PricingObserver
	batchSlots chan struct{}
}

func New(repo Repository, cache Cache, observer PricingObserver) *Service {
	return &Service{repo: repo, cache: cache, observer: observer, batchSlots: make(chan struct{}, 12)}
}

func (s *Service) Ready(ctx context.Context) error { return s.repo.Ping(ctx) }

func (s *Service) CreateProduct(ctx context.Context, p domain.Product) (domain.Product, error) {
	if !p.Valid() {
		return domain.Product{}, ErrInvalid
	}
	p.ID, p.Version, p.CurrentPrice, p.Revision = uuid.NewString(), uuid.NewString(), p.BasePrice, 0
	return p, s.repo.InsertProduct(ctx, p)
}

func (s *Service) GetProduct(ctx context.Context, id string) (domain.Product, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return domain.Product{}, ErrInvalid
	}
	id = uid.String()
	if p, err := s.cache.Get(ctx, id); err == nil && p != nil {
		return *p, nil
	}
	p, err := s.repo.Product(ctx, id)
	if err == nil {
		_ = s.cache.Set(ctx, id, p)
	}
	return p, err
}
