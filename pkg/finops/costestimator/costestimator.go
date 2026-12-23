// Package costestimator evaluates a kind's cost derivation against
// one typed manifest. It is the execution engine of the derivation
// standard: conditions select which rules apply to THIS configuration,
// quantity factors multiply out the monthly consumption, and price
// selection resolves each line to exactly one pinned price-book entry --
// or the whole estimate refuses with the reason it cannot know the
// number. It never guesses: an indeterminate rate, an unpriced value, or
// an ambiguous lookup is a refusal, and a partial estimate (some lines
// priced, one silently missing) does not exist as an outcome.
//
// Beside the figure for now it states the most the configuration can cost
// (at_most_quantity on the lines, or the reason no maximum is known) and
// the unit rates of what is billed by use, which no total ever includes.
//
// The result is the same shape an authored estimate model preset carries
// (quantity lines referencing book entries by slug), so the estimate
// generator's join, arithmetic, coherence checks, and emission run
// unchanged on evaluated output -- one home for pricing arithmetic,
// whether the quantities were authored by hand or derived from a
// manifest.
package costestimator

import (
	"fmt"
	"math/big"
	"sort"
	"strconv"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	derivationv1 "github.com/plantonhq/planton/finops/catalogkindcostderivation/v1"
	estimatemodelv1 "github.com/plantonhq/planton/finops/catalogkindcostestimatemodel/v1"
	pricebookv1 "github.com/plantonhq/planton/finops/pricebook/v1"
	"github.com/plantonhq/planton/pkg/finops/pricebook"
	"github.com/plantonhq/planton/pkg/specpath"
)

// Refusal is the honest non-answer: this configuration's committed cost
// cannot be known, and here is why. A refusal is a first-class outcome,
// never an error -- errors mean the derivation itself is malformed.
type Refusal struct {
	Reason string
}

// Evaluate runs a derivation against one manifest and returns exactly one
// of: the evaluated preset-model shape (quantity lines with resolved
// price slugs, configuration-scoped exclusions and notes), a refusal, or
// an error for a malformed derivation (unresolvable path, bad decimal,
// unknown slug -- the conformance gate catches these before CI ever runs
// the engine, so errors here mean the gate was bypassed).
//
// entries is the kind's provider price book keyed by slug (the
// pricebook.Entries shape).
func Evaluate(
	manifest proto.Message,
	spec *derivationv1.CatalogKindCostDerivationSpec,
	entries map[string]*pricebookv1.PriceBookEntry,
) (*estimatemodelv1.PresetEstimateModel, *Refusal, error) {
	specMsg, err := ManifestSpec(manifest)
	if err != nil {
		return nil, nil, err
	}

	for _, refusal := range spec.GetRefusals() {
		holds, err := conditionsHold(specMsg, refusal.GetWhen())
		if err != nil {
			return nil, nil, err
		}
		if holds {
			return nil, &Refusal{Reason: refusal.GetReason()}, nil
		}
	}

	region, err := resolveRegion(specMsg, spec.GetRegion())
	if err != nil {
		return nil, nil, err
	}

	lines, atMostUnknown, refusal, err := evaluateLines(specMsg, spec, entries, region)
	if err != nil || refusal != nil {
		return nil, refusal, err
	}
	rates, err := evaluateRates(specMsg, spec, entries, region)
	if err != nil {
		return nil, nil, err
	}

	exclusions, err := MatchingTexts(specMsg, spec.GetExclusions())
	if err != nil {
		return nil, nil, err
	}
	notes, err := MatchingTexts(specMsg, spec.GetNotes())
	if err != nil {
		return nil, nil, err
	}

	return &estimatemodelv1.PresetEstimateModel{
		RegionAssumption:    region,
		Currency:            spec.GetCurrency(),
		HoursPerMonth:       spec.GetHoursPerMonth(),
		QuantityLines:       lines,
		Exclusions:          exclusions,
		Notes:               strings.Join(notes, " "),
		AtMostUnknownReason: atMostUnknown,
		Rates:               rates,
	}, nil, nil
}

