package costderivation

import (
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"

	derivationv1 "github.com/plantonhq/planton/finops/catalogkindcostderivation/v1"
	costprofilev1 "github.com/plantonhq/planton/finops/catalogkindcostprofile/v1"
	"github.com/plantonhq/planton/pkg/catalogkindreflect"
	"github.com/plantonhq/planton/pkg/finops/costestimator"
	"github.com/plantonhq/planton/pkg/finops/costprofile"
	"github.com/plantonhq/planton/pkg/finops/estimatemodel"
	"github.com/plantonhq/planton/pkg/finops/pricebook"
	"github.com/plantonhq/planton/pkg/specpath"
)

var decimalPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)

// TestCostDerivationConformance holds every cost derivation to its
// contract, offline:
//
//  1. The document parses strictly, names its kind (metadata.name
//     equals the filename), the kind ships a cost profile, and the
//     kind does NOT also ship a hand-authored estimate model -- a
//     kind's quantities have exactly one home.
//  2. Cluster-capacity kinds carry no COST derivation: they price
//     no meters, so their footprints derive through the capacity
//     standard (CatalogKindCapacityDerivation) -- a monetary derivation
//     for one would be dishonest.
//  3. Every field path anywhere in the document (region binding,
//     conditions, quantity factors, attribute bindings) resolves against
//     the served version's compiled descriptors -- a schema rename that
//     orphans a rule fails CI loudly -- UNDER THE ENGINE'S OWN traversal
//     contract (specpath.ResolvableTerminal): a path that walks through
//     a repeated or map field is refused here, at CI, instead of
//     erroring at replay. count_of paths are actually repeated fields;
//     expand_over and any_element_of paths are repeated MESSAGE fields,
//     and the paths inside their scopes resolve against the element.
//  4. Every line rule names a declared meter (a baseline charge or cost
//     driver sku_meter in the kind's cost.yaml), at least one
//     quantity factor, exactly one price arm (a slug resolving in the
//     provider's book, or a complete attribute lookup), and its basis
//     prose; every refusal states its reason; conditions carry an op and
//     the comparand exactly when the op compares (starts_with demands a
//     non-empty prefix); subtract_baseline baselines are positive
//     decimals.
//  5. Every link names a real kind through a reference field of this one,
//     and its preset_spec parses as that kind's spec. Every table is all
//     exact or all ascending bands with the same columns in every row, and
//     every read of one names a table and a column that exist.
//
// Whether the rules reproduce the hand-verified numbers is the estimate
// generator's replay check -- this gate keeps each derivation internally
// sound.
func TestCostDerivationConformance(t *testing.T) {
	root := repoRoot(t)
	if _, err := os.Stat(filepath.Join(root, "catalog")); err != nil {
		t.Skip("catalog source tree not present (bazel sandbox); runs under go test and the lint.catalog-data lane")
	}

	kindDirs, err := Discover(root)
	if err != nil {
		t.Fatalf("discovering cost derivations: %v", err)
	}
	if len(kindDirs) == 0 {
		t.Skip("no cost derivations authored yet")
	}

	for _, kindDir := range kindDirs {
		kindDir := kindDir
		t.Run(kindDir, func(t *testing.T) {
			derivation, err := Load(root, kindDir)
			if err != nil {
				t.Fatalf("cost derivation: %v", err)
			}
			if derivation.GetKind() != "CatalogKindCostDerivation" {
				t.Fatalf("kind is %q, want CatalogKindCostDerivation", derivation.GetKind())
			}
			if derivation.GetMetadata().GetName() != kindDir {
				t.Errorf("metadata.name is %q, want %q (the filename is the kind's identity)",
					derivation.GetMetadata().GetName(), kindDir)
			}

			if _, err := os.Stat(estimatemodel.Path(root, kindDir)); err == nil {
				t.Errorf("kind also ships an estimate model (%s) -- quantities have exactly one home; delete the model",
					estimatemodel.Path(root, kindDir))
			}

			provider := kindProvider(t, root, kindDir)
			profile, err := costprofile.Load(root, provider, kindDir)
			if err != nil {
				t.Fatalf("the derived kind must ship a cost profile: %v", err)
			}
			if profile.GetSpec().GetBillingModel() == costprofilev1.BillingModel_cluster_capacity {
				t.Fatal("cluster-capacity kinds carry no COST derivation -- they price no meters; author a CatalogKindCapacityDerivation (catalog/_pricing/capacity/) instead")
			}
			meters := declaredMeters(profile)

			entries, err := books(root, provider)
			if err != nil {
				t.Fatalf("loading the provider's price book: %v", err)
			}

			spec := derivation.GetSpec()
			specDescriptor := newPaths(t, kindSpecDescriptor(t, kindDir), spec)
			checkTables(t, spec)

			if strings.TrimSpace(spec.GetCurrency()) == "" {
				t.Error("currency is empty")
			}
			if spec.GetHoursPerMonth() <= 0 {
				t.Error("hours_per_month must be declared (730 is the industry convention)")
			}

			if region := spec.GetRegion(); region != nil {
				if read := region.GetFromTable(); read != nil {
					if region.GetFromField() != "" {
						t.Error("region carries both from_field and from_table")
					}
					checkTableValue(t, "region", specDescriptor, spec, read, false)
				}
				if path := region.GetFromField(); path != "" {
					if _, err := specDescriptor.terminal(path); err != nil {
						t.Errorf("region from_field: %v", err)
					}
				} else if len(region.GetElseFromFields()) > 0 {
					t.Error("region carries else_from_fields without from_field")
				}
				if read := region.GetFromList(); read != nil {
					if region.GetFromField() != "" || region.GetFromTable() != nil || region.GetAssumption() != "" {
						t.Error("region carries from_list beside from_field, from_table or an assumption")
					}
					checkMessageList(t, "region from_list", specDescriptor, read.GetList(), read.GetFieldPath())
				}
				for _, path := range region.GetElseFromFields() {
					if _, err := specDescriptor.terminal(path); err != nil {
						t.Errorf("region else_from_fields: %v", err)
					}
				}
			}

			for i, refusal := range spec.GetRefusals() {
				if len(refusal.GetWhen()) == 0 {
					t.Errorf("refusal %d has no conditions -- an unconditional refusal means the kind should ship no derivation", i)
				}
				checkConditions(t, specDescriptor, refusal.GetWhen(), false)
				if strings.TrimSpace(refusal.GetReason()) == "" {
					t.Errorf("refusal %d has no reason -- the honest sentence is the point", i)
				}
			}

			// A derivation with no lines is legitimate exactly when it
			// derives the honest zero: a zero-commit kind whose
			// exclusions name the usage meters. Nothing at all derives
			// nothing.
			if len(spec.GetLines()) == 0 && len(spec.GetRefusals()) == 0 && len(spec.GetExclusions()) == 0 {
				t.Error("derivation declares no line rules, no refusals, and no exclusions -- what does it derive?")
			}
			for _, rule := range spec.GetLines() {
				checkLineRule(t, spec, specDescriptor, rule, meters, entries)
			}

			for i, refusal := range spec.GetAtMostRefusals() {
				if len(refusal.GetWhen()) == 0 {
					t.Errorf("at_most_refusal %d has no conditions -- a kind whose maximum is never known states no at_most_quantity", i)
				}
				checkConditions(t, specDescriptor, refusal.GetWhen(), false)
				if strings.TrimSpace(refusal.GetReason()) == "" {
					t.Errorf("at_most_refusal %d has no reason -- name what can grow", i)
				}
			}
			for _, rate := range spec.GetRates() {
				meter := strings.TrimSpace(rate.GetSkuMeter())
				if !meters[meter] {
					t.Errorf("rate sku_meter %q is not declared by the kind's cost.yaml", meter)
				}
				if strings.TrimSpace(rate.GetBasis()) == "" {
					t.Errorf("rate %q has no basis -- say what makes the charge accrue", meter)
				}
				checkConditions(t, specDescriptor, rate.GetAppliesWhen(), false)
				checkPrice(t, "rate "+meter, spec, specDescriptor, rate, entries)
			}

			for i, text := range spec.GetExclusions() {
				if strings.TrimSpace(text.GetText()) == "" {
					t.Errorf("exclusion %d has no text", i)
				}
				checkConditions(t, specDescriptor, text.GetAppliesWhen(), false)
			}
			for i, note := range spec.GetNotes() {
				if strings.TrimSpace(note.GetText()) == "" {
					t.Errorf("note %d has no text", i)
				}
				checkConditions(t, specDescriptor, note.GetAppliesWhen(), false)
			}
		})
	}
}

