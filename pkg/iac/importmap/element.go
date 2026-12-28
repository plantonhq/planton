package importmap

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	kindv1 "github.com/plantonhq/planton/iac/catalogkindimportmap/v1"
)

// ConnectionFacts names the facts of a connection that from_connection may
// read, per provider. A fact is a property of the connected account (the
// project or subscription a deploy runs in), never of one resource.
var ConnectionFacts = map[string][]string{
	"gcp":   {"project_id"},
	"azure": {"subscription_id"},
}

// patterns caches compiled ImportValuePattern expressions.
var patterns sync.Map

func compilePattern(expr string) (*regexp.Regexp, error) {
	if cached, ok := patterns.Load(expr); ok {
		return cached.(*regexp.Regexp), nil
	}
	re, err := regexp.Compile(expr)
	if err != nil {
		return nil, err
	}
	patterns.Store(expr, re)
	return re, nil
}

// ValidatePattern checks that an ImportValuePattern compiles and names one
// of its own groups.
func ValidatePattern(p *kindv1.ImportValuePattern) error {
	if p == nil || p.GetPattern() == "" {
		return fmt.Errorf("empty pattern")
	}
	re, err := compilePattern(p.GetPattern())
	if err != nil {
		return fmt.Errorf("pattern %q: %v", p.GetPattern(), err)
	}
	if p.GetGroup() == "" || re.SubexpIndex(p.GetGroup()) < 0 {
		return fmt.Errorf("pattern %q has no group named %q", p.GetPattern(), p.GetGroup())
	}
	return nil
}

// ValidateAdoptable refuses a value a person adopting a resource made
// elsewhere could never give: every derivation reads only what a Planton
// deploy produced (ClearedByAdoption), and no where_to_find tells the person
// where to read it from their cloud. A value with no derivations at all is
// the same case.
func ValidateAdoptable(v *kindv1.ImportValue) error {
	if v.GetWhereToFind() != "" {
		return nil
	}
	for _, d := range v.GetDerivations() {
		if !ClearedByAdoption(d) {
			return nil
		}
	}
	if len(v.GetDerivations()) == 0 {
		return fmt.Errorf("value %q has no derivations and no where_to_find", v.GetName())
	}
	return fmt.Errorf("value %q comes only from what a Planton deploy produced; give where_to_find so a person can fill it from their cloud", v.GetName())
}

// patternGroup returns the named group's match of p over value, or "".
func patternGroup(p *kindv1.ImportValuePattern, value string) string {
	if p == nil || value == "" {
		return ""
	}
	groups := patternGroups(p.GetPattern(), value)
	return groups[p.GetGroup()]
}

// patternGroups returns every named group's match of expr over value.
func patternGroups(expr, value string) map[string]string {
	re, err := compilePattern(expr)
	if err != nil {
		return nil
	}
	m := re.FindStringSubmatch(value)
	if m == nil {
		return nil
	}
	out := map[string]string{}
	for i, name := range re.SubexpNames() {
		if name != "" && i < len(m) {
			out[name] = m[i]
		}
	}
	return out
}

func applyTransform(t *kindv1.ImportValueTransform, value string) string {
	if t == nil || value == "" {
		return value
	}
	switch kind := t.GetKind().(type) {
	case *kindv1.ImportValueTransform_LastPathSegment:
		if kind.LastPathSegment {
			trimmed := strings.TrimRight(value, "/")
			return trimmed[strings.LastIndex(trimmed, "/")+1:]
		}
	case *kindv1.ImportValueTransform_Pattern:
		return patternGroup(kind.Pattern, value)
	}
	return value
}

// pathSegment is one field of a FromSpecElement path and its selector.
type pathSegment struct {
	field string
	// selector is empty for a singular field; otherwise either a reference
	// ("$index", "$key", "$<group>") naming a list position, or
	// "<field>=<reference>" naming the element whose field equals it.
	selector string
}

var pathSegmentPattern = regexp.MustCompile(`^([a-z][a-z0-9_]*)(?:\[([^\]]+)\])?$`)

