package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

type PriceChanged struct {
	EventID, ProductID, SKU string
	Revision                int64
	OldPrice, NewPrice      decimal.Decimal
	AppliedRules            []string
	ChangedAt               time.Time
}
