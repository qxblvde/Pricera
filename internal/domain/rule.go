package domain

import (
	"strings"

	"github.com/shopspring/decimal"
)

type RuleType string

const (
	StockPressure    RuleType = "StockPressure"
	CompetitorCap    RuleType = "CompetitorCap"
	CampaignDiscount RuleType = "CampaignDiscount"
)

type Rule struct {
	ID         string
	Name       string
	Type       RuleType
	Priority   int
	Percentage decimal.Decimal
	Threshold  *decimal.Decimal
	Active     bool
}

func (r Rule) Valid() bool {
	if strings.TrimSpace(r.Name) == "" || len(r.Name) > 256 || r.Priority < 0 || r.Priority > 2147483647 || r.Percentage.Exponent() < -2 || r.Percentage.Exponent() > 3 || r.Percentage.IsNegative() || r.Percentage.GreaterThan(decimal.NewFromInt(100)) {
		return false
	}
	switch r.Type {
	case StockPressure:
		return r.Threshold != nil && r.Threshold.Exponent() >= -2 && r.Threshold.Exponent() <= 9 && r.Threshold.IsInteger() && !r.Threshold.IsNegative() && r.Threshold.LessThanOrEqual(decimal.NewFromInt(2147483647))
	case CompetitorCap, CampaignDiscount:
		return r.Threshold == nil
	}
	return false
}
