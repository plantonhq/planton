package costestimator

import (
	"strings"
	"testing"

	awseksnodegroupv1alpha1 "github.com/plantonhq/planton/catalog/aws/awseksnodegroup/v1alpha1"
	derivationv1 "github.com/plantonhq/planton/finops/catalogkindcostderivation/v1"
	estimatemodelv1 "github.com/plantonhq/planton/finops/catalogkindcostestimatemodel/v1"
	pricebookv1 "github.com/plantonhq/planton/finops/pricebook/v1"
	"github.com/plantonhq/planton/pkg/finops/pricebook"
)

// nodeSpec is the shape every maximum builds on: nodes that bill from the
// floor and can reach max_size, a volume per node, and a pooled volume
// that cannot grow. Both volume rules resolve to one price and merge.
func nodeSpec(hours *derivationv1.LineRule) *derivationv1.CatalogKindCostDerivationSpec {
	volume := &derivationv1.LineRule_PriceSlug{PriceSlug: "disk"}
	return &derivationv1.CatalogKindCostDerivationSpec{
		Currency:      "USD",
		HoursPerMonth: 730,
		Region:        &derivationv1.RegionBinding{FromField: "region", Assumption: "us-east-1"},
		Lines: []*derivationv1.LineRule{
			hours,
			{
				SkuMeter: "volumes", Price: volume, Basis: "floor nodes",
				Quantity:       []*derivationv1.QuantityFactor{fieldFactor("scaling.min_size", "")},
				AtMostQuantity: []*derivationv1.QuantityFactor{fieldFactor("scaling.max_size", "")},
				AtMostBasis:    "ceiling nodes",
			},
			{
				SkuMeter: "volumes", Price: volume, Basis: "pooled nodes",
				Quantity: []*derivationv1.QuantityFactor{fieldFactor("warm_pool_config.min_size", "")},
			},
		},
	}
}

func nodeHours(withFloor bool) *derivationv1.LineRule {
	rule := &derivationv1.LineRule{
		SkuMeter: "hours", Basis: "floor hours",
		Price: &derivationv1.LineRule_PriceLookup{PriceLookup: &derivationv1.PriceLookup{
			ServiceName: "EC2", PricingUnit: "hours",
			Attributes: []*derivationv1.AttributeBinding{{
				Key: "instance_type", Value: &derivationv1.AttributeBinding_FromField{FromField: "instance_types"},
			}},
		}},
		AtMostQuantity: []*derivationv1.QuantityFactor{fieldFactor("scaling.max_size", ""), hoursFactor()},
		AtMostBasis:    "ceiling hours",
	}
	if withFloor {
		rule.Quantity = []*derivationv1.QuantityFactor{fieldFactor("scaling.min_size", ""), hoursFactor()}
	}
	return rule
}

func nodeGroup(min, max int32, types ...string) *awseksnodegroupv1alpha1.AwsEksNodeGroup {
	return &awseksnodegroupv1alpha1.AwsEksNodeGroup{Spec: &awseksnodegroupv1alpha1.AwsEksNodeGroupSpec{
		Region:        "us-east-1",
		InstanceTypes: types,
		Scaling:       &awseksnodegroupv1alpha1.AwsEksNodeGroupScalingConfig{MinSize: min, MaxSize: max},
	}}
}

func nodeEntries(extra ...*pricebookv1.PriceBookEntry) *pricebook.Book {
	priced := func(name, unitPrice string) *pricebookv1.PriceBookEntry {
		entry := usdEntry(name, "EC2", "hours", "us-east-1")
		entry.Prices[0].ListUnitPrice = unitPrice
		entry.Attributes = map[string]string{"instance_type": name}
		return entry
	}
	return entriesBySlug(append(extra, priced("cheap", "0.09"), priced("dear", "0.10"), usdEntry("disk", "EBS", "GB-months", "us-east-1"))...)
}

func mustEvaluate(t *testing.T, manifest *awseksnodegroupv1alpha1.AwsEksNodeGroup, spec *derivationv1.CatalogKindCostDerivationSpec) *estimatemodelv1.PresetEstimateModel {
	t.Helper()
	preset, refusal, err := Evaluate(manifest, spec, nodeEntries(), nil)
	if err != nil || refusal != nil {
		t.Fatalf("Evaluate: err=%v refusal=%+v", err, refusal)
	}
	return preset
}

