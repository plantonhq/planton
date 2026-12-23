package costestimator

import (
	"errors"
	"fmt"
	"math/big"
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"

	derivationv1 "github.com/plantonhq/planton/finops/catalogkindcostderivation/v1"
	"github.com/plantonhq/planton/pkg/specpath"
)

// Links are the specs of the resources a derivation links, by link name. A
// link that is absent could not be read, and every figure needing it is
// refused. A link that is present with a field unset was read, and the
// field is unset.
type Links map[string]protoreflect.Message

// scope is what a path reads from: the current message, the spec it
// belongs to, and the linked specs.
type scope struct {
	current protoreflect.Message
	root    protoreflect.Message
	links   Links
	spec    *derivationv1.CatalogKindCostDerivationSpec
}

func (s scope) at(element protoreflect.Message) scope {
	s.current = element
	return s
}

// refused carries a refusal up through the evaluator as an error; the
// entry points turn it back with asRefusal.
type refused struct{ reason string }

func (r *refused) Error() string { return r.reason }

func refuse(format string, args ...any) error {
	return &refused{reason: fmt.Sprintf(format, args...)}
}

// asRefusal separates a refusal from an error in the derivation itself.
func asRefusal(err error) (*Refusal, error) {
	var r *refused
	if errors.As(err, &r) {
		return &Refusal{Reason: r.reason}, nil
	}
	return nil, err
}

// SplitPath separates the document a path names ("root", a link's name, or
// "" for the current scope) from the path inside it.
func SplitPath(path string) (document, inner string) {
	if !strings.HasPrefix(path, "$") {
		return "", path
	}
	document, inner, _ = strings.Cut(path[1:], ".")
	return document, inner
}

// resolve reads a path from the document it names.
func (s scope) resolve(path string) (specpath.Resolved, error) {
	document, inner := SplitPath(path)
	switch document {
	case "":
		return specpath.Resolve(s.current, inner)
	case "root":
		return specpath.Resolve(s.root, inner)
	}
	if linked := s.links[document]; linked != nil {
		return specpath.Resolve(linked, inner)
	}
	for _, link := range s.spec.GetLinks() {
		if link.GetName() == document {
			return specpath.Resolved{}, refuse(
				"the price depends on the %s that %q points at, and its settings can't be read here",
				link.GetKind(), link.GetViaField())
		}
	}
	return specpath.Resolved{}, fmt.Errorf("path %q names no declared link", path)
}

// unreadableSize refuses a size typed in a manifest that is no number. The
// rules are fine; only this configuration can't be priced.
func unreadableSize(path, text string) error {
	return refuse("%q is set to %q, which can't be read as a size", path, text)
}

// count is how many elements a list, or entries a map, holds.
func (s scope) count(path string) (int, error) {
	resolved, err := s.resolve(path)
	if err != nil {
		return 0, err
	}
	switch {
	case !resolved.Field.IsList() && !resolved.Field.IsMap():
		return 0, fmt.Errorf("%q is not a list or a map", path)
	case !resolved.Value.IsValid():
		return 0, nil
	case resolved.Field.IsMap():
		return resolved.Value.Map().Len(), nil
	}
	return resolved.Value.List().Len(), nil
}

// names reads a path to a list of scalars.
func (s scope) names(path string) ([]string, error) {
	resolved, err := s.resolve(path)
	if err != nil {
		return nil, err
	}
	if !resolved.Field.IsList() {
		return nil, fmt.Errorf("%q is not a repeated field", path)
	}
	if !resolved.Value.IsValid() {
		return nil, nil
	}
	list := resolved.Value.List()
	var names []string
	for i := 0; i < list.Len(); i++ {
		text, err := renderScalar(resolved.Field, list.Get(i))
		if err != nil {
			return nil, err
		}
		names = append(names, text)
	}
	return names, nil
}