// evaluateLines applies every line rule, merges same-meter-same-price
// lines, and drops the ones that bill nothing now or at the ceiling. One
// line that bills now and cannot be priced refuses the WHOLE estimate: a
// total missing a line it owes is a lie.
//
// A line's maximum never refuses the estimate. When the configuration can
// grow in a way the rules or the book cannot price, the figure for now
// stands, every maximum is withheld, and the second result says why --
// a partial maximum would be read as a ceiling and is not one.
//
// A rule with expand_over evaluates once per element of the named
// repeated message field: applies_when gates the whole rule from the
// spec root, element_applies_when filters elements, and the element is
// the scope for the rule's value-carrying paths -- elements resolving
// to the same meter and price merge by the ordinary rule, so identical
// instances collapse to one line whose quantity is the sum.
func evaluateLines(
	specMsg protoreflect.Message,
	spec *derivationv1.CatalogKindCostDerivationSpec,
	entries map[string]*pricebookv1.PriceBookEntry,
	region string,
) ([]*estimatemodelv1.QuantityLine, string, *Refusal, error) {
	type merged struct {
		line        *estimatemodelv1.QuantityLine
		now         *big.Rat
		atMost      *big.Rat
		bases       []string
		atMostBases []string
	}
	mergedByKey := map[string]*merged{}
	var ordered []*merged

	atMostUnknown := ""
	for _, refusal := range spec.GetAtMostRefusals() {
		holds, err := conditionsHold(specMsg, refusal.GetWhen())
		if err != nil {
			return nil, "", nil, err
		}
		if holds {
			atMostUnknown = refusal.GetReason()
			break
		}
	}

	for _, rule := range spec.GetLines() {
		holds, err := conditionsHold(specMsg, rule.GetAppliesWhen())
		if err != nil {
			return nil, "", nil, err
		}
		if !holds {
			continue
		}

		scopes, err := ruleScopes(specMsg, rule)
		if err != nil {
			return nil, "", nil, err
		}
		for _, scope := range scopes {
			holds, err := conditionsHold(scope, rule.GetElementAppliesWhen())
			if err != nil {
				return nil, "", nil, err
			}
			if !holds {
				continue
			}

			now, atMost, err := evaluateQuantities(scope, spec, rule)
			if err != nil {
				return nil, "", nil, err
			}
			if atMost.Sign() == 0 {
				continue
			}

			// A line that bills nothing now has no committed rate to be
			// indeterminate about: its ceiling takes the dearest price the
			// provider could charge.
			ceilingOnly := now.Sign() == 0
			slug, refusal, err := resolvePrice(scope, priceRefOf(rule), entries, region, spec.GetCurrency(), ceilingOnly)
			if err != nil {
				return nil, "", nil, err
			}
			if refusal != nil {
				if !ceilingOnly {
					return nil, "", refusal, nil
				}
				if atMostUnknown == "" {
					atMostUnknown = refusal.Reason
				}
				continue
			}

			key := rule.GetSkuMeter() + "\x00" + slug
			m, ok := mergedByKey[key]
			if !ok {
				m = &merged{
					line:   &estimatemodelv1.QuantityLine{SkuMeter: rule.GetSkuMeter(), Price: slug},
					now:    new(big.Rat),
					atMost: new(big.Rat),
				}
				mergedByKey[key] = m
				ordered = append(ordered, m)
			}
			m.now.Add(m.now, now)
			m.atMost.Add(m.atMost, atMost)
			m.bases = appendOnce(m.bases, rule.GetBasis())
			// A rule that cannot grow still bills at the ceiling, so its own
			// sentence is part of the maximum's audit trail.
			atMostBasis := rule.GetAtMostBasis()
			if atMostBasis == "" {
				atMostBasis = rule.GetBasis()
			}
			m.atMostBases = appendOnce(m.atMostBases, atMostBasis)
		}
	}

	var lines []*estimatemodelv1.QuantityLine
	for _, m := range ordered {
		if atMostUnknown != "" && m.now.Sign() == 0 {
			continue
		}
		m.line.PricingQuantity = plainDecimal(m.now)
		m.line.QuantityBasis = strings.Join(m.bases, "; ")
		if atMostUnknown == "" && m.atMost.Cmp(m.now) > 0 {
			m.line.AtMostQuantity = plainDecimal(m.atMost)
			m.line.AtMostBasis = strings.Join(m.atMostBases, "; ")
		}
		lines = append(lines, m.line)
	}
	return lines, atMostUnknown, nil, nil
}

// evaluateQuantities returns a rule's quantity now and at its ceiling. The
// ceiling is the larger of the two, so an unset maximum (0) never states a
// maximum below what already bills.
func evaluateQuantities(
	scope protoreflect.Message,
	spec *derivationv1.CatalogKindCostDerivationSpec,
	rule *derivationv1.LineRule,
) (now, atMost *big.Rat, err error) {
	if len(rule.GetQuantity()) == 0 && len(rule.GetAtMostQuantity()) == 0 {
		return nil, nil, fmt.Errorf("line %q has no quantity factors", rule.GetSkuMeter())
	}
	now = new(big.Rat)
	if len(rule.GetQuantity()) > 0 {
		if now, err = evaluateProduct(scope, spec, rule, rule.GetQuantity()); err != nil {
			return nil, nil, err
		}
	}
	atMost = now
	if len(rule.GetAtMostQuantity()) > 0 {
		ceiling, err := evaluateProduct(scope, spec, rule, rule.GetAtMostQuantity())
		if err != nil {
			return nil, nil, err
		}
		if ceiling.Cmp(now) > 0 {
			atMost = ceiling
		}
	}
	return now, atMost, nil
}