// checkLineRule verifies one rule's internal soundness. A rule with
// expand_over validates its paths against the ELEMENT descriptor -- the
// scope the engine hands every path at replay.
func checkLineRule(
	t *testing.T,
	spec *derivationv1.CatalogKindCostDerivationSpec,
	specDescriptor paths,
	rule *derivationv1.LineRule,
	meters map[string]bool,
	entries *pricebook.Book,
) {
	t.Helper()
	meter := strings.TrimSpace(rule.GetSkuMeter())
	if meter == "" {
		t.Error("line rule has no sku_meter")
	} else if !meters[meter] {
		t.Errorf("sku_meter %q is not declared by the kind's cost.yaml (baseline charges and cost drivers) -- a derivation cannot price an undeclared meter", meter)
	}

	// The scope the rule's VALUE-carrying paths resolve against: the
	// spec itself, or the expand_over field's element message.
	// applies_when always reads the root; element_applies_when reads
	// the element and is only legal on an expanded rule.
	scopeDescriptor := specDescriptor
	inExpansion := false
	if path := rule.GetExpandOver(); path != "" {
		terminal, err := specDescriptor.terminal(path)
		if err != nil {
			t.Errorf("line %q: expand_over: %v", meter, err)
			return
		}
		if !terminal.IsList() || terminal.IsMap() || terminal.Kind() != protoreflect.MessageKind {
			t.Errorf("line %q: expand_over %q is not a repeated message field", meter, path)
			return
		}
		scopeDescriptor = specDescriptor.at(terminal.Message())
		inExpansion = true
	}

	checkConditions(t, specDescriptor, rule.GetAppliesWhen(), false)
	if len(rule.GetElementAppliesWhen()) > 0 && !inExpansion {
		t.Errorf("line %q carries element_applies_when without expand_over -- there are no elements to filter", meter)
	}
	checkConditions(t, scopeDescriptor, rule.GetElementAppliesWhen(), inExpansion)

	if len(rule.GetQuantity()) == 0 && len(rule.GetAtMostQuantity()) == 0 {
		t.Errorf("line %q has no quantity factors", meter)
	}
	if hasBasis := strings.TrimSpace(rule.GetAtMostBasis()) != ""; hasBasis != (len(rule.GetAtMostQuantity()) > 0) {
		t.Errorf("line %q must carry at_most_quantity and at_most_basis together", meter)
	}
	for _, factor := range append(append([]*derivationv1.QuantityFactor{}, rule.GetQuantity()...), rule.GetAtMostQuantity()...) {
		switch f := factor.GetFactor().(type) {
		case *derivationv1.QuantityFactor_Constant:
			if !decimalPattern.MatchString(f.Constant) {
				t.Errorf("line %q: constant %q is not a plain decimal string", meter, f.Constant)
			}
		case *derivationv1.QuantityFactor_FieldValue:
			terminal, err := scopeDescriptor.terminal(f.FieldValue.GetFieldPath())
			if err != nil {
				t.Errorf("line %q: field_value: %v", meter, err)
			} else if terminal.IsList() || terminal.IsMap() {
				t.Errorf("line %q: field_value %q is not a scalar -- use count_of for repeated fields", meter, f.FieldValue.GetFieldPath())
			}
			if d := f.FieldValue.GetDefaultWhenUnset(); d != "" && !decimalPattern.MatchString(d) {
				t.Errorf("line %q: default_when_unset %q is not a plain decimal string", meter, d)
			}
		case *derivationv1.QuantityFactor_CountOf:
			checkCountable(t, meter, scopeDescriptor, f.CountOf)
		case *derivationv1.QuantityFactor_HoursInMonth:
			if !f.HoursInMonth {
				t.Errorf("line %q: hours_in_month must be true when used", meter)
			}
		case *derivationv1.QuantityFactor_SubtractBaseline:
			terminal, err := scopeDescriptor.terminal(f.SubtractBaseline.GetFieldPath())
			if err != nil {
				t.Errorf("line %q: subtract_baseline: %v", meter, err)
			} else if terminal.IsList() || terminal.IsMap() {
				t.Errorf("line %q: subtract_baseline %q is not a scalar", meter, f.SubtractBaseline.GetFieldPath())
			}
			baseline := f.SubtractBaseline.GetBaseline()
			if !decimalPattern.MatchString(baseline) {
				t.Errorf("line %q: subtract_baseline baseline %q is not a plain decimal string", meter, baseline)
			} else if allZeros(baseline) {
				t.Errorf("line %q: subtract_baseline baseline %q is zero -- a zero baseline is a plain field_value, not a subtraction", meter, baseline)
			}
		case *derivationv1.QuantityFactor_FromTable:
			checkTableValue(t, meter, scopeDescriptor, spec, f.FromTable, true)
		case *derivationv1.QuantityFactor_ZoneCount:
			if !decimalPattern.MatchString(f.ZoneCount.GetRegionalDefault()) || allZeros(f.ZoneCount.GetRegionalDefault()) {
				t.Errorf("line %q: zone_count regional_default %q is not a positive decimal string", meter, f.ZoneCount.GetRegionalDefault())
			}
			if _, err := scopeDescriptor.terminal(f.ZoneCount.GetLocationField()); err != nil {
				t.Errorf("line %q: zone_count location_field: %v", meter, err)
			}
			for _, zones := range f.ZoneCount.GetLists() {
				checkList(t, meter, scopeDescriptor, zones.GetFieldPath())
			}
		case *derivationv1.QuantityFactor_NamePart:
			if f.NamePart.GetPrefix() == "" || f.NamePart.GetDelimiter() == "" || f.NamePart.GetPosition() < 1 {
				t.Errorf("line %q: name_part needs a prefix, a delimiter and a position counted from 1", meter)
			}
			if terminal, err := scopeDescriptor.terminal(f.NamePart.GetFieldPath()); err != nil {
				t.Errorf("line %q: name_part: %v", meter, err)
			} else if terminal.IsList() || terminal.IsMap() {
				t.Errorf("line %q: name_part %q is not a scalar", meter, f.NamePart.GetFieldPath())
			}
		case *derivationv1.QuantityFactor_SumOfCounts:
			if len(f.SumOfCounts.GetCountOf()) == 0 {
				t.Errorf("line %q: sum_of_counts names no lists", meter)
			}
			for _, path := range f.SumOfCounts.GetCountOf() {
				checkCountable(t, meter, scopeDescriptor, path)
			}
			if included := f.SumOfCounts.GetIncluded(); included != "" && !decimalPattern.MatchString(included) {
				t.Errorf("line %q: sum_of_counts included %q is not a plain decimal string", meter, included)
			}
		default:
			t.Errorf("line %q has a quantity factor with no arm set", meter)
		}
	}

	// "without its Spot machines" is said of a charge that has only a maximum.
	if leftOut := rule.GetLeftOutNow(); leftOut != "" {
		if len(rule.GetQuantity()) > 0 {
			t.Errorf("line %q is in the figure for now, so left_out_now can't say it is missing", meter)
		}
		if leftOut != strings.Trim(leftOut, " .") {
			t.Errorf("line %q: left_out_now %q must read on from \"without\"", meter, leftOut)
		}
	}

	checkPrice(t, meter, spec, scopeDescriptor, rule, entries)
	if rule.GetAtMostPrice() != nil {
		if len(rule.GetAtMostQuantity()) == 0 {
			t.Errorf("line %q prices a ceiling it never states -- at_most_price needs at_most_quantity", meter)
		}
		ceiling := &derivationv1.RateRule{}
		if slug := rule.GetAtMostPriceSlug(); slug != "" {
			ceiling.Price = &derivationv1.RateRule_PriceSlug{PriceSlug: slug}
		} else {
			ceiling.Price = &derivationv1.RateRule_PriceLookup{PriceLookup: rule.GetAtMostPriceLookup()}
		}
		checkPrice(t, meter+" at most", spec, scopeDescriptor, ceiling, entries)
	}

	if strings.TrimSpace(rule.GetBasis()) == "" {
		t.Errorf("line %q has no basis -- the audit trail from manifest values to the quantity", meter)
	}
}