func parseElementPath(path string) ([]pathSegment, error) {
	if path == "" {
		return nil, fmt.Errorf("empty path")
	}
	var segments []pathSegment
	for _, raw := range strings.Split(path, ".") {
		m := pathSegmentPattern.FindStringSubmatch(raw)
		if m == nil {
			return nil, fmt.Errorf("segment %q is not <field> or <field>[<selector>]", raw)
		}
		segments = append(segments, pathSegment{field: m[1], selector: m[2]})
	}
	return segments, nil
}

// selectorParts splits a selector into the element field it matches (empty
// for a list position) and its reference.
func selectorParts(selector string) (matchField, reference string) {
	if i := strings.Index(selector, "="); i >= 0 {
		return selector[:i], selector[i+1:]
	}
	return "", selector
}

// elementRefs holds what a path's references resolve to for one address.
type elementRefs struct {
	index    int
	hasIndex bool
	key      string
	groups   map[string]string
}

func (r elementRefs) value(reference string) (string, bool) {
	switch {
	case reference == "$index":
		if !r.hasIndex {
			return "", false
		}
		return strconv.Itoa(r.index), true
	case reference == "$key":
		return r.key, r.key != ""
	case strings.HasPrefix(reference, "$"):
		v, ok := r.groups[strings.TrimPrefix(reference, "$")]
		return v, ok && v != ""
	}
	return "", false
}

// specElementValue reads one value from the spec through a FromSpecElement
// path for the enumerated address, then applies its transform. Any miss
// resolves to "", as every derivation does.
func specElementValue(spec proto.Message, source *kindv1.FromSpecElement, rctx ResolveContext) string {
	if spec == nil || source == nil {
		return ""
	}
	segments, err := parseElementPath(source.GetPath())
	if err != nil {
		return ""
	}
	refs := elementRefs{index: rctx.AddressIndex, hasIndex: rctx.HasAddressIndex, key: rctx.AddressKey}
	if source.GetKeyPattern() != nil {
		refs.groups = patternGroups(source.GetKeyPattern().GetPattern(), rctx.AddressKey)
	}
	current := spec.ProtoReflect()
	for i, segment := range segments {
		field := current.Descriptor().Fields().ByName(protoreflect.Name(segment.field))
		if field == nil || field.IsMap() {
			return ""
		}
		last := i == len(segments)-1
		var value protoreflect.Value
		var kind = field.Kind()
		if field.IsList() {
			element, ok := selectElement(current.Get(field).List(), field, segment.selector, refs)
			if !ok {
				return ""
			}
			value = element
		} else {
			if segment.selector != "" {
				return ""
			}
			value = current.Get(field)
		}
		isMessage := kind == protoreflect.MessageKind || kind == protoreflect.GroupKind
		if last {
			if isMessage {
				return ""
			}
			return applyTransform(source.GetTransform(), scalarString(field, value))
		}
		if !isMessage {
			return ""
		}
		current = value.Message()
	}
	return ""
}

func selectElement(list protoreflect.List, field protoreflect.FieldDescriptor, selector string, refs elementRefs) (protoreflect.Value, bool) {
	matchField, reference := selectorParts(selector)
	want, ok := refs.value(reference)
	if !ok {
		return protoreflect.Value{}, false
	}
	if matchField == "" {
		position, err := strconv.Atoi(want)
		if err != nil || position < 0 || position >= list.Len() {
			return protoreflect.Value{}, false
		}
		return list.Get(position), true
	}
	if field.Kind() != protoreflect.MessageKind {
		return protoreflect.Value{}, false
	}
	for i := 0; i < list.Len(); i++ {
		element := list.Get(i).Message()
		match := element.Descriptor().Fields().ByName(protoreflect.Name(matchField))
		if match == nil || match.IsList() || match.IsMap() {
			return protoreflect.Value{}, false
		}
		if scalarString(match, element.Get(match)) == want {
			return list.Get(i), true
		}
	}
	return protoreflect.Value{}, false
}