// evaluateRates resolves the usage meters this configuration can incur. A
// rate the book cannot price in this region is named without a figure:
// nothing about the total depends on it.
func evaluateRates(
	specMsg protoreflect.Message,
	spec *derivationv1.CatalogKindCostDerivationSpec,
	entries map[string]*pricebookv1.PriceBookEntry,
	region string,
) ([]*estimatemodelv1.RateLine, error) {
	var rates []*estimatemodelv1.RateLine
	for _, rule := range spec.GetRates() {
		holds, err := conditionsHold(specMsg, rule.GetAppliesWhen())
		if err != nil {
			return nil, err
		}
		if !holds {
			continue
		}
		rate := &estimatemodelv1.RateLine{SkuMeter: rule.GetSkuMeter(), Basis: rule.GetBasis()}
		ref := priceRef{meter: rule.GetSkuMeter(), slug: rule.GetPriceSlug(), lookup: rule.GetPriceLookup()}
		slug, refusal, err := resolvePrice(specMsg, ref, entries, region, spec.GetCurrency(), false)
		if err != nil {
			return nil, err
		}
		if refusal != nil {
			rate.UnpricedReason = refusal.Reason
		} else {
			rate.Price = slug
		}
		rates = append(rates, rate)
	}
	return rates, nil
}

// ruleScopes returns the messages a rule evaluates against: the spec
// itself for an ordinary rule, or each element of the expand_over
// repeated message field -- the element becomes the scope every one of
// the rule's paths resolves from, so per-element identity (an
// instance's own class picking its own rate) needs no special path
// syntax. An empty list yields no scopes and the rule emits nothing.
func ruleScopes(specMsg protoreflect.Message, rule *derivationv1.LineRule) ([]protoreflect.Message, error) {
	path := rule.GetExpandOver()
	if path == "" {
		return []protoreflect.Message{specMsg}, nil
	}
	resolved, err := specpath.Resolve(specMsg, path)
	if err != nil {
		return nil, fmt.Errorf("line %q: expand_over: %w", rule.GetSkuMeter(), err)
	}
	if !resolved.Field.IsList() || resolved.Field.IsMap() || resolved.Field.Kind() != protoreflect.MessageKind {
		return nil, fmt.Errorf("line %q: expand_over %q is not a repeated message field",
			rule.GetSkuMeter(), path)
	}
	if !resolved.Value.IsValid() {
		return nil, nil
	}
	list := resolved.Value.List()
	scopes := make([]protoreflect.Message, 0, list.Len())
	for i := 0; i < list.Len(); i++ {
		scopes = append(scopes, list.Get(i).Message())
	}
	return scopes, nil
}

// appendOnce appends a sentence unless it is already there: one rule
// expanding over identical elements would repeat its own basis verbatim,
// and the audit trail needs each sentence once, not once per element.
func appendOnce(values []string, s string) []string {
	for _, v := range values {
		if v == s {
			return values
		}
	}
	return append(values, s)
}

// priceRef is how a rule names its price: by slug, or by a lookup the
// manifest's own values complete.
type priceRef struct {
	meter  string
	slug   string
	lookup *derivationv1.PriceLookup
}

func priceRefOf(rule *derivationv1.LineRule) priceRef {
	return priceRef{meter: rule.GetSkuMeter(), slug: rule.GetPriceSlug(), lookup: rule.GetPriceLookup()}
}

