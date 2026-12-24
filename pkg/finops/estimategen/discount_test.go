package main

import (
	"strings"
	"testing"

	estimatemodelv1 "github.com/plantonhq/planton/finops/catalogkindcostestimatemodel/v1"
	pricebookv1 "github.com/plantonhq/planton/finops/pricebook/v1"
	"github.com/plantonhq/planton/pkg/finops/pricebook"
)

// discountBook prices one discounted vCPU-hour and one undiscounted disk,
// with a whole-month discount of a fifth.
func discountBook(t *testing.T) *pricebook.Book {
	t.Helper()
	price := func(name, unit, value, discount string) *pricebookv1.PriceBookEntry {
		return &pricebookv1.PriceBookEntry{
			Name: name, ServiceName: "Compute Engine", PricingUnit: unit, Currency: "USD", AutomaticDiscount: discount,
			Prices: []*pricebookv1.RegionalPrice{{Region: "us-central1", ListUnitPrice: value, PriceSource: "https://example.com/prices", RetrievedOn: "2026-12-24"}},
		}
	}
	book, err := pricebook.NewBook(&pricebookv1.PriceBookSpec{
		AutomaticDiscounts: []*pricebookv1.AutomaticDiscount{{
			Id: "sustained", Name: "Google's sustained-use discount", Period: "calendar month",
			Steps: []*pricebookv1.AutomaticDiscountStep{
				{FromShare: "0", PriceMultiplier: "1"}, {FromShare: "0.25", PriceMultiplier: "0.8667"},
				{FromShare: "0.5", PriceMultiplier: "0.7333"}, {FromShare: "0.75", PriceMultiplier: "0.6"},
			},
			PriceSource: "https://example.com/discount", RetrievedOn: "2026-12-24",
		}},
		Entries: []*pricebookv1.PriceBookEntry{
			price("core", "vCPU-hours", "0.03", "sustained"),
			price("disk", "GiB-months", "0.1", ""),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return book
}

func pricedPreset(lines ...*estimatemodelv1.QuantityLine) *estimatemodelv1.PresetEstimateModel {
	return &estimatemodelv1.PresetEstimateModel{Preset: "p", RegionAssumption: "us-central1", Currency: "USD", QuantityLines: lines}
}

func TestADiscountedPriceIsTakenOffItsLineAndTheTotals(t *testing.T) {
	summary := &Summary{}
	preset := pricedPreset(
		&estimatemodelv1.QuantityLine{SkuMeter: "vCPU", Price: "core", PricingQuantity: "730", AtMostQuantity: "2190"},
		&estimatemodelv1.QuantityLine{SkuMeter: "disk", Price: "disk", PricingQuantity: "100"},
	)
	lines, totals, ok := priceLines(summary, "k", preset, discountBook(t), nil, nil, map[string]bool{})
	if !ok || len(summary.Problems) > 0 {
		t.Fatalf("problems: %v", summary.Problems)
	}
	var core *renderedDiscount
	for _, line := range lines {
		if line.skuMeter == "vCPU" {
			core = line.discount
		} else if line.discount != nil {
			t.Errorf("line %q carries a discount its price has none of", line.skuMeter)
		}
	}
	if core == nil || core.rate != "0.2" || core.amount != "4.3800" || core.atMostAmount != "13.1400" {
		t.Fatalf("vCPU discount: %+v, want a fifth of 21.90 now and of 65.70 at most", core)
	}
	if totals.list != "31.9000" || totals.published != "27.5200" || totals.atMost != "75.7000" || totals.atMostPublished != "62.5600" {
		t.Errorf("totals: %+v", totals)
	}
}

func TestACeilingTakesNoDiscount(t *testing.T) {
	summary := &Summary{}
	preset := pricedPreset(&estimatemodelv1.QuantityLine{SkuMeter: "vCPU", Price: "core", PricingQuantity: "0", AtMostQuantity: "2190", PricedAsCeiling: true})
	lines, totals, ok := priceLines(summary, "k", preset, discountBook(t), nil, nil, map[string]bool{})
	if !ok || lines[0].discount != nil || totals.published != "" || totals.atMostPublished != "" {
		t.Errorf("a ceiling was discounted: %+v %+v %v", lines[0].discount, totals, summary.Problems)
	}
}

func TestARateRefusesADiscountedPrice(t *testing.T) {
	summary := &Summary{}
	preset := pricedPreset()
	preset.Rates = []*estimatemodelv1.RateLine{{SkuMeter: "vCPU", Price: "core", Basis: "per vCPU-hour used"}}
	if _, ok := priceRates(summary, "k", preset, discountBook(t), nil, nil, map[string]bool{}); ok || len(summary.Problems) != 1 || !strings.Contains(summary.Problems[0], "automatic discount") {
		t.Errorf("a rate on a discounted price was accepted: %v", summary.Problems)
	}
}