// pricedRule is any rule that names a price: a line or a usage rate.
type pricedRule interface {
	GetPriceSlug() string
	GetPriceLookup() *derivationv1.PriceLookup
}

// checkPrice verifies a rule names a price the book can resolve.
func checkPrice(t *testing.T, meter string, spec *derivationv1.CatalogKindCostDerivationSpec, scopeDescriptor paths, rule pricedRule, entries *pricebook.Book) {
	t.Helper()
	slug, lookup := rule.GetPriceSlug(), rule.GetPriceLookup()
	switch {
	case slug != "":
		if entries.Entry(slug) == nil {
			t.Errorf("line %q: price_slug %q resolves to no price book entry", meter, slug)
		}
	case lookup != nil:
		if strings.TrimSpace(lookup.GetServiceName()) == "" || strings.TrimSpace(lookup.GetPricingUnit()) == "" {
			t.Errorf("line %q: price_lookup must name service_name and pricing_unit", meter)
		}
		if len(lookup.GetAttributes()) == 0 {
			t.Errorf("line %q: price_lookup binds no attributes -- with nothing selecting the price, use price_slug", meter)
		}
		for _, binding := range lookup.GetAttributes() {
			if strings.TrimSpace(binding.GetKey()) == "" {
				t.Errorf("line %q: attribute binding has no key", meter)
			}
			switch value := binding.GetValue().(type) {
			case *derivationv1.AttributeBinding_Constant:
				if strings.TrimSpace(value.Constant) == "" {
					t.Errorf("line %q: attribute %q has an empty constant", meter, binding.GetKey())
				}
			case *derivationv1.AttributeBinding_FromField:
				if _, err := scopeDescriptor.terminal(value.FromField); err != nil {
					t.Errorf("line %q: attribute %q: %v", meter, binding.GetKey(), err)
				}
			case *derivationv1.AttributeBinding_FromTable:
				checkTableValue(t, meter, scopeDescriptor, spec, value.FromTable, false)
			default:
				t.Errorf("line %q: attribute %q carries neither constant nor from_field", meter, binding.GetKey())
			}
		}
	default:
		t.Errorf("line %q carries neither price_slug nor price_lookup", meter)
	}
}