// resolvePrice returns the slug of the one book entry pricing a rule in
// the manifest's region. With dearest set, a lookup binding on a repeated
// field resolves every listed value and the highest price wins; a listed
// value without a price is still a refusal, because the provider may run it.
func resolvePrice(
	specMsg protoreflect.Message,
	ref priceRef,
	entries map[string]*pricebookv1.PriceBookEntry,
	region string,
	currency string,
	dearest bool,
) (string, *Refusal, error) {
	if ref.slug != "" {
		entry, ok := entries[ref.slug]
		if !ok {
			return "", nil, fmt.Errorf("line %q: price_slug %q resolves to no price book entry", ref.meter, ref.slug)
		}
		// A live manifest carries its own region and the rule names only
		// the SKU, so both agreements are checked here. Mirrors the Java
		// evaluator's identical check.
		if entry.GetCurrency() != currency {
			return "", &Refusal{Reason: fmt.Sprintf(
				"the pinned price for %s is in %s but this kind prices in %s -- a number across currencies would be a guess",
				ref.meter, entry.GetCurrency(), currency)}, nil
		}
		if pricebook.PriceIn(entry, region) == nil {
			return "", &Refusal{Reason: fmt.Sprintf(
				"no pinned price for %s in %s -- the price book covers this charge in %s only, and a number priced from another region's rate would be a guess",
				ref.meter, region, strings.Join(pricebook.Regions(entry), ", "))}, nil
		}
		return ref.slug, nil, nil
	}

	if ref.lookup == nil {
		return "", nil, fmt.Errorf("line %q carries neither price_slug nor price_lookup", ref.meter)
	}

	// One identity per combination of listed values; exactly one unless
	// dearest is set.
	wants := []map[string]string{{}}
	for _, binding := range ref.lookup.GetAttributes() {
		values, refusal, err := bindingValues(specMsg, ref.meter, binding, dearest)
		if err != nil || refusal != nil {
			return "", refusal, err
		}
		var expanded []map[string]string
		for _, want := range wants {
			for _, value := range values {
				next := map[string]string{binding.GetKey(): value}
				for k, v := range want {
					next[k] = v
				}
				expanded = append(expanded, next)
			}
		}
		wants = expanded
	}

	picked := ""
	var highest *big.Rat
	for _, want := range wants {
		slug, refusal := lookupEntry(ref, want, entries, region, currency)
		if refusal != nil {
			return "", refusal, nil
		}
		if len(wants) == 1 {
			return slug, nil, nil
		}
		unitPrice, ok := parseDecimal(pricebook.PriceIn(entries[slug], region).GetListUnitPrice())
		if !ok {
			return "", nil, fmt.Errorf("price book entry %q carries no plain decimal price", slug)
		}
		if highest == nil || unitPrice.Cmp(highest) > 0 {
			picked, highest = slug, unitPrice
		}
	}
	return picked, nil, nil
}

// lookupEntry finds the one entry wearing an identity with a price in the
// region. Zero and several are both refusals, never a pick.
func lookupEntry(
	ref priceRef,
	want map[string]string,
	entries map[string]*pricebookv1.PriceBookEntry,
	region string,
	currency string,
) (string, *Refusal) {
	var matches []string
	for slug, entry := range entries {
		if len(entry.GetAttributes()) == 0 ||
			entry.GetServiceName() != ref.lookup.GetServiceName() ||
			entry.GetPricingUnit() != ref.lookup.GetPricingUnit() ||
			entry.GetCurrency() != currency ||
			pricebook.PriceIn(entry, region) == nil ||
			!attributesEqual(entry.GetAttributes(), want) {
			continue
		}
		matches = append(matches, slug)
	}
	switch len(matches) {
	case 1:
		return matches[0], nil
	case 0:
		return "", &Refusal{Reason: fmt.Sprintf(
			"no pinned price for %s (%s, %s in %s, %s) -- the price book does not yet cover this configuration, and a number without a verified price would be a guess",
			ref.meter, ref.lookup.GetServiceName(), describeAttributes(want), region, currency)}
	default:
		return "", &Refusal{Reason: fmt.Sprintf(
			"several pinned prices match %s (%s) -- the lookup is ambiguous and picking one would be a guess",
			ref.meter, describeAttributes(want))}
	}
}

// bindingValues resolves one attribute binding: one value, or every
// distinct value of a repeated field when all is set.
func bindingValues(
	specMsg protoreflect.Message,
	meter string,
	binding *derivationv1.AttributeBinding,
	all bool,
) ([]string, *Refusal, error) {
	if constant := binding.GetConstant(); constant != "" {
		return []string{constant}, nil, nil
	}
	path := binding.GetFromField()
	if path == "" {
		return nil, nil, fmt.Errorf("line %q: attribute %q carries neither constant nor from_field", meter, binding.GetKey())
	}
	resolved, err := specpath.Resolve(specMsg, path)
	if err != nil {
		return nil, nil, fmt.Errorf("line %q: attribute %q: %w", meter, binding.GetKey(), err)
	}

	var texts []string
	if resolved.Field.IsList() {
		count := 0
		if resolved.Value.IsValid() {
			count = resolved.Value.List().Len()
		}
		if count > 1 && !all {
			return nil, &Refusal{Reason: fmt.Sprintf(
				"%q carries %d values -- the provider picks among them at its own discretion, so the committed rate is indeterminate",
				path, count)}, nil
		}
		for i := 0; i < count; i++ {
			text, err := renderScalar(resolved.Field, resolved.Value.List().Get(i))
			if err != nil {
				return nil, nil, fmt.Errorf("line %q: attribute %q: %w", meter, binding.GetKey(), err)
			}
			texts = append(texts, text)
		}
	} else {
		text, err := effectiveString(resolved)
		if err != nil {
			return nil, nil, fmt.Errorf("line %q: attribute %q: %w", meter, binding.GetKey(), err)
		}
		texts = append(texts, text)
	}
	if len(texts) == 0 {
		texts = []string{""}
	}

	var values []string
	for _, text := range texts {
		value, refusal := bindingOrAssumption(path, text, binding)
		if refusal != nil {
			return nil, refusal, nil
		}
		values = appendOnce(values, value)
	}
	return values, nil, nil
}