// text reads a path to a single value.
func (s scope) text(path string) (string, error) {
	resolved, err := s.resolve(path)
	if err != nil {
		return "", err
	}
	if resolved.Field.IsList() || resolved.Field.IsMap() {
		return "", fmt.Errorf("%q is not a scalar", path)
	}
	return settingText(resolved)
}

// knownText is text, refusing a value that comes from another resource:
// it is set, and only that resource knows it.
func (s scope) knownText(path string) (string, error) {
	text, err := s.text(path)
	if err != nil || text != "" {
		return text, err
	}
	resolved, err := s.resolve(path)
	if err != nil {
		return "", err
	}
	if resolved.Present && resolved.Field.Kind() == protoreflect.MessageKind && wrapperCarriesReference(resolved.Value) {
		return "", refuse("%q comes from another resource, so the price it selects can't be known here", path)
	}
	return "", nil
}

// tableValue reads one column of a table, in the row a field picks.
func (s scope) tableValue(read *derivationv1.TableValue) (string, error) {
	text, err := s.knownText(read.GetFieldPath())
	if err != nil {
		return "", fmt.Errorf("table %q: %w", read.GetTable(), err)
	}
	if text == "" {
		text = read.GetDefaultWhenUnset()
	}
	if text == "" {
		return "", refuse("%q is unset -- nothing selects the price", read.GetFieldPath())
	}

	for _, table := range s.spec.GetTables() {
		if table.GetName() != read.GetTable() {
			continue
		}
		row, err := tableRow(table, text, read)
		if err != nil {
			return "", err
		}
		if row == nil {
			return "", refuse("no price is known for %q set to %s", read.GetFieldPath(), text)
		}
		value, ok := row.GetValues()[read.GetColumn()]
		if !ok {
			return "", fmt.Errorf("table %q has no column %q", read.GetTable(), read.GetColumn())
		}
		return value, nil
	}
	return "", fmt.Errorf("no table is named %q", read.GetTable())
}

func tableRow(table *derivationv1.ValueTable, text string, read *derivationv1.TableValue) (*derivationv1.ValueRow, error) {
	var size *big.Rat
	for _, row := range table.GetRows() {
		if row.GetUpTo() == "" {
			for _, match := range row.GetMatch() {
				if match == text {
					return row, nil
				}
			}
			continue
		}
		if size == nil {
			var ok bool
			if size, ok = parseSize(text, read.GetSizeUnit()); !ok {
				return nil, unreadableSize(read.GetFieldPath(), text)
			}
		}
		limit, ok := parseDecimal(row.GetUpTo())
		if !ok {
			return nil, fmt.Errorf("table %q: up_to %q is not a plain decimal string", table.GetName(), row.GetUpTo())
		}
		if size.Cmp(limit) <= 0 {
			return row, nil
		}
	}
	return nil, nil
}

var memorySuffixes = []struct {
	suffix string
	bytes  int64
}{
	{"Ti", 1 << 40}, {"Gi", 1 << 30}, {"Mi", 1 << 20}, {"Ki", 1 << 10},
	{"T", 1e12}, {"G", 1e9}, {"M", 1e6}, {"k", 1e3}, {"", 1},
}

// parseSize reads a number, or a Kubernetes quantity in the unit asked
// for, exactly.
func parseSize(text string, unit derivationv1.SizeUnit) (*big.Rat, bool) {
	switch unit {
	case derivationv1.SizeUnit_cpu_cores:
		if milli, found := strings.CutSuffix(text, "m"); found {
			value, ok := parseDecimal(milli)
			if !ok {
				return nil, false
			}
			return value.Mul(value, big.NewRat(1, 1000)), true
		}
	case derivationv1.SizeUnit_memory_gib:
		for _, candidate := range memorySuffixes {
			number, found := strings.CutSuffix(text, candidate.suffix)
			if !found {
				continue
			}
			value, ok := parseDecimal(number)
			if !ok {
				return nil, false
			}
			return value.Mul(value, big.NewRat(candidate.bytes, 1<<30)), true
		}
	}
	return parseDecimal(text)
}