// paths resolves a rule's paths against descriptors, in the document each
// path names.
type paths struct {
	current protoreflect.MessageDescriptor
	root    protoreflect.MessageDescriptor
	links   map[string]protoreflect.MessageDescriptor
}

func (p paths) at(element protoreflect.MessageDescriptor) paths {
	p.current = element
	return p
}

func (p paths) terminal(path string) (protoreflect.FieldDescriptor, error) {
	document, inner := costestimator.SplitPath(path)
	descriptor := p.links[document]
	switch document {
	case "":
		descriptor = p.current
	case "root":
		descriptor = p.root
	}
	if descriptor == nil {
		return nil, fmt.Errorf("path %q names no declared link", path)
	}
	return specpath.ResolvableTerminal(descriptor, inner)
}

var (
	linkName = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	bookOf   = map[string]*pricebook.Book{}
)

// books reads each provider's book once: it holds every size in every
// region.
func books(root, provider string) (*pricebook.Book, error) {
	if book := bookOf[provider]; book != nil {
		return book, nil
	}
	book, err := pricebook.Read(root, provider)
	bookOf[provider] = book
	return book, err
}

// newPaths checks the derivation's links and returns the documents its
// paths may read.
func newPaths(t *testing.T, root protoreflect.MessageDescriptor, spec *derivationv1.CatalogKindCostDerivationSpec) paths {
	t.Helper()
	p := paths{current: root, root: root, links: map[string]protoreflect.MessageDescriptor{}}
	links, err := PresetLinks(spec)
	if err != nil {
		t.Fatal(err)
	}
	for _, link := range spec.GetLinks() {
		name := link.GetName()
		if !linkName.MatchString(name) || name == "root" || p.links[name] != nil {
			t.Errorf("link name %q is malformed, taken or reserved", name)
		}
		p.links[name] = links[name].Descriptor()
		via, err := specpath.ResolvableTerminal(root, link.GetViaField())
		if err != nil {
			t.Errorf("link %q via_field: %v", name, err)
		} else if !isReferenceCapable(via) {
			t.Errorf("link %q via_field %q is not a value-or-reference field", name, link.GetViaField())
		}
	}
	return p
}

