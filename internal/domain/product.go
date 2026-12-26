package domain

import (
	"strings"

	"github.com/shopspring/decimal"
)

type Product struct {
	Revision                          int64
	ID, SKU, Name                     string
	BasePrice, CurrentPrice, MinPrice decimal.Decimal
	StockQuantity                     int
	CompetitorPrice                   *decimal.Decimal
	Version                           string
}

func (p Product) Valid() bool {
	return strings.TrimSpace(p.SKU) != "" && len(p.SKU) <= 64 && len(p.Name) > 0 && len(p.Name) <= 256 &&
		ValidMoney(p.BasePrice) && ValidMoney(p.MinPrice) && !p.MinPrice.GreaterThan(p.BasePrice) &&
		p.StockQuantity >= 0 && p.StockQuantity <= 2147483647 && (p.CompetitorPrice == nil || ValidMoney(*p.CompetitorPrice))
}

func ValidMoney(v decimal.Decimal) bool {
	return v.Exponent() >= -2 && v.Exponent() <= 15 && v.IsPositive() && v.LessThan(decimal.NewFromInt(10000000000000000))
}
