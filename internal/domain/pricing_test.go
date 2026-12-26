package domain

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestCalculateAppliesRulesAndMinimumPrice(t *testing.T) {
	p := Product{BasePrice: decimal.NewFromInt(100), MinPrice: decimal.NewFromInt(85), StockQuantity: 5}
	threshold := decimal.NewFromInt(10)
	price, applied, err := Calculate(p, []Rule{{Name: "stock", Type: StockPressure, Priority: 1, Percentage: decimal.NewFromInt(5), Threshold: &threshold, Active: true}, {Name: "sale", Type: CampaignDiscount, Priority: 2, Percentage: decimal.NewFromInt(30), Active: true}})
	if err != nil || !price.Equal(decimal.NewFromInt(85)) || len(applied) != 2 {
		t.Fatalf("price=%v applied=%v err=%v", price, applied, err)
	}
}

func BenchmarkCalculate(b *testing.B) {
	threshold := decimal.NewFromInt(10)
	p := Product{BasePrice: decimal.NewFromInt(100), MinPrice: decimal.NewFromInt(80), StockQuantity: 5}
	rules := []Rule{{Name: "stock", Type: StockPressure, Percentage: decimal.NewFromInt(5), Threshold: &threshold, Active: true}, {Name: "sale", Type: CampaignDiscount, Percentage: decimal.NewFromInt(7), Active: true}}
	b.ReportAllocs()
	for b.Loop() {
		if _, _, err := Calculate(p, rules); err != nil {
			b.Fatal(err)
		}
	}
}

func TestPriceCases(t *testing.T) {
	cap := decimal.NewFromInt(90)
	for _, tc := range []struct {
		name string
		rule Rule
		want string
	}{
		{"cap", Rule{Type: CompetitorCap, Active: true, Percentage: decimal.NewFromInt(2)}, "91.8"},
		{"inactive", Rule{Type: CampaignDiscount, Percentage: decimal.NewFromInt(20)}, "100"},
		{"floor", Rule{Type: CampaignDiscount, Active: true, Percentage: decimal.NewFromInt(100)}, "70"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			price, _, err := Calculate(Product{BasePrice: decimal.NewFromInt(100), MinPrice: decimal.NewFromInt(70), CompetitorPrice: &cap}, []Rule{tc.rule})
			if err != nil || price.String() != tc.want {
				t.Fatalf("got %s, %v", price, err)
			}
		})
	}
}