func checkTables(t *testing.T, spec *derivationv1.CatalogKindCostDerivationSpec) {
	t.Helper()
	names := map[string]bool{}
	for _, table := range spec.GetTables() {
		name := table.GetName()
		if name == "" || names[name] {
			t.Errorf("table name %q is empty or declared twice", name)
		}
		names[name] = true
		if len(table.GetRows()) == 0 {
			t.Errorf("table %q has no rows", name)
			continue
		}
		bands := table.GetRows()[0].GetUpTo() != ""
		columns := table.GetRows()[0].GetValues()
		matched := map[string]bool{}
		var previous *big.Rat
		for i, row := range table.GetRows() {
			if (row.GetUpTo() != "") != bands || (len(row.GetMatch()) > 0) == bands {
				t.Errorf("table %q row %d: a table is all match or all up_to", name, i)
			}
			for _, match := range row.GetMatch() {
				if matched[match] {
					t.Errorf("table %q answers %q twice", name, match)
				}
				matched[match] = true
			}
			if bands {
				limit, ok := new(big.Rat).SetString(row.GetUpTo())
				if !ok || !decimalPattern.MatchString(row.GetUpTo()) {
					t.Errorf("table %q: up_to %q is not a plain decimal string", name, row.GetUpTo())
					continue
				}
				if previous != nil && limit.Cmp(previous) <= 0 {
					t.Errorf("table %q: up_to %q is not above the band before it", name, row.GetUpTo())
				}
				previous = limit
			}
			if len(row.GetValues()) != len(columns) {
				t.Errorf("table %q row %d carries other columns than the first", name, i)
			}
			for column := range columns {
				if row.GetValues()[column] == "" {
					t.Errorf("table %q row %d has no %q", name, i, column)
				}
			}
		}
	}
}

