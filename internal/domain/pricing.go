package domain

import (
	"errors"
	"sort"

	"github.com/shopspring/decimal"
)

func Calculate(product Product, rules []Rule) (decimal.Decimal, []string, error) {
	if product.MinPrice.IsNegative() || product.MinPrice.IsZero() || product.BasePrice.IsNegative() || product.BasePrice.IsZero() || product.MinPrice.GreaterThan(product.BasePrice) {
		return decimal.Zero, nil, errors.New("invalid product price bounds")
	}
	sort.SliceStable(rules, func(i, j int) bool { return rules[i].Priority < rules[j].Priority })
	price := product.BasePrice
	applied := make([]string, 0)
	percentBase := decimal.NewFromInt(100)
	for _, rule := range rules {
		if !rule.Active {
			continue
		}
		switch rule.Type {
		case StockPressure:
			if rule.Threshold != nil && decimal.NewFromInt(int64(product.StockQuantity)).LessThanOrEqual(*rule.Threshold) {
				price = price.Mul(percentBase.Add(rule.Percentage).Div(percentBase))
				applied = append(applied, rule.Name)
			}
		case CompetitorCap:
			if product.CompetitorPrice != nil {
				ceiling := product.CompetitorPrice.Mul(percentBase.Add(rule.Percentage).Div(percentBase))
				if price.GreaterThan(ceiling) {
					price = ceiling
					applied = append(applied, rule.Name)
				}
			}
		case CampaignDiscount:
			price = price.Mul(percentBase.Sub(rule.Percentage).Div(percentBase))
			applied = append(applied, rule.Name)
		}
	}
	if price.LessThan(product.MinPrice) {
		price = product.MinPrice
	}
	return price.Round(2), applied, nil
}