func TestAtMostMergesGrowingAndFixedRules(t *testing.T) {
	manifest := nodeGroup(2, 5, "cheap")
	manifest.Spec.WarmPoolConfig = &awseksnodegroupv1alpha1.AwsEksNodeGroupWarmPoolConfig{MinSize: 3}
	lines := mustEvaluate(t, manifest, nodeSpec(nodeHours(true))).GetQuantityLines()
	if len(lines) != 2 {
		t.Fatalf("lines: got %d, want 2 (both volume rules share one price)", len(lines))
	}
	if lines[0].GetPricingQuantity() != "1460" || lines[0].GetAtMostQuantity() != "3650" {
		t.Errorf("hours: got %q now, %q at most", lines[0].GetPricingQuantity(), lines[0].GetAtMostQuantity())
	}
	if lines[1].GetPricingQuantity() != "5" || lines[1].GetAtMostQuantity() != "8" {
		t.Errorf("volumes: got %q now, %q at most, want 5 and 8 -- the fixed rule bills at the ceiling too",
			lines[1].GetPricingQuantity(), lines[1].GetAtMostQuantity())
	}
	if lines[1].GetAtMostBasis() != "ceiling nodes; pooled nodes" {
		t.Errorf("at_most_basis: got %q", lines[1].GetAtMostBasis())
	}
}

func TestAtMostIsAbsentWhenNothingCanGrow(t *testing.T) {
	// An unset ceiling reads 0 and must never state a maximum below now.
	for _, max := range []int32{0, 2} {
		for _, line := range mustEvaluate(t, nodeGroup(2, max, "cheap"), nodeSpec(nodeHours(true))).GetQuantityLines() {
			if line.GetAtMostQuantity() != "" || line.GetAtMostBasis() != "" {
				t.Errorf("max_size %d: line %q states a maximum of %q", max, line.GetSkuMeter(), line.GetAtMostQuantity())
			}
		}
	}
}

func TestSpotAndScaleToZeroStateOnlyAMaximum(t *testing.T) {
	for name, withFloor := range map[string]bool{"spot (no quantity for now)": false, "scale to zero": true} {
		// Listed cheapest first and last: order must not matter.
		for _, types := range [][]string{{"cheap", "dear"}, {"dear", "cheap"}} {
			lines := mustEvaluate(t, nodeGroup(0, 10, types...), nodeSpec(nodeHours(withFloor))).GetQuantityLines()
			if len(lines) != 2 {
				t.Fatalf("%s: lines: got %d, want 2", name, len(lines))
			}
			if lines[0].GetPricingQuantity() != "0" || lines[0].GetAtMostQuantity() != "7300" {
				t.Errorf("%s: got %q now, %q at most", name, lines[0].GetPricingQuantity(), lines[0].GetAtMostQuantity())
			}
			if lines[0].GetPrice() != "dear" {
				t.Errorf("%s: priced at %q, want the dearest listed type", name, lines[0].GetPrice())
			}
		}
	}
}

func TestAnUnpricedMaximumKeepsTheFigureForNow(t *testing.T) {
	preset := mustEvaluate(t, nodeGroup(2, 10, "cheap", "unpinned"), nodeSpec(nodeHours(false)))
	lines := preset.GetQuantityLines()
	if len(lines) != 1 || lines[0].GetSkuMeter() != "volumes" || lines[0].GetPricingQuantity() != "2" {
		t.Fatalf("want the volumes line alone at 2, got %v", lines)
	}
	if lines[0].GetAtMostQuantity() != "" {
		t.Error("a partial maximum was stated: it reads as a ceiling and leaves the machines out")
	}
	if !strings.Contains(preset.GetAtMostUnknownReason(), "unpinned") {
		t.Errorf("reason %q does not name the type without a price", preset.GetAtMostUnknownReason())
	}
}

func TestAtMostRefusalKeepsTheFigureForNow(t *testing.T) {
	spec := nodeSpec(nodeHours(true))
	spec.AtMostRefusals = []*derivationv1.RefusalRule{{
		When:   []*derivationv1.Condition{condition("warm_pool_config.pool_state", derivationv1.Condition_equals, "RUNNING")},
		Reason: "pooled nodes bill in full",
	}}
	manifest := nodeGroup(2, 5, "cheap")
	manifest.Spec.WarmPoolConfig = &awseksnodegroupv1alpha1.AwsEksNodeGroupWarmPoolConfig{PoolState: "RUNNING"}
	preset := mustEvaluate(t, manifest, spec)
	if preset.GetAtMostUnknownReason() != "pooled nodes bill in full" || len(preset.GetQuantityLines()) != 2 {
		t.Fatalf("got reason %q with %d lines", preset.GetAtMostUnknownReason(), len(preset.GetQuantityLines()))
	}
	for _, line := range preset.GetQuantityLines() {
		if line.GetAtMostQuantity() != "" {
			t.Errorf("line %q states a maximum although it is unknown", line.GetSkuMeter())
		}
	}
}

func TestSeveralTypesStillRefuseAFigureForNow(t *testing.T) {
	_, refusal, err := Evaluate(nodeGroup(2, 5, "cheap", "dear"), nodeSpec(nodeHours(true)), nodeEntries(), nil)
	if err != nil || refusal == nil {
		t.Fatalf("want a refusal: which type bills now is indeterminate (err=%v)", err)
	}
}