func checkTableValue(t *testing.T, where string, scope paths, spec *derivationv1.CatalogKindCostDerivationSpec, read *derivationv1.TableValue, numeric bool) {
	t.Helper()
	terminal, err := scope.terminal(read.GetFieldPath())
	if err != nil {
		t.Errorf("%s: table %q: %v", where, read.GetTable(), err)
	} else if terminal.IsList() || terminal.IsMap() {
		t.Errorf("%s: table %q: %q is not a scalar", where, read.GetTable(), read.GetFieldPath())
	}
	for _, table := range spec.GetTables() {
		if table.GetName() != read.GetTable() {
			continue
		}
		for _, row := range table.GetRows() {
			value := row.GetValues()[read.GetColumn()]
			if value == "" {
				t.Errorf("%s: table %q has no column %q", where, read.GetTable(), read.GetColumn())
				return
			}
			if numeric && !decimalPattern.MatchString(value) {
				t.Errorf("%s: table %q column %q holds %q, not a plain decimal", where, read.GetTable(), read.GetColumn(), value)
			}
		}
		return
	}
	t.Errorf("%s: no table is named %q", where, read.GetTable())
}

// checkMessageList verifies a repeated message field and a path inside its
// elements.
func checkMessageList(t *testing.T, where string, scope paths, list, field string) {
	t.Helper()
	terminal, err := scope.terminal(list)
	switch {
	case err != nil:
		t.Errorf("%s: %v", where, err)
	case !terminal.IsList() || terminal.Message() == nil:
		t.Errorf("%s: %q is not a repeated message field", where, list)
	default:
		if _, err := scope.at(terminal.Message()).terminal(field); err != nil {
			t.Errorf("%s: %v", where, err)
		}
	}
}