// bindingOrAssumption applies the binding's declared assumption to an
// unset value -- a stated assumption (the basis prose carries it) is
// honest; an unset value with no assumption is a refusal, never a guess.
func bindingOrAssumption(path, value string, binding *derivationv1.AttributeBinding) (string, *Refusal) {
	if value != "" {
		return value, nil
	}
	if assumption := binding.GetAssumptionWhenUnset(); assumption != "" {
		return assumption, nil
	}
	return "", &Refusal{Reason: fmt.Sprintf("%q is unset -- nothing selects the price", path)}
}

// evaluateProduct multiplies out a factor list.
func evaluateProduct(
	specMsg protoreflect.Message,
	spec *derivationv1.CatalogKindCostDerivationSpec,
	rule *derivationv1.LineRule,
	factors []*derivationv1.QuantityFactor,
) (*big.Rat, error) {
	product := big.NewRat(1, 1)
	for _, factor := range factors {
		value, err := factorValue(specMsg, spec, rule, factor)
		if err != nil {
			return nil, err
		}
		product.Mul(product, value)
	}
	return product, nil
}

// factorValue evaluates one quantity factor.
func factorValue(
	specMsg protoreflect.Message,
	spec *derivationv1.CatalogKindCostDerivationSpec,
	rule *derivationv1.LineRule,
	factor *derivationv1.QuantityFactor,
) (*big.Rat, error) {
	switch f := factor.GetFactor().(type) {
	case *derivationv1.QuantityFactor_Constant:
		rat, ok := parseDecimal(f.Constant)
		if !ok {
			return nil, fmt.Errorf("line %q: constant %q is not a plain decimal string", rule.GetSkuMeter(), f.Constant)
		}
		return rat, nil

	case *derivationv1.QuantityFactor_FieldValue:
		resolved, err := specpath.Resolve(specMsg, f.FieldValue.GetFieldPath())
		if err != nil {
			return nil, fmt.Errorf("line %q: %w", rule.GetSkuMeter(), err)
		}
		if resolved.Field.IsList() || resolved.Field.IsMap() {
			return nil, fmt.Errorf("line %q: field_value %q is not a scalar -- use count_of for repeated fields",
				rule.GetSkuMeter(), f.FieldValue.GetFieldPath())
		}
		text, err := effectiveString(resolved)
		if err != nil {
			return nil, fmt.Errorf("line %q: %w", rule.GetSkuMeter(), err)
		}
		rat, ok := parseDecimal(text)
		if !ok && text != "" {
			return nil, fmt.Errorf("line %q: field %q reads %q, not a number", rule.GetSkuMeter(), f.FieldValue.GetFieldPath(), text)
		}
		if (text == "" || rat.Sign() == 0) && f.FieldValue.GetDefaultWhenUnset() != "" {
			rat, ok = parseDecimal(f.FieldValue.GetDefaultWhenUnset())
			if !ok {
				return nil, fmt.Errorf("line %q: default_when_unset %q is not a plain decimal string",
					rule.GetSkuMeter(), f.FieldValue.GetDefaultWhenUnset())
			}
			return rat, nil
		}
		if text == "" {
			return big.NewRat(0, 1), nil
		}
		return rat, nil

	case *derivationv1.QuantityFactor_CountOf:
		resolved, err := specpath.Resolve(specMsg, f.CountOf)
		if err != nil {
			return nil, fmt.Errorf("line %q: %w", rule.GetSkuMeter(), err)
		}
		if !resolved.Field.IsList() {
			return nil, fmt.Errorf("line %q: count_of %q is not a repeated field", rule.GetSkuMeter(), f.CountOf)
		}
		count := 0
		if resolved.Value.IsValid() {
			count = resolved.Value.List().Len()
		}
		return big.NewRat(int64(count), 1), nil

	case *derivationv1.QuantityFactor_HoursInMonth:
		if !f.HoursInMonth {
			return nil, fmt.Errorf("line %q: hours_in_month must be true when used", rule.GetSkuMeter())
		}
		if spec.GetHoursPerMonth() == 0 {
			return nil, fmt.Errorf("line %q uses hours_in_month but the spec declares no hours_per_month", rule.GetSkuMeter())
		}
		return big.NewRat(int64(spec.GetHoursPerMonth()), 1), nil

	case *derivationv1.QuantityFactor_SubtractBaseline:
		sb := f.SubtractBaseline
		resolved, err := specpath.Resolve(specMsg, sb.GetFieldPath())
		if err != nil {
			return nil, fmt.Errorf("line %q: %w", rule.GetSkuMeter(), err)
		}
		if resolved.Field.IsList() || resolved.Field.IsMap() {
			return nil, fmt.Errorf("line %q: subtract_baseline %q is not a scalar",
				rule.GetSkuMeter(), sb.GetFieldPath())
		}
		text, err := effectiveString(resolved)
		if err != nil {
			return nil, fmt.Errorf("line %q: %w", rule.GetSkuMeter(), err)
		}
		value := big.NewRat(0, 1)
		if text != "" {
			var ok bool
			value, ok = parseDecimal(text)
			if !ok {
				return nil, fmt.Errorf("line %q: field %q reads %q, not a number", rule.GetSkuMeter(), sb.GetFieldPath(), text)
			}
		}
		baseline, ok := parseDecimal(sb.GetBaseline())
		if !ok || baseline.Sign() <= 0 {
			return nil, fmt.Errorf("line %q: subtract_baseline baseline %q is not a positive decimal string",
				rule.GetSkuMeter(), sb.GetBaseline())
		}
		// Only the excess over the included allotment bills; at or under
		// the baseline the factor is an honest zero, which drops the line.
		excess := new(big.Rat).Sub(value, baseline)
		if excess.Sign() < 0 {
			return big.NewRat(0, 1), nil
		}
		return excess, nil

	default:
		return nil, fmt.Errorf("line %q has a quantity factor with no arm set", rule.GetSkuMeter())
	}
}