// ValidateSpecElement checks a FromSpecElement against the kind's spec
// message: every field exists, every repeated field (and only those) has a
// selector, every group a selector names is a group of key_pattern, every
// matched field is a scalar of the element, and the leaf is a scalar.
func ValidateSpecElement(spec protoreflect.MessageDescriptor, source *kindv1.FromSpecElement) error {
	segments, err := parseElementPath(source.GetPath())
	if err != nil {
		return err
	}
	var groups map[string]bool
	if source.GetKeyPattern() != nil {
		if err := ValidatePattern(&kindv1.ImportValuePattern{Pattern: source.GetKeyPattern().GetPattern(), Group: firstGroup(source.GetKeyPattern().GetPattern())}); err != nil {
			return fmt.Errorf("key_pattern: %v", err)
		}
		re, _ := compilePattern(source.GetKeyPattern().GetPattern())
		groups = map[string]bool{}
		for _, name := range re.SubexpNames() {
			if name != "" {
				groups[name] = true
			}
		}
	}
	if t := source.GetTransform(); t != nil {
		if p := t.GetPattern(); p != nil {
			if err := ValidatePattern(p); err != nil {
				return fmt.Errorf("transform: %v", err)
			}
		}
	}
	current := spec
	for i, segment := range segments {
		field := current.Fields().ByName(protoreflect.Name(segment.field))
		if field == nil {
			return fmt.Errorf("no field %q on %s", segment.field, current.FullName())
		}
		if field.IsMap() {
			return fmt.Errorf("segment %q is a map, which a path cannot enter", segment.field)
		}
		if field.IsList() != (segment.selector != "") {
			if field.IsList() {
				return fmt.Errorf("repeated field %q needs a selector", segment.field)
			}
			return fmt.Errorf("singular field %q takes no selector", segment.field)
		}
		isMessage := field.Kind() == protoreflect.MessageKind || field.Kind() == protoreflect.GroupKind
		if segment.selector != "" {
			matchField, reference := selectorParts(segment.selector)
			switch {
			case reference == "$index", reference == "$key":
			case strings.HasPrefix(reference, "$") && groups[strings.TrimPrefix(reference, "$")]:
			default:
				return fmt.Errorf("selector %q: reference %q is not $index, $key or a group of key_pattern", segment.selector, reference)
			}
			if matchField != "" {
				if !isMessage {
					return fmt.Errorf("selector %q matches a field, but %q holds scalars", segment.selector, segment.field)
				}
				match := field.Message().Fields().ByName(protoreflect.Name(matchField))
				if match == nil || match.IsList() || match.IsMap() || match.Kind() == protoreflect.MessageKind {
					return fmt.Errorf("selector %q: %q is not a scalar field of %s", segment.selector, matchField, field.Message().FullName())
				}
			}
		}
		if i == len(segments)-1 {
			if isMessage {
				return fmt.Errorf("leaf %q is a message, not a scalar", segment.field)
			}
			return nil
		}
		if !isMessage {
			return fmt.Errorf("segment %q is a scalar but the path continues", segment.field)
		}
		current = field.Message()
	}
	return nil
}

func firstGroup(expr string) string {
	re, err := compilePattern(expr)
	if err != nil {
		return ""
	}
	for _, name := range re.SubexpNames() {
		if name != "" {
			return name
		}
	}
	return ""
}

var tfResourcePattern = regexp.MustCompile(`(?m)^resource\s+"([a-z0-9_]+)"\s+"([A-Za-z0-9_-]+)"`)

// ModuleResourceTypes returns the distinct resource types an OpenTofu
// module declares at its top level, and the logical names of those
// resources, read from the module directory's .tf files.
func ModuleResourceTypes(moduleDir string) ([]string, map[string]bool, error) {
	entries, err := os.ReadDir(moduleDir)
	if err != nil {
		return nil, nil, err
	}
	seen := map[string]bool{}
	names := map[string]bool{}
	var types []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".tf") {
			continue
		}
		content, err := os.ReadFile(filepath.Join(moduleDir, entry.Name()))
		if err != nil {
			return nil, nil, err
		}
		for _, match := range tfResourcePattern.FindAllStringSubmatch(string(content), -1) {
			if !seen[match[1]] {
				seen[match[1]] = true
				types = append(types, match[1])
			}
			names[match[2]] = true
		}
	}
	return types, names, nil
}