// checkCountable verifies a path names something with a number of entries.
func checkCountable(t *testing.T, meter string, scope paths, path string) {
	t.Helper()
	terminal, err := scope.terminal(path)
	if err != nil {
		t.Errorf("line %q: %v", meter, err)
	} else if !terminal.IsList() && !terminal.IsMap() {
		t.Errorf("line %q: %q is not a list or a map", meter, path)
	}
}

func checkList(t *testing.T, meter string, scope paths, path string) {
	t.Helper()
	terminal, err := scope.terminal(path)
	if err != nil {
		t.Errorf("line %q: %v", meter, err)
	} else if !terminal.IsList() {
		t.Errorf("line %q: %q is not a repeated field", meter, path)
	}
}

// checkConditions verifies each condition names a resolvable path, an op,
// and the comparand exactly when the op compares. Comparisons on
// value-or-reference wrapper fields are refused outright: the engine
// compares only the literal arm, so a manifest wiring the field by
// reference would silently compare against "" -- an unknowable value must
// never steer a comparison. Presence ops on wrappers are well-defined
// (either arm populated reads set) and stay legal.
//
// A condition with any_element_of validates its field_path against the
// named repeated message field's ELEMENT descriptor -- the scope the
// engine reads it against. inExpansion refuses any_element_of inside an
// expanded rule: there the conditions already read the current element.
func checkConditions(t *testing.T, specDescriptor paths, conditions []*derivationv1.Condition, inExpansion bool) {
	t.Helper()
	for _, condition := range conditions {
		scopeDescriptor := specDescriptor
		if listPath := condition.GetAnyElementOf(); listPath != "" {
			if inExpansion {
				t.Errorf("condition: any_element_of %q inside an expanded rule -- the conditions already read the current element", listPath)
				continue
			}
			listTerminal, err := specDescriptor.terminal(listPath)
			if err != nil {
				t.Errorf("condition: any_element_of %q: %v", listPath, err)
				continue
			}
			if !listTerminal.IsList() || listTerminal.IsMap() || listTerminal.Kind() != protoreflect.MessageKind {
				t.Errorf("condition: any_element_of %q is not a repeated message field", listPath)
				continue
			}
			scopeDescriptor = specDescriptor.at(listTerminal.Message())
		}
		terminal, err := scopeDescriptor.terminal(condition.GetFieldPath())
		if err != nil {
			t.Errorf("condition: %v", err)
			continue
		}
		switch condition.GetOp() {
		case derivationv1.Condition_equals, derivationv1.Condition_not_equals:
			if condition.GetValue() == "" {
				t.Errorf("condition on %q compares against an empty value -- use is_unset for absence", condition.GetFieldPath())
			}
			if isReferenceCapable(terminal) {
				t.Errorf("condition on %q compares a value-or-reference field -- a referenced value is unknowable at estimate time; restructure the rule or use a presence op", condition.GetFieldPath())
			}
		case derivationv1.Condition_starts_with:
			if condition.GetValue() == "" {
				t.Errorf("condition on %q is a starts_with but carries no prefix -- an empty prefix would match everything", condition.GetFieldPath())
			}
			if isReferenceCapable(terminal) {
				t.Errorf("condition on %q prefix-matches a value-or-reference field -- a referenced value is unknowable at estimate time; restructure the rule or use a presence op", condition.GetFieldPath())
			}
		case derivationv1.Condition_is_set, derivationv1.Condition_is_unset:
			if condition.GetValue() != "" {
				t.Errorf("condition on %q is a presence check but carries value %q", condition.GetFieldPath(), condition.GetValue())
			}
		default:
			t.Errorf("condition on %q has no op", condition.GetFieldPath())
		}
	}
}