// conditionsHold evaluates a condition set; ALL must hold, and an empty
// set holds vacuously.
func conditionsHold(specMsg protoreflect.Message, conditions []*derivationv1.Condition) (bool, error) {
	for _, condition := range conditions {
		holds, err := conditionHolds(specMsg, condition)
		if err != nil {
			return false, err
		}
		if !holds {
			return false, nil
		}
	}
	return true, nil
}

// conditionHolds evaluates one condition. Comparisons read the field's
// EFFECTIVE value (an unset scalar reads as its zero value); presence
// checks read explicit presence. Catalog placeholders ("<aws-region>")
// read as unset either way. A value-or-reference wrapper is PRESENT for
// the presence ops when EITHER arm is populated: a manifest that wires
// the field by reference has configured it, even though the referenced
// value itself stays unknowable to comparisons, quantities, and lookups.
//
// With any_element_of set, the condition is existential: it ranges over
// the elements of the named repeated message field and holds when ANY
// element satisfies field_path/op/value read against that element -- an
// empty list satisfies nothing.
func conditionHolds(specMsg protoreflect.Message, condition *derivationv1.Condition) (bool, error) {
	if listPath := condition.GetAnyElementOf(); listPath != "" {
		resolved, err := specpath.Resolve(specMsg, listPath)
		if err != nil {
			return false, fmt.Errorf("condition: any_element_of %q: %w", listPath, err)
		}
		if !resolved.Field.IsList() || resolved.Field.IsMap() || resolved.Field.Kind() != protoreflect.MessageKind {
			return false, fmt.Errorf("condition: any_element_of %q is not a repeated message field", listPath)
		}
		if !resolved.Value.IsValid() {
			return false, nil
		}
		elementCondition := &derivationv1.Condition{
			FieldPath: condition.GetFieldPath(),
			Op:        condition.GetOp(),
			Value:     condition.GetValue(),
		}
		list := resolved.Value.List()
		for i := 0; i < list.Len(); i++ {
			holds, err := conditionHolds(list.Get(i).Message(), elementCondition)
			if err != nil {
				return false, err
			}
			if holds {
				return true, nil
			}
		}
		return false, nil
	}

	resolved, err := specpath.Resolve(specMsg, condition.GetFieldPath())
	if err != nil {
		return false, fmt.Errorf("condition on %q: %w", condition.GetFieldPath(), err)
	}

	switch condition.GetOp() {
	case derivationv1.Condition_is_set, derivationv1.Condition_is_unset:
		present := resolved.Present
		if resolved.Field.IsList() {
			present = resolved.Value.IsValid() && resolved.Value.List().Len() > 0
		} else if present && !resolved.Field.IsMap() && resolved.Field.Kind() != protoreflect.MessageKind {
			text, err := renderScalar(resolved.Field, resolved.Value)
			if err == nil && text == "" {
				present = false
			}
		} else if present && resolved.Field.Kind() == protoreflect.MessageKind && !resolved.Field.IsMap() {
			// A wrapper whose literal arm renders empty is unset only
			// when nothing else is populated: an empty or placeholder
			// literal reads unset, a reference arm reads set.
			if text, unwrapped := unwrapValue(resolved.Field, resolved.Value); unwrapped && text == "" &&
				!wrapperCarriesReference(resolved.Value) {
				present = false
			}
		}
		if condition.GetOp() == derivationv1.Condition_is_set {
			return present, nil
		}
		return !present, nil

	case derivationv1.Condition_equals, derivationv1.Condition_not_equals:
		text, err := effectiveString(resolved)
		if err != nil {
			return false, fmt.Errorf("condition on %q: %w", condition.GetFieldPath(), err)
		}
		if condition.GetOp() == derivationv1.Condition_equals {
			return text == condition.GetValue(), nil
		}
		return text != condition.GetValue(), nil

	case derivationv1.Condition_starts_with:
		if condition.GetValue() == "" {
			return false, fmt.Errorf("condition on %q: starts_with requires a non-empty value", condition.GetFieldPath())
		}
		text, err := effectiveString(resolved)
		if err != nil {
			return false, fmt.Errorf("condition on %q: %w", condition.GetFieldPath(), err)
		}
		// An unset field renders empty and never matches a non-empty
		// prefix -- absence is not membership in a version family.
		return strings.HasPrefix(text, condition.GetValue()), nil

	default:
		return false, fmt.Errorf("condition on %q has no op", condition.GetFieldPath())
	}
}

