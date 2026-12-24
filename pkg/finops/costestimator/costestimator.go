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
	"github.com/plantonhq/planton/pkg/finops/pricebook"
	"github.com/plantonhq/planton/pkg/specpath"
)

// Refusal is the honest non-answer: this configuration's committed cost
// cannot be known, and here is why. A refusal is a first-class outcome,
// never an error -- errors mean the derivation itself is malformed.
type Refusal struct {
	Reason string

	// What use costs is known even when the total is not. Rates are read in
	// Currency and Region; both are empty when no rate is stated.
	Rates    []*estimatemodelv1.RateLine
	Currency string
	Region   string
}

// Evaluate runs a derivation against one manifest and returns exactly one
// of: the evaluated preset-model shape (quantity lines with resolved
// price slugs, configuration-scoped exclusions and notes), a refusal, or
// an error for a malformed derivation (unresolvable path, bad decimal,
// unknown slug -- the conformance gate catches these before CI ever runs
// the engine, so errors here mean the gate was bypassed).
//
// book is the kind's provider price book. links carries the specs of the
// resources the derivation links: the linked resources' own for a live
// manifest, costderivation.PresetLinks for a catalog preset.
func Evaluate(
	manifest proto.Message,
	spec *derivationv1.CatalogKindCostDerivationSpec,
	book *pricebook.Book,
	links Links,
) (*estimatemodelv1.PresetEstimateModel, *Refusal, error) {
	specMsg, err := ManifestSpec(manifest)
	if err != nil {
		return nil, nil, err
	}
	sc := scope{current: specMsg, root: specMsg, links: links, spec: spec}

	estimate, evaluateErr := evaluate(sc, book)
	if evaluateErr == nil {
		return estimate, nil, nil
	}
	refusal, err := asRefusal(evaluateErr)
	if err != nil {
		return nil, nil, err
	}

	region, err := resolveRegion(sc, spec.GetRegion())
	if err != nil {
		// Without a region no rate has a figure, so none is stated.
		_, err := asRefusal(err)
		return nil, refusal, err
	}
	refusal.Rates, err = evaluateRates(sc, book, region)
	if err != nil {
		return nil, nil, err
	}
	if len(refusal.Rates) > 0 {
		refusal.Currency, refusal.Region = spec.GetCurrency(), region
	}
	return nil, refusal, nil
}

func evaluate(sc scope, book *pricebook.Book) (*estimatemodelv1.PresetEstimateModel, error) {
	spec := sc.spec
	for _, refusal := range spec.GetRefusals() {
		holds, err := sc.conditionsHold(refusal.GetWhen())
		if err != nil {
			return nil, err
		}
		if holds {
			return nil, &refused{reason: refusal.GetReason()}
		}
	}

	region, err := resolveRegion(sc, spec.GetRegion())
	if err != nil {
		return nil, err
	}
	bill, err := evaluateLines(sc, book, region)
	if err != nil {
		return nil, err
	}
	rates, err := evaluateRates(sc, book, region)
	if err != nil {
		return nil, err
	}
	exclusions, err := sc.matchingTexts(spec.GetExclusions())
	if err != nil {
		return nil, err
	}
	notes, err := sc.matchingTexts(spec.GetNotes())
	if err != nil {
		return nil, err
	}

	return &estimatemodelv1.PresetEstimateModel{
		RegionAssumption:    region,
		Currency:            spec.GetCurrency(),
		HoursPerMonth:       spec.GetHoursPerMonth(),
		QuantityLines:       bill.lines,
		Exclusions:          exclusions,
		Notes:               strings.Join(notes, " "),
		AtMostUnknownReason: bill.atMostUnknown,
		LeftOutNow:          bill.leftOutNow,
		Rates:               rates,
	}, nil
}

// bill is what a configuration owes: its lines, why it has no maximum when
// it has none, and what may be running now that the lines give no figure.
type bill struct {
	lines         []*estimatemodelv1.QuantityLine
	atMostUnknown string
	leftOutNow    []string
}