// allZeros reports whether a decimal string parses to zero ("0", "0.0").
func allZeros(decimal string) bool {
	for _, r := range decimal {
		if r != '0' && r != '.' {
			return false
		}
	}
	return true
}

// isReferenceCapable reports whether a field is the value-or-reference
// wrapper shape: a non-repeated message carrying a scalar `value` field
// beside at least one reference arm.
func isReferenceCapable(field protoreflect.FieldDescriptor) bool {
	if field.IsList() || field.IsMap() || field.Kind() != protoreflect.MessageKind {
		return false
	}
	value := field.Message().Fields().ByName("value")
	if value == nil || value.Kind() == protoreflect.MessageKind || value.IsList() || value.IsMap() {
		return false
	}
	return field.Message().Fields().Len() > 1
}

// declaredMeters collects the sku_meter vocabulary a kind's cost
// profile declares across baseline charges and cost drivers.
func declaredMeters(profile *costprofilev1.CatalogKindCostProfile) map[string]bool {
	meters := map[string]bool{}
	for _, charge := range profile.GetSpec().GetBaselineCharges() {
		meters[strings.TrimSpace(charge.GetSkuMeter())] = true
	}
	for _, driver := range profile.GetSpec().GetCostDrivers() {
		meters[strings.TrimSpace(driver.GetSkuMeter())] = true
	}
	return meters
}

// kindProvider locates the provider directory a kind lives under.
func kindProvider(t *testing.T, repoRoot, kindDir string) string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(repoRoot, "catalog", "*", kindDir))
	if err != nil || len(matches) == 0 {
		t.Fatalf("cost derivation names kind %q, which exists nowhere under catalog/", kindDir)
	}
	if len(matches) > 1 {
		t.Fatalf("kind %q exists under multiple providers: %v", kindDir, matches)
	}
	return filepath.Base(filepath.Dir(matches[0]))
}

// kindSpecDescriptor resolves a kind directory name to its kind's spec
// message descriptor via the kind registry.
func kindSpecDescriptor(t *testing.T, kindDir string) protoreflect.MessageDescriptor {
	t.Helper()
	kind := catalogkindreflect.KindFromString(kindDir)
	apiMessage, err := catalogkindreflect.NewInstance(kind)
	if err != nil {
		t.Fatalf("NewInstance(%s): %v", kindDir, err)
	}
	specField := apiMessage.ProtoReflect().Descriptor().Fields().ByName("spec")
	if specField == nil || specField.Kind() != protoreflect.MessageKind {
		t.Fatalf("%s has no spec message field", apiMessage.ProtoReflect().Descriptor().FullName())
	}
	return specField.Message()
}

// repoRoot walks up from this test file to the directory containing go.mod.
func repoRoot(t *testing.T) string {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	dir := filepath.Dir(thisFile)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found walking up from test file")
		}
		dir = parent
	}
}