// resolveRegion resolves the pricing region: the manifest's own field
// when it answers, the declared assumption otherwise.
func resolveRegion(specMsg protoreflect.Message, binding *derivationv1.RegionBinding) (string, error) {
	if binding == nil {
		return "", nil
	}
	if path := binding.GetFromField(); path != "" {
		resolved, err := specpath.Resolve(specMsg, path)
		if err != nil {
			return "", fmt.Errorf("region from_field: %w", err)
		}
		text, err := effectiveString(resolved)
		if err != nil {
			return "", fmt.Errorf("region from_field: %w", err)
		}
		if text != "" {
			if binding.GetZoneToRegion() {
				text = zoneToRegion(text)
			}
			return text, nil
		}
	}
	return binding.GetAssumption(), nil
}

// zoneToRegion resolves a GCP-style zonal location to its region: a
// single-letter suffix after the last hyphen is the zone letter
// ("us-central1-a" -> "us-central1"); anything else passes through.
func zoneToRegion(location string) string {
	if i := strings.LastIndex(location, "-"); i > 0 && len(location)-i == 2 {
		suffix := location[i+1]
		if suffix >= 'a' && suffix <= 'z' {
			return location[:i]
		}
	}
	return location
}

// ConditionsHold evaluates a condition set against a scope message; ALL
// must hold, and an empty set holds vacuously. Exported because the
// capacity estimator's volume bindings gate on the same Condition
// vocabulary -- condition semantics have exactly one home, this package.
func ConditionsHold(scope protoreflect.Message, conditions []*derivationv1.Condition) (bool, error) {
	return conditionsHold(scope, conditions)
}

// MatchingTexts returns the texts whose conditions hold, in authored
// order. Exported because the capacity estimator's exclusions and notes
// ride the same ConditionalText vocabulary -- condition semantics
// (effective values, placeholder-as-unset, reference presence) have
// exactly one home, this package.
func MatchingTexts(specMsg protoreflect.Message, texts []*derivationv1.ConditionalText) ([]string, error) {
	var matched []string
	for _, text := range texts {
		holds, err := conditionsHold(specMsg, text.GetAppliesWhen())
		if err != nil {
			return nil, err
		}
		if holds {
			matched = append(matched, text.GetText())
		}
	}
	return matched, nil
}

// ManifestSpec returns the manifest's spec message. Exported for the
// capacity estimator, which evaluates the same spec-relative paths.
func ManifestSpec(manifest proto.Message) (protoreflect.Message, error) {
	reflected := manifest.ProtoReflect()
	specField := reflected.Descriptor().Fields().ByName("spec")
	if specField == nil || specField.Kind() != protoreflect.MessageKind {
		return nil, fmt.Errorf("%s has no spec message field", reflected.Descriptor().FullName())
	}
	return reflected.Get(specField).Message(), nil
}

// effectiveString renders a resolved field's effective value as text.
// Wrapper messages (a message whose scalar `value` field carries the
// literal beside a reference arm) render their literal; a placeholder or
// genuinely empty value renders "".
func effectiveString(resolved specpath.Resolved) (string, error) {
	if resolved.Field.IsMap() {
		return "", fmt.Errorf("field %q is a map -- maps have no effective value", resolved.Field.Name())
	}
	if resolved.Field.Kind() == protoreflect.MessageKind {
		if !resolved.Present || !resolved.Value.IsValid() {
			return "", nil
		}
		if text, unwrapped := unwrapValue(resolved.Field, resolved.Value); unwrapped {
			return text, nil
		}
		return "", fmt.Errorf("field %q is a message with no scalar value field -- it has no effective value", resolved.Field.Name())
	}
	value := resolved.Value
	if !value.IsValid() {
		value = resolved.Field.Default()
	}
	return renderScalar(resolved.Field, value)
}

