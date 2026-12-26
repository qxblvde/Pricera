package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/qxblvde/Pricera/internal/domain"
)

var (
	ErrNotFound  = errors.New("not found")
	ErrInvalid   = errors.New("invalid input")
	ErrBatchSize = fmt.Errorf("%w: batch size", ErrInvalid)
)

// Input ports used by the API adapters.
type PriceReader interface {
	Prices(context.Context, []string) ([]Price, error)
}

type Catalog interface {
	Ready(context.Context) error
	CreateProduct(context.Context, domain.Product) (domain.Product, error)
	GetProduct(context.Context, string) (domain.Product, error)
	Recalculate(context.Context, string, string) (domain.Product, error)
	Batch(context.Context, []string) ([]Result, error)
	History(context.Context, string, int, int) ([]Change, error)
	Rules(context.Context) ([]domain.Rule, error)
	SaveRule(context.Context, domain.Rule) (domain.Rule, error)
	DeleteRule(context.Context, string) error
}

// Output ports. A price transaction must keep the product locked until
// the callback and the atomic commit of product, history and event finish.
type Repository interface {
	Ping(context.Context) error
	InsertProduct(context.Context, domain.Product) error
	Product(context.Context, string) (domain.Product, error)
	WithPriceTx(context.Context, func(PriceTx) error) error
	History(context.Context, string, int, int) ([]Change, error)
	Prices(context.Context, []string) ([]Price, error)
	Rules(context.Context) ([]domain.Rule, error)
	InsertRule(context.Context, domain.Rule) error
	UpdateRule(context.Context, domain.Rule) error
	DeleteRule(context.Context, string) error
}

type PriceTx interface {
	LockProduct(context.Context, string) (domain.Product, error)
	Rules(context.Context) ([]domain.Rule, error)
	SaveChange(context.Context, domain.Product, domain.PriceChanged, string) error
}

type Cache interface {
	Get(context.Context, string) (*domain.Product, error)
	Set(context.Context, string, domain.Product) error
}

type PricingObserver interface {
	StartCalculation(context.Context) (context.Context, func())
	PriceChanged()
}