func TestARateNeverRefusesTheEstimate(t *testing.T) {
	spec := nodeSpec(nodeHours(true))
	spec.Rates = []*derivationv1.RateRule{{
		SkuMeter: "traffic", Basis: "every GB",
		Price: &derivationv1.RateRule_PriceSlug{PriceSlug: "per-gb"},
	}}
	entries := nodeEntries(usdEntry("per-gb", "VPC", "GB", "us-east-1"))
	preset, _, err := Evaluate(nodeGroup(1, 1, "cheap"), spec, entries, nil)
	if err != nil || len(preset.GetRates()) != 1 || preset.GetRates()[0].GetPrice() != "per-gb" {
		t.Fatalf("rates: %v err=%v", preset.GetRates(), err)
	}
	entries.Entry("per-gb").Prices[0].Region = "eu-west-1"
	preset, refusal, err := Evaluate(nodeGroup(1, 1, "cheap"), spec, entries, nil)
	if err != nil || refusal != nil {
		t.Fatalf("a rate without a price refused the estimate: err=%v refusal=%+v", err, refusal)
	}
	rate := preset.GetRates()[0]
	if rate.GetPrice() != "" || !strings.Contains(rate.GetUnpricedReason(), "eu-west-1") {
		t.Errorf("want a reason naming the region that is priced, got price %q reason %q", rate.GetPrice(), rate.GetUnpricedReason())
	}
	if len(preset.GetQuantityLines()) != 2 {
		t.Errorf("the rate leaked into the lines: %v", preset.GetQuantityLines())
	}
}

func TestAnEntryPricesEveryRegionItCarries(t *testing.T) {
	entries := nodeEntries()
	entries.Entry("disk").Prices = append(entries.Entry("disk").Prices, &pricebookv1.RegionalPrice{Region: "eu-west-1", ListUnitPrice: "2"})
	spec := nodeSpec(nodeHours(true))
	spec.Lines = spec.Lines[1:]
	for region, priced := range map[string]bool{"us-east-1": true, "eu-west-1": true, "ap-south-1": false} {
		manifest := nodeGroup(1, 1)
		manifest.Spec.Region = region
		_, refusal, err := Evaluate(manifest, spec, entries, nil)
		if err != nil || (refusal == nil) != priced {
			t.Errorf("%s: err=%v refusal=%+v, want priced=%v", region, err, refusal, priced)
		}
	}
}

// Machines at a market price may be running now, so an estimate without a
// figure for them must say so, once, whatever keeps their maximum from being
// known. A group that can never start one leaves nothing out.
func TestWhatNowLeavesOutIsSaidOnce(t *testing.T) {
	const spot = "its Spot machines"
	hours := nodeHours(false)
	hours.LeftOutNow = spot
	disks := &derivationv1.LineRule{
		SkuMeter: "hours", Price: slugPrice("disk"), Basis: "a second Spot charge", LeftOutNow: spot,
		AtMostQuantity: []*derivationv1.QuantityFactor{fieldFactor("scaling.max_size", "")}, AtMostBasis: "ceiling",
	}
	spec := nodeSpec(hours)
	spec.Lines = append(spec.Lines, disks)

	for name, c := range map[string]struct {
		group *awseksnodegroupv1alpha1.AwsEksNodeGroup
		want  string
	}{
		"a known maximum":           {nodeGroup(1, 3, "cheap"), spot},
		"a machine without a price": {nodeGroup(1, 3, "unlisted"), spot},
		"nothing that can start":    {nodeGroup(1, 0, "cheap"), ""},
	} {
		preset, refusal, err := Evaluate(c.group, spec, nodeEntries(), nil)
		if err != nil || refusal != nil {
			t.Fatalf("%s: err=%v refusal=%+v", name, err, refusal)
		}
		if got := strings.Join(preset.GetLeftOutNow(), "|"); got != c.want {
			t.Errorf("%s: left out %q, want %q", name, got, c.want)
		}
	}
}

// A rule whose usage has no figure now prices only the ceiling it never
// exceeds; that ceiling takes no automatic discount, so its line is marked
// and never merges with a line billing the same price.
func TestALeftOutRuleIsPricedAsACeiling(t *testing.T) {
	spot := nodeHours(false)
	spot.LeftOutNow = "its Spot machines"
	billed := nodeHours(true)
	billed.SkuMeter = "hours"
	spec := nodeSpec(spot)
	spec.Lines = append(spec.Lines, billed)
	lines := mustEvaluate(t, nodeGroup(2, 10, "cheap"), spec).GetQuantityLines()
	var ceilings, priced int
	for _, line := range lines {
		if line.GetSkuMeter() != "hours" {
			if line.GetPricedAsCeiling() {
				t.Errorf("line %q is marked a ceiling", line.GetSkuMeter())
			}
			continue
		}
		if line.GetPricedAsCeiling() {
			ceilings++
		} else {
			priced++
		}
	}
	if ceilings != 1 || priced != 1 {
		t.Errorf("hours lines: %d ceilings and %d priced, want one of each kept apart", ceilings, priced)
	}
}