// evaluateLines applies every line rule, merges same-meter-same-price
// lines, and drops the ones that bill nothing now or at the ceiling. One
// line that bills now and cannot be priced refuses the WHOLE estimate: a
// total missing a line it owes is a lie.
//
// A line's maximum never refuses the estimate. When the configuration can
// grow in a way the rules or the book cannot price, the figure for now
// stands, every maximum is withheld, and atMostUnknown says why --
// a partial maximum would be read as a ceiling and is not one.
//
// A rule with expand_over evaluates once per element of the named
// repeated message field: applies_when gates the whole rule from the
// spec root, element_applies_when filters elements, and the element is
// the scope for the rule's value-carrying paths -- elements resolving
// to the same meter and price merge by the ordinary rule, so identical
// instances collapse to one line whose quantity is the sum.
func evaluateLines(sc scope, book *pricebook.Book, region string) (*bill, error) {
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
	var leftOutNow []string
	// unknownCeiling absorbs a refusal that only a maximum meets.
	unknownCeiling := func(err error) error {
		refusal, err := asRefusal(err)
		if err != nil {
			return err
		}
		if atMostUnknown == "" {
			atMostUnknown = refusal.Reason
		}
		return nil
	}

	leaveOut := func(rule *derivationv1.LineRule) {
		if what := rule.GetLeftOutNow(); what != "" {
			leftOutNow = appendOnce(leftOutNow, what)
		}
	}

	for _, refusal := range sc.spec.GetAtMostRefusals() {
		holds, err := sc.conditionsHold(refusal.GetWhen())
		if err != nil {
			if err := unknownCeiling(err); err != nil {
				return nil, err
			}
			break
		}
		if holds {
			atMostUnknown = refusal.GetReason()
			break
		}
	}

	for _, rule := range sc.spec.GetLines() {
		scopes, err := ruleScopes(sc, rule)
		if err != nil {
			if len(rule.GetQuantity()) > 0 {
				return nil, err
			}
			if err := unknownCeiling(err); err != nil {
				return nil, err
			}
			continue
		}
		for _, element := range scopes {
			charge, err := evaluateCharge(element, rule, book, region, unknownCeiling, leaveOut)
			if err != nil {
				return nil, err
			}
			if charge == nil {
				continue
			}

			// A rule whose usage has no figure now (Spot) prices only the
			// ceiling that usage never exceeds; a ceiling never takes the
			// price's automatic discount, so it never merges with a line
			// that bills the price itself.
			ceiling := rule.GetLeftOutNow() != ""
			key := fmt.Sprintf("%s\x00%s\x00%s\x00%t", rule.GetSkuMeter(), charge.price, charge.atMostPrice, ceiling)
			m, ok := mergedByKey[key]
			if !ok {
				m = &merged{
					line: &estimatemodelv1.QuantityLine{
						SkuMeter: rule.GetSkuMeter(), Price: charge.price, AtMostPrice: charge.atMostPrice,
						PricedAsCeiling: ceiling,
					},
					now:    new(big.Rat),
					atMost: new(big.Rat),
				}
				mergedByKey[key] = m
				ordered = append(ordered, m)
			}
			m.now.Add(m.now, charge.now)
			m.atMost.Add(m.atMost, charge.atMost)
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
		if atMostUnknown == "" && (m.line.GetAtMostPrice() != "" || m.atMost.Cmp(m.now) > 0) {
			m.line.AtMostQuantity = plainDecimal(m.atMost)
			m.line.AtMostBasis = strings.Join(m.atMostBases, "; ")
		} else {
			m.line.AtMostPrice = ""
		}
		lines = append(lines, m.line)
	}
	return &bill{lines: lines, atMostUnknown: atMostUnknown, leftOutNow: leftOutNow}, nil
}

// charge is what one rule bills in one scope: the quantity now and its
// price, and the quantity at the ceiling, valued by atMostPrice when that
// is set and by price when it is not.
type charge struct {
	now, atMost        *big.Rat
	price, atMostPrice string
}

// evaluateCharge evaluates a rule in one scope. Nothing billed now or at
// the ceiling is nil. The ceiling is never below what bills now, so an
// unset maximum (0) states none. A refusal met only by the ceiling goes to
// unknownCeiling and leaves the charge for now standing. A charge that can
// bill but has no figure for now goes to leaveOut, priced ceiling or not.
func evaluateCharge(
	sc scope,
	rule *derivationv1.LineRule,
	book *pricebook.Book,
	region string,
	unknownCeiling func(error) error,
	leaveOut func(*derivationv1.LineRule),
) (*charge, error) {
	if len(rule.GetQuantity()) == 0 && len(rule.GetAtMostQuantity()) == 0 {
		return nil, fmt.Errorf("line %q has no quantity factors", rule.GetSkuMeter())
	}
	now := new(big.Rat)
	var err error
	if len(rule.GetQuantity()) > 0 {
		if now, err = evaluateProduct(sc, rule, rule.GetQuantity()); err != nil {
			return nil, err
		}
	}
	ceiling := now
	if len(rule.GetAtMostQuantity()) > 0 {
		grown, err := evaluateProduct(sc, rule, rule.GetAtMostQuantity())
		if err != nil {
			if err := unknownCeiling(err); err != nil {
				return nil, err
			}
			leaveOut(rule)
		} else {
			ceiling = grown
		}
	}

	ownCeilingPrice := rule.GetAtMostPrice() != nil && ceiling != now
	if now.Sign() == 0 {
		if ceiling.Sign() == 0 {
			return nil, nil
		}
		leaveOut(rule)
		// A line that bills nothing now has no committed rate to be
		// indeterminate about: its ceiling takes the dearest price the
		// provider could charge.
		ref := priceRefOf(rule)
		if ownCeilingPrice {
			ref = atMostPriceRefOf(rule)
		}
		price, err := resolvePrice(sc, ref, book, region, true)
		if err != nil {
			return nil, unknownCeiling(err)
		}
		return &charge{now: now, atMost: ceiling, price: price}, nil
	}

	price, err := resolvePrice(sc, priceRefOf(rule), book, region, false)
	if err != nil {
		return nil, err
	}
	result := &charge{now: now, atMost: now, price: price}
	if !ownCeilingPrice {
		if ceiling.Cmp(now) > 0 {
			result.atMost = ceiling
		}
		return result, nil
	}

	atMostPrice, err := resolvePrice(sc, atMostPriceRefOf(rule), book, region, true)
	if err != nil {
		return result, unknownCeiling(err)
	}
	unitNow, err := unitPrice(book, price, region)
	if err != nil {
		return nil, err
	}
	unitAtMost, err := unitPrice(book, atMostPrice, region)
	if err != nil {
		return nil, err
	}
	if new(big.Rat).Mul(ceiling, unitAtMost).Cmp(new(big.Rat).Mul(now, unitNow)) > 0 {
		result.atMost = ceiling
		if atMostPrice != price {
			result.atMostPrice = atMostPrice
		}
	}
	return result, nil
}

// evaluateRates resolves the usage meters this configuration can incur. A
// rate the book cannot price in this region is named without a figure:
// nothing about the total depends on it.
func evaluateRates(sc scope, book *pricebook.Book, region string) ([]*estimatemodelv1.RateLine, error) {
	var rates []*estimatemodelv1.RateLine
	for _, rule := range sc.spec.GetRates() {
		rate := &estimatemodelv1.RateLine{SkuMeter: rule.GetSkuMeter(), Basis: rule.GetBasis()}
		holds, err := sc.conditionsHold(rule.GetAppliesWhen())
		if err == nil && !holds {
			continue
		}
		if err == nil {
			ref := priceRef{meter: rule.GetSkuMeter(), slug: rule.GetPriceSlug(), lookup: rule.GetPriceLookup()}
			rate.Price, err = resolvePrice(sc, ref, book, region, false)
		}
		if err != nil {
			refusal, err := asRefusal(err)
			if err != nil {
				return nil, err
			}
			rate.UnpricedReason = refusal.Reason
		}
		rates = append(rates, rate)
	}
	return rates, nil
}

// ruleScopes returns the scopes a rule bills in: the spec itself for an
// ordinary rule, or each element of the expand_over repeated message field
// that element_applies_when keeps. The element is what the rule's bare
// paths read, so an instance's own class picks its own rate. None means
// the rule does not apply.
func ruleScopes(sc scope, rule *derivationv1.LineRule) ([]scope, error) {
	holds, err := sc.conditionsHold(rule.GetAppliesWhen())
	if err != nil || !holds {
		return nil, err
	}
	path := rule.GetExpandOver()
	if path == "" {
		return []scope{sc}, nil
	}
	resolved, err := sc.resolve(path)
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
	var scopes []scope
	for i := 0; i < list.Len(); i++ {
		element := sc.at(list.Get(i).Message())
		holds, err := element.conditionsHold(rule.GetElementAppliesWhen())
		if err != nil {
			return nil, err
		}
		if holds {
			scopes = append(scopes, element)
		}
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

func atMostPriceRefOf(rule *derivationv1.LineRule) priceRef {
	return priceRef{meter: rule.GetSkuMeter(), slug: rule.GetAtMostPriceSlug(), lookup: rule.GetAtMostPriceLookup()}
}

// coverage names the regions a charge is priced in, or counts them once
// naming them would bury the reason.
func coverage(regions []string) string {
	if len(regions) > 5 {
		return fmt.Sprintf("%d other regions", len(regions))
	}
	return strings.Join(regions, ", ")
}

func unitPrice(book *pricebook.Book, slug, region string) (*big.Rat, error) {
	value, ok := parseDecimal(pricebook.PriceIn(book.Entry(slug), region).GetListUnitPrice())
	if !ok {
		return nil, fmt.Errorf("price book entry %q carries no plain decimal price", slug)
	}
	return value, nil
}

// resolvePrice returns the slug of the one book entry pricing a rule in
// the manifest's region. With dearest set, a lookup binding on a repeated
// field resolves every listed value and the highest price wins; a listed
// value without a price is still a refusal, because the provider may run it.
func resolvePrice(sc scope, ref priceRef, book *pricebook.Book, region string, dearest bool) (string, error) {
	currency := sc.spec.GetCurrency()
	if ref.slug != "" {
		entry := book.Entry(ref.slug)
		if entry == nil {
			return "", fmt.Errorf("line %q: price_slug %q resolves to no price book entry", ref.meter, ref.slug)
		}
		// A live manifest carries its own region and the rule names only
		// the SKU, so both agreements are checked here. Mirrors the Java
		// evaluator's identical check.
		if entry.GetCurrency() != currency {
			return "", refuse(
				"the pinned price for %s is in %s but this kind prices in %s -- a number across currencies would be a guess",
				ref.meter, entry.GetCurrency(), currency)
		}
		if pricebook.PriceIn(entry, region) == nil {
			return "", refuse("no pinned price for %s in %s -- the price book covers this charge in %s only, and a number priced from another region's rate would be a guess",
				ref.meter, region, coverage(pricebook.Regions(entry)))
		}
		return ref.slug, nil
	}

	if ref.lookup == nil {
		return "", fmt.Errorf("line %q carries neither price_slug nor price_lookup", ref.meter)
	}

	// One identity per combination of listed values; exactly one unless
	// dearest is set.
	wants := []map[string]string{{}}
	for _, binding := range ref.lookup.GetAttributes() {
		values, err := bindingValues(sc, ref.meter, binding, dearest)
		if err != nil {
			return "", err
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
		// A row that exists without a price here is as unknown as no row.
		entry := book.Lookup(ref.lookup.GetServiceName(), ref.lookup.GetPricingUnit(), currency, want)
		if pricebook.PriceIn(entry, region) == nil {
			return "", refuse(
				"no pinned price for %s (%s, %s in %s, %s) -- the price book does not yet cover this configuration, and a number without a verified price would be a guess",
				ref.meter, ref.lookup.GetServiceName(), describeAttributes(want), region, currency)
		}
		price, err := unitPrice(book, entry.GetName(), region)
		if err != nil {
			return "", err
		}
		if highest == nil || price.Cmp(highest) > 0 {
			picked, highest = entry.GetName(), price
		}
	}
	return picked, nil
}

// bindingValues resolves one attribute binding: one value, or every
// distinct value of a repeated field when all is set.
func bindingValues(sc scope, meter string, binding *derivationv1.AttributeBinding, all bool) ([]string, error) {
	if constant := binding.GetConstant(); constant != "" {
		return []string{constant}, nil
	}
	if read := binding.GetFromTable(); read != nil {
		value, err := sc.tableValue(read)
		if err != nil {
			return nil, fmt.Errorf("line %q: attribute %q: %w", meter, binding.GetKey(), err)
		}
		return []string{value}, nil
	}
	path := binding.GetFromField()
	if path == "" {
		return nil, fmt.Errorf("line %q: attribute %q carries no value", meter, binding.GetKey())
	}
	resolved, err := sc.resolve(path)
	if err != nil {
		return nil, fmt.Errorf("line %q: attribute %q: %w", meter, binding.GetKey(), err)
	}

	var texts []string
	if resolved.Field.IsList() {
		count := 0
		if resolved.Value.IsValid() {
			count = resolved.Value.List().Len()
		}
		if count > 1 && !all {
			return nil, refuse(
				"%q carries %d values -- the provider picks among them at its own discretion, so the committed rate is indeterminate",
				path, count)
		}
		for i := 0; i < count; i++ {
			text, err := renderScalar(resolved.Field, resolved.Value.List().Get(i))
			if err != nil {
				return nil, fmt.Errorf("line %q: attribute %q: %w", meter, binding.GetKey(), err)
			}
			texts = append(texts, text)
		}
	} else {
		text, err := settingText(resolved)
		if err != nil {
			return nil, fmt.Errorf("line %q: attribute %q: %w", meter, binding.GetKey(), err)
		}
		texts = append(texts, text)
	}
	if len(texts) == 0 {
		texts = []string{""}
	}

	var values []string
	for _, text := range texts {
		value, err := bindingOrAssumption(path, text, binding)
		if err != nil {
			return nil, err
		}
		values = appendOnce(values, value)
	}
	return values, nil
}

// bindingOrAssumption applies the binding's declared assumption to an
// unset value -- a stated assumption (the basis prose carries it) is
// honest; an unset value with no assumption is a refusal, never a guess.
func bindingOrAssumption(path, value string, binding *derivationv1.AttributeBinding) (string, error) {
	if value != "" {
		return value, nil
	}
	if assumption := binding.GetAssumptionWhenUnset(); assumption != "" {
		return assumption, nil
	}
	return "", refuse("%q is unset -- nothing selects the price", path)
}

// evaluateProduct multiplies out a factor list.
func evaluateProduct(
	sc scope,
	rule *derivationv1.LineRule,
	factors []*derivationv1.QuantityFactor,
) (*big.Rat, error) {
	product := big.NewRat(1, 1)
	for _, factor := range factors {
		value, err := factorValue(sc, rule, factor)
		if err != nil {
			return nil, err
		}
		product.Mul(product, value)
	}
	return product, nil
}

// factorValue evaluates one quantity factor.
func factorValue(
	sc scope,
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
		resolved, err := sc.resolve(f.FieldValue.GetFieldPath())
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
		rat, ok := parseSize(text, f.FieldValue.GetSizeUnit())
		if !ok && text != "" {
			return nil, unreadableSize(f.FieldValue.GetFieldPath(), text)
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
		count, err := sc.count(f.CountOf)
		if err != nil {
			return nil, fmt.Errorf("line %q: count_of: %w", rule.GetSkuMeter(), err)
		}
		return big.NewRat(int64(count), 1), nil

	case *derivationv1.QuantityFactor_NamePart:
		number, err := sc.namePart(f.NamePart)
		if err != nil {
			return nil, fmt.Errorf("line %q: %w", rule.GetSkuMeter(), err)
		}
		return number, nil

	case *derivationv1.QuantityFactor_HoursInMonth:
		if !f.HoursInMonth {
			return nil, fmt.Errorf("line %q: hours_in_month must be true when used", rule.GetSkuMeter())
		}
		if sc.spec.GetHoursPerMonth() == 0 {
			return nil, fmt.Errorf("line %q uses hours_in_month but the spec declares no hours_per_month", rule.GetSkuMeter())
		}
		return big.NewRat(int64(sc.spec.GetHoursPerMonth()), 1), nil

	case *derivationv1.QuantityFactor_SubtractBaseline:
		sb := f.SubtractBaseline
		resolved, err := sc.resolve(sb.GetFieldPath())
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
				return nil, unreadableSize(sb.GetFieldPath(), text)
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

	case *derivationv1.QuantityFactor_FromTable:
		text, err := sc.tableValue(f.FromTable)
		if err != nil {
			return nil, fmt.Errorf("line %q: %w", rule.GetSkuMeter(), err)
		}
		rat, ok := parseDecimal(text)
		if !ok {
			return nil, fmt.Errorf("line %q: table %q column %q holds %q, not a number",
				rule.GetSkuMeter(), f.FromTable.GetTable(), f.FromTable.GetColumn(), text)
		}
		return rat, nil

	case *derivationv1.QuantityFactor_ZoneCount:
		zones, err := sc.zoneCount(f.ZoneCount)
		if err != nil {
			return nil, fmt.Errorf("line %q: zone_count: %w", rule.GetSkuMeter(), err)
		}
		return zones, nil

	case *derivationv1.QuantityFactor_SumOfCounts:
		sum, err := sc.sumOfCounts(f.SumOfCounts)
		if err != nil {
			return nil, fmt.Errorf("line %q: sum_of_counts: %w", rule.GetSkuMeter(), err)
		}
		return sum, nil

	default:
		return nil, fmt.Errorf("line %q has a quantity factor with no arm set", rule.GetSkuMeter())
	}
}

// conditionsHold evaluates a condition set; ALL must hold, and an empty
// set holds vacuously.
func (s scope) conditionsHold(conditions []*derivationv1.Condition) (bool, error) {
	for _, condition := range conditions {
		holds, err := s.conditionHolds(condition)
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
func (s scope) conditionHolds(condition *derivationv1.Condition) (bool, error) {
	if listPath := condition.GetAnyElementOf(); listPath != "" {
		resolved, err := s.resolve(listPath)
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
			holds, err := s.at(list.Get(i).Message()).conditionHolds(elementCondition)
			if err != nil {
				return false, err
			}
			if holds {
				return true, nil
			}
		}
		return false, nil
	}

	resolved, err := s.resolve(condition.GetFieldPath())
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
func resolveRegion(sc scope, binding *derivationv1.RegionBinding) (string, error) {
	if binding == nil {
		return "", nil
	}
	if read := binding.GetFromTable(); read != nil {
		return sc.tableValue(read)
	}
	if read := binding.GetFromList(); read != nil {
		return sc.regionFromList(read, binding.GetZoneToRegion())
	}
	if binding.GetFromField() == "" {
		return binding.GetAssumption(), nil
	}
	var unknown error
	for _, path := range append([]string{binding.GetFromField()}, binding.GetElseFromFields()...) {
		text, err := sc.knownText(path)
		if refusal, broken := asRefusal(err); broken != nil {
			return "", fmt.Errorf("region field %q: %w", path, broken)
		} else if refusal != nil {
			unknown = err
			continue
		}
		if text != "" {
			if binding.GetZoneToRegion() {
				text = zoneToRegion(text)
			}
			return text, nil
		}
	}
	if unknown != nil {
		return "", unknown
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
func ConditionsHold(specMsg protoreflect.Message, conditions []*derivationv1.Condition) (bool, error) {
	return scope{current: specMsg, root: specMsg}.conditionsHold(conditions)
}

// MatchingTexts returns the texts whose conditions hold, in authored
// order. Exported because the capacity estimator's exclusions and notes
// ride the same ConditionalText vocabulary -- condition semantics
// (effective values, placeholder-as-unset, reference presence) have
// exactly one home, this package.
func MatchingTexts(specMsg protoreflect.Message, texts []*derivationv1.ConditionalText) ([]string, error) {
	return scope{current: specMsg, root: specMsg}.matchingTexts(texts)
}

func (s scope) matchingTexts(texts []*derivationv1.ConditionalText) ([]string, error) {
	var matched []string
	for _, text := range texts {
		holds, err := s.conditionsHold(text.GetAppliesWhen())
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

// settingText is the value a setting selects a price or a table row by:
// its effective value, where an enum left at its "unspecified" member reads
// as unset, so the rule's stated default applies.
func settingText(resolved specpath.Resolved) (string, error) {
	text, err := effectiveString(resolved)
	if err == nil && resolved.Field.Kind() == protoreflect.EnumKind && strings.HasSuffix(text, "_unspecified") {
		return "", nil
	}
	return text, err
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