// wrapperCarriesReference reports whether a value-or-reference wrapper is
// populated on an arm OTHER than its literal `value` field -- i.e. the
// manifest configures the field by referencing another resource's output.
// The referenced VALUE is unknowable at estimate time, but its PRESENCE is
// a real configuration fact -- exactly what presence conditions ask.
func wrapperCarriesReference(value protoreflect.Value) bool {
	carries := false
	value.Message().Range(func(field protoreflect.FieldDescriptor, _ protoreflect.Value) bool {
		if field.Name() != "value" {
			carries = true
			return false
		}
		return true
	})
	return carries
}

// unwrapValue reads a wrapper message's scalar `value` field (the
// value-or-reference shape catalog specs use). Returns unwrapped=false
// when the message carries no scalar value field.
func unwrapValue(field protoreflect.FieldDescriptor, value protoreflect.Value) (string, bool) {
	inner := field.Message().Fields().ByName("value")
	if inner == nil || inner.Kind() == protoreflect.MessageKind || inner.IsList() || inner.IsMap() {
		return "", false
	}
	text, err := renderScalar(inner, value.Message().Get(inner))
	if err != nil {
		return "", false
	}
	return text, true
}

// renderScalar renders one scalar value the way conditions and attribute
// bindings compare it: enums by name, bools as "true"/"false", numbers
// as plain decimals, strings as themselves -- with catalog placeholders
// ("<aws-region>") reading as unset.
func renderScalar(field protoreflect.FieldDescriptor, value protoreflect.Value) (string, error) {
	switch field.Kind() {
	case protoreflect.StringKind:
		text := value.String()
		if isPlaceholder(text) {
			return "", nil
		}
		return text, nil
	case protoreflect.BoolKind:
		return strconv.FormatBool(value.Bool()), nil
	case protoreflect.EnumKind:
		enumValue := field.Enum().Values().ByNumber(value.Enum())
		if enumValue == nil {
			return "", fmt.Errorf("field %q carries unknown enum number %d", field.Name(), value.Enum())
		}
		return string(enumValue.Name()), nil
	case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind,
		protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
		return strconv.FormatInt(value.Int(), 10), nil
	case protoreflect.Uint32Kind, protoreflect.Fixed32Kind,
		protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		return strconv.FormatUint(value.Uint(), 10), nil
	case protoreflect.FloatKind, protoreflect.DoubleKind:
		return strconv.FormatFloat(value.Float(), 'f', -1, 64), nil
	default:
		return "", fmt.Errorf("field %q has kind %s -- no effective value rendering", field.Name(), field.Kind())
	}
}

// isPlaceholder recognizes the catalog's template placeholders
// ("<aws-region>", "<node-group-name>") so they never masquerade as real
// configuration values.
func isPlaceholder(text string) bool {
	return len(text) > 2 && strings.HasPrefix(text, "<") && strings.HasSuffix(text, ">")
}

// describeAttributes renders bound attribute values for refusal
// sentences, deterministically ordered.
func describeAttributes(attributes map[string]string) string {
	keys := make([]string, 0, len(attributes))
	for key := range attributes {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+" "+attributes[key])
	}
	return strings.Join(parts, ", ")
}

// attributesEqual compares an entry's attribute identity against the
// bound values -- exact map equality, so an entry carrying extra
// attributes never matches a narrower lookup by accident.
func attributesEqual(entry map[string]string, want map[string]string) bool {
	if len(entry) != len(want) {
		return false
	}
	for key, value := range want {
		if entry[key] != value {
			return false
		}
	}
	return true
}

// parseDecimal parses a plain decimal string into an exact rational.
func parseDecimal(text string) (*big.Rat, bool) {
	if text == "" {
		return nil, false
	}
	for _, r := range text {
		if (r < '0' || r > '9') && r != '.' {
			return nil, false
		}
	}
	rat, ok := new(big.Rat).SetString(text)
	return rat, ok
}

// plainDecimal renders an exact rational as the minimal plain decimal
// string ("730", "1460", "0.5") -- quantities read as the numbers a
// person would write, never with manufactured trailing zeros.
func plainDecimal(r *big.Rat) string {
	if r.IsInt() {
		return r.Num().String()
	}
	// Products and sums of finite decimals are finite decimals: the
	// denominator is a power of 2s and 5s, so FloatString at that scale
	// never rounds; trailing zeros are then trimmed.
	denom := new(big.Int).Set(r.Denom())
	scale := 0
	for _, factor := range []int64{2, 5} {
		f := big.NewInt(factor)
		count := 0
		mod := new(big.Int)
		for {
			quo, m := new(big.Int).QuoRem(denom, f, mod)
			if m.Sign() != 0 {
				break
			}
			denom.Set(quo)
			count++
		}
		if count > scale {
			scale = count
		}
	}
	text := r.FloatString(scale)
	text = strings.TrimRight(text, "0")
	return strings.TrimSuffix(text, ".")
}