// zoneCount counts the zones a per-zone size is multiplied by.
func (s scope) zoneCount(count *derivationv1.ZoneCount) (*big.Rat, error) {
	for _, zones := range count.GetLists() {
		names, err := s.names(zones.GetFieldPath())
		if err != nil {
			return nil, err
		}
		distinct := map[string]bool{}
		for _, name := range names {
			distinct[name] = true
		}
		if len(distinct) == 0 {
			continue
		}
		if zones.GetAddsToLocationZone() {
			location, err := s.text(count.GetLocationField())
			if err != nil {
				return nil, err
			}
			if zoneToRegion(location) != location {
				distinct[location] = true
			}
		}
		return big.NewRat(int64(len(distinct)), 1), nil
	}
	location, err := s.text(count.GetLocationField())
	if err != nil {
		return nil, err
	}
	switch {
	case location == "":
		return nil, refuse("%q is unset, so the number of zones can't be known", count.GetLocationField())
	case zoneToRegion(location) != location:
		return big.NewRat(1, 1), nil
	}
	zones, ok := parseDecimal(count.GetRegionalDefault())
	if !ok {
		return nil, fmt.Errorf("regional_default %q is not a plain decimal string", count.GetRegionalDefault())
	}
	return zones, nil
}

// namePart reads a number written inside a name.
func (s scope) namePart(read *derivationv1.NamePart) (*big.Rat, error) {
	name, err := s.knownText(read.GetFieldPath())
	if err != nil {
		return nil, err
	}
	if name == "" {
		return nil, refuse("%q is unset, so the size it names can't be known", read.GetFieldPath())
	}
	rest, found := strings.CutPrefix(name, read.GetPrefix())
	parts := strings.Split(rest, read.GetDelimiter())
	if position := int(read.GetPosition()); found && position >= 1 && position <= len(parts) {
		if number, ok := parseDecimal(parts[position-1]); ok {
			return number, nil
		}
	}
	return nil, refuse("no price is known for %q set to %s", read.GetFieldPath(), name)
}

// regionFromList reads the one region every element of a list is in.
func (s scope) regionFromList(read *derivationv1.RegionFromList, zoneNames bool) (string, error) {
	resolved, err := s.resolve(read.GetList())
	if err != nil {
		return "", err
	}
	if !resolved.Field.IsList() || resolved.Field.Kind() != protoreflect.MessageKind {
		return "", fmt.Errorf("%q is not a repeated message field", read.GetList())
	}
	region := ""
	if resolved.Value.IsValid() {
		list := resolved.Value.List()
		for i := 0; i < list.Len(); i++ {
			element := s
			element.current = list.Get(i).Message()
			text, err := element.knownText(read.GetFieldPath())
			if err != nil {
				return "", err
			}
			if text == "" {
				return "", refuse("%q is unset in %q, so the region that sets the price can't be known", read.GetFieldPath(), read.GetList())
			}
			if zoneNames {
				text = zoneToRegion(text)
			}
			if region != "" && region != text {
				return "", refuse("%q are in different regions (%s and %s), and each region has its own prices", read.GetList(), region, text)
			}
			region = text
		}
	}
	if region == "" {
		return "", refuse("%q is empty, so the region that sets the price can't be known", read.GetList())
	}
	return region, nil
}

// sumOfCounts adds up several lists less the included allotment.
func (s scope) sumOfCounts(sum *derivationv1.SumOfCounts) (*big.Rat, error) {
	total := new(big.Rat)
	for _, path := range sum.GetCountOf() {
		count, err := s.count(path)
		if err != nil {
			return nil, err
		}
		total.Add(total, big.NewRat(int64(count), 1))
	}
	if sum.GetIncluded() != "" {
		included, ok := parseDecimal(sum.GetIncluded())
		if !ok {
			return nil, fmt.Errorf("included %q is not a plain decimal string", sum.GetIncluded())
		}
		total.Sub(total, included)
	}
	if total.Sign() < 0 {
		return new(big.Rat), nil
	}
	return total, nil
}