// ParseTofuAddressIndex returns the numeric count index of an enumerated
// address (`aws_x.main[2]` gives 2). A for_each key or no index gives
// ok=false.
func ParseTofuAddressIndex(address string) (int, bool) {
	m := tofuAddressIndexPattern.FindStringSubmatch(address)
	if m == nil {
		return 0, false
	}
	index, err := strconv.Atoi(m[1])
	return index, err == nil
}

var tofuAddressIndexPattern = regexp.MustCompile(`^[a-z0-9_]+\.[A-Za-z0-9_-]+\[(\d+)\]$`)

// ParseID reads placeholder values back out of a rendered import ID by
// matching it against its id_format: the inverse of RenderID. Each
// placeholder matches the shortest text that lets the whole ID match. An
// ID that does not match the format yields nil.
func ParseID(idFormat, id string) map[string]string {
	if idFormat == "" || id == "" {
		return nil
	}
	var expr strings.Builder
	expr.WriteString("^")
	rest := idFormat
	for rest != "" {
		if loc := segmentGroupPattern.FindStringSubmatchIndex(rest); loc != nil && loc[0] == 0 {
			prefix, name, suffix := rest[loc[2]:loc[3]], rest[loc[4]:loc[5]], rest[loc[6]:loc[7]]
			expr.WriteString("(?:" + regexp.QuoteMeta(prefix) + "(?P<" + name + ">.+?)" + regexp.QuoteMeta(suffix) + ")?")
			rest = rest[loc[1]:]
			continue
		}
		if loc := placeholderPattern.FindStringSubmatchIndex(rest); loc != nil && loc[0] == 0 {
			name, optional := rest[loc[2]:loc[3]], loc[4] >= 0 && rest[loc[4]:loc[5]] == "?"
			if optional {
				expr.WriteString("(?P<" + name + ">.*?)")
			} else {
				expr.WriteString("(?P<" + name + ">.+?)")
			}
			rest = rest[loc[1]:]
			continue
		}
		expr.WriteString(regexp.QuoteMeta(rest[:1]))
		rest = rest[1:]
	}
	expr.WriteString("$")
	re, err := regexp.Compile(expr.String())
	if err != nil {
		return nil
	}
	m := re.FindStringSubmatch(id)
	if m == nil {
		return nil
	}
	values := map[string]string{}
	for i, name := range re.SubexpNames() {
		if name != "" && m[i] != "" {
			values[name] = m[i]
		}
	}
	return values
}

// ResourceTypesIn returns the resource types the given OpenTofu sources
// declare at their top level, in order of first appearance.
func ResourceTypesIn(sources ...[]byte) []string {
	seen := map[string]bool{}
	var types []string
	for _, content := range sources {
		for _, match := range tfResourcePattern.FindAllStringSubmatch(string(content), -1) {
			if !seen[match[1]] {
				seen[match[1]] = true
				types = append(types, match[1])
			}
		}
	}
	return types
}

// scalarString renders a scalar field's value as a recipe value: an enum by
// its value name (a region "nyc3", not its number), anything else as Go
// prints it.
func scalarString(field protoreflect.FieldDescriptor, value protoreflect.Value) string {
	if field.Kind() == protoreflect.EnumKind {
		// An enum left at zero is unset ("..._unspecified"): it resolves
		// empty like any other miss, so the next derivation answers.
		if value.Enum() == 0 {
			return ""
		}
		if v := field.Enum().Values().ByNumber(value.Enum()); v != nil {
			return string(v.Name())
		}
	}
	return fmt.Sprintf("%v", value.Interface())
}
