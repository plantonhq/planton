//go:build !codegen
// +build !codegen

// Shared types: the catalog messages that stand for one of Kubernetes' own
// types (a pod's affinity, a container's resources), measured once against
// the OpenAPI Kubernetes publishes, and accounted by delegation wherever a
// kind places one under an upstream key.
//
// A chart declares such a value as an opaque `affinity: {}` or
// `tolerations: []`, or spells out an example of it. Neither says what the
// value may hold; Kubernetes does. So a kind that models the value with a
// shared type is not measured key by key against the chart: the chart's
// setting and the spec subtree under the field are DELEGATED to the type, and
// the type is measured once, both directions, against Kubernetes' own schema.
// A gap in a shared type is reported once, on the type (`type:<Message>`),
// never repeated in every kind that uses it, and a kind delegating to a type
// with gaps is not at total accounting: it is waiting on that type.
//
// Which messages are shared types:
//
//   - The exact library, catalog/kubernetes/core_v1_api.proto, declares
//     itself: every KubernetesCoreV1Api<X> message is Kubernetes' core/v1
//     <X>, or meta/v1 <X> where core/v1 has none (the library's own naming
//     contract, held by a test to exactly one schema each).
//   - A curated message is a shared type only when
//     catalog/kubernetes/shared-types-parity.yaml declares it, with the
//     Kubernetes type it realizes and its judgment (renames, Planton-only
//     fields) in the grammar every parity manifest uses.
//
// The rules delegation follows:
//
//   - Only a chart's values are delegated. A CustomResourceDefinition inlines
//     its own copy of a Kubernetes type, at its own Kubernetes version, and
//     exact matching against that copy is the real measurement.
//   - A setting is delegated when the path the kind's own judgments derive
//     for it (the same derive every setting goes through) is a field holding
//     a shared type. Keys a chart spells out under it are checked against the
//     type: an entry of a free-keyed map is always fine, a key the type does
//     not have is a finding, never swallowed.
//   - Inside a shared type, a field holding another shared type is delegated
//     too, but only when upstream's field refers to the very schema that type
//     is measured against: type for type, never by name.
//   - A type is measured only when some measured kind uses it; a declared
//     curated type no kind uses is a finding (nothing is measured ahead of
//     its user).
//
// The Kubernetes version is written once, as kubernetesApi in the manifest.
// The stored document at another version is a stale pin. The exact library
// is also held, from the other side, to the custom resources that embed it
// (pkg/kubernetes/manifestprojection's mirror tests), so the library and the
// definitions embedding it move together.

package providerparity

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/pkg/errors"
	"github.com/plantonhq/planton/pkg/catalogkindreflect"
	"github.com/plantonhq/planton/pkg/iac/specprojection"
	"github.com/plantonhq/planton/pkg/kubernetes/upstreamschemas"
	"github.com/plantonhq/planton/shared/catalogkind"
	"google.golang.org/protobuf/reflect/protoreflect"
	"gopkg.in/yaml.v3"
)

// SharedTypesManifestFileName is the shared types' manifest, at the
// Kubernetes catalog's root.
const SharedTypesManifestFileName = "shared-types-parity.yaml"

// sharedTypesPackage is the proto package the catalog's shared Kubernetes
// types live in, and exactLibraryPrefix names the exact library's messages:
// the naming contract pkg/iac/specprojection owns (it renders those messages
// in Kubernetes' spelling in every kind), read here to measure them.
const (
	sharedTypesPackage = specprojection.KubernetesAPIPackage
	exactLibraryPrefix = specprojection.KubernetesAPIPrefix
)

// exactLibraryGroups are where an exact message's upstream type is looked
// up, in order: core/v1, then the meta/v1 types core/v1 embeds (a label
// selector, object metadata).
var exactLibraryGroups = []string{"io.k8s.api.core.v1.", "io.k8s.apimachinery.pkg.apis.meta.v1."}

// KubernetesCoreAPIPin is the pin of Kubernetes' published core/v1 OpenAPI
// at a release ("v1.37.1").
func KubernetesCoreAPIPin(version string) upstreamschemas.Pin {
	return KubernetesAPIGroups[0].Pin(version)
}

// SharedTypesManifest is the shared types' recorded judgment.
type SharedTypesManifest struct {
	// KubernetesAPI is the Kubernetes release the catalog is measured
	// against ("v1.37.1"): the shared types, and the built-in objects modules
	// apply. The one place the version is written.
	KubernetesAPI string `yaml:"kubernetesApi"`
	// Types declares each curated message (by its name in
	// dev.planton.kubernetes) that stands for a Kubernetes type. The exact
	// library is never listed: it declares itself by name.
	Types map[string]*SharedTypeManifest `yaml:"types"`
}

// SharedTypeManifest is one curated shared type's judgment. Paths are
// relative to the message (proto field names) and to the Kubernetes type
// (its JSON keys).
type SharedTypeManifest struct {
	// Upstream is the named schema the message realizes, as Kubernetes'
	// OpenAPI names it ("io.k8s.api.core.v1.Toleration").
	Upstream string `yaml:"upstream"`
	// Mappings record renames: arg (the Kubernetes type's key) is spec (the
	// message's field).
	Mappings []Mapping `yaml:"mappings,omitempty"`
	// SpecExclusions are the message's fields with no Kubernetes
	// counterpart, each with its reason.
	SpecExclusions []SpecExclusion `yaml:"specExclusions,omitempty"`
	// Exclusions are the Kubernetes type's keys the message deliberately
	// does not offer, each with its reason: only what Kubernetes itself
	// refuses or retires where the message is used (ObjectMeta's keys
	// other than labels and annotations, which the Pod API refuses in an
	// ephemeral volume's claim template). The grammar of a kind's
	// exclusions.
	Exclusions []ArgExclusion `yaml:"exclusions,omitempty"`
}

// SharedTypesManifestPath is the manifest's location for a provider.
func SharedTypesManifestPath(repoRoot string, provider catalogkind.CatalogProvider) string {
	return filepath.Join(repoRoot, catalogRoot, catalogkindreflect.ProviderDirName(provider), SharedTypesManifestFileName)
}

// LoadSharedTypesManifest loads a provider's shared-types manifest; (nil,
// nil) when it ships none. Parsing is strict.
func LoadSharedTypesManifest(repoRoot string, provider catalogkind.CatalogProvider) (*SharedTypesManifest, error) {
	path := SharedTypesManifestPath(repoRoot, provider)
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, errors.Wrapf(err, "opening %s", path)
	}
	defer f.Close()
	dec := yaml.NewDecoder(f)
	dec.KnownFields(true)
	var m SharedTypesManifest
	if err := dec.Decode(&m); err != nil {
		return nil, errors.Wrapf(err, "%s is not valid (strict) YAML", path)
	}
	if err := m.validate(); err != nil {
		return nil, errors.Wrapf(err, "%s", path)
	}
	return &m, nil
}

func (m *SharedTypesManifest) validate() error {
	if m.KubernetesAPI == "" {
		return errors.New("kubernetesApi is required: the Kubernetes release the shared types are measured against")
	}
	for name, t := range m.Types {
		switch {
		case t == nil || t.Upstream == "":
			return errors.Errorf("type %s names no upstream: the Kubernetes type it realizes", name)
		case strings.HasPrefix(name, exactLibraryPrefix):
			return errors.Errorf("type %s is in the exact core/v1 library, which declares itself by name -- remove it", name)
		}
		for _, mp := range t.Mappings {
			if mp.Spec == "" || mp.Arg == "" {
				return errors.Errorf("type %s: a mapping names both spec (the message's field) and arg (the Kubernetes key)", name)
			}
		}
		for _, ex := range t.SpecExclusions {
			if ex.Field == "" || ex.Reason == "" {
				return errors.Errorf("type %s: a specExclusions entry names the field and its reason", name)
			}
		}
	}
	return nil
}

// sharedTypes resolves and measures the catalog's shared types against the
// stored Kubernetes API.
type sharedTypes struct {
	// pkg is the proto package shared types live in (sharedTypesPackage;
	// a test's fixture package in hermetic tests).
	pkg      string
	manifest *SharedTypesManifest
	k8s      *kubernetesAPI
	api      *OpenAPIDefinitions
	schemas  map[string]*typeSchema
}

// typeSchema is one named schema, walked once.
type typeSchema struct {
	block *Block
	refs  map[string]string
	args  []Arg
}

// loadSharedTypes loads the Kubernetes API at the release the manifest
// names (loadKubernetesAPI's findings: a stale or missing pin) and checks
// that every declared curated type names a schema it defines. Nil when the
// catalog ships no manifest, or no group of the API is stored.
func loadSharedTypes(manifest *SharedTypesManifest, store *upstreamschemas.Store) (*sharedTypes, []Finding, error) {
	if manifest == nil {
		return nil, nil, nil
	}
	k, findings, err := loadKubernetesAPI(manifest.KubernetesAPI, store)
	if err != nil || k == nil {
		return nil, findings, err
	}
	for name, t := range manifest.Types {
		if !k.api.Has(t.Upstream) {
			return nil, nil, errors.Errorf("%s: type %s realizes %s, which Kubernetes %s does not define", SharedTypesManifestFileName, name, t.Upstream, manifest.KubernetesAPI)
		}
	}
	return &sharedTypes{pkg: sharedTypesPackage, manifest: manifest, k8s: k, api: k.api,
		schemas: map[string]*typeSchema{}}, findings, nil
}

// upstreamOf is the named schema a message stands for, or "" when the
// message is not a shared type.
func (s *sharedTypes) upstreamOf(md protoreflect.MessageDescriptor) string {
	name := string(md.Name())
	if string(md.FullName()) != s.pkg+"."+name {
		return "" // another package, or a message nested in a message
	}
	if t := s.manifest.Types[name]; t != nil {
		return t.Upstream
	}
	if x := strings.TrimPrefix(name, exactLibraryPrefix); x != name && x != "" {
		for _, group := range exactLibraryGroups {
			if s.api.Has(group + x) {
				return group + x
			}
		}
	}
	return ""
}

// schema walks a named schema once.
func (s *sharedTypes) schema(name string) (*typeSchema, error) {
	if ts, ok := s.schemas[name]; ok {
		return ts, nil
	}
	block, refs, err := s.api.TypeBlock(name)
	if err != nil {
		return nil, err
	}
	ts := &typeSchema{block: block, refs: refs, args: block.ConfigurableArgs("")}
	s.schemas[name] = ts
	return ts, nil
}

// delegation is one upstream position a shared type accounts for.
type delegation struct {
	// arg is the position in the source's own paths.
	arg string
	// spec is the JSON path of the spec field holding the shared type, and
	// fanIn the other spec fields holding the same message that the kind's
	// judgment maps onto the same position (a pod's app container and its
	// sidecars, both one Kubernetes containers list).
	spec     string
	fanIn    []string
	message  protoreflect.MessageDescriptor
	upstream string
	// leaves are the upstream settings at or under arg the type accounts
	// for, and args counts the non-deprecated ones.
	leaves []string
	args   int
}

// delegate is the pre-pass that runs before accountKind on one source: it
// takes every position the source's judgment derives onto a shared type out
// of the source's block (counting its settings as delegated) and names the
// spec leaves under each such field, which the caller takes out of the spec
// side. accountKind itself never changes. refs, when non-nil, restricts
// delegation to positions whose upstream schema is the type's own (inside a
// shared type); checkExamples holds a chart's spelled-out keys to the type.
//
// Two shapes of judgment reach a delegated position from more than one spec
// field, and both are honored here:
//
//   - Fan-in: several spec fields holding the same message map onto one
//     position (a pod's app container and its sidecars onto one containers
//     list). One delegation counts the settings once and takes every such
//     field's leaves.
//   - Reach-in: a mapping whose arg lies inside a delegated position names a
//     spec field that reaches some of the type's settings by another
//     spelling (a volume mount's source, which the module renders as one of
//     the pod's volumes). The settings stay the type's; the spec leaves the
//     mapping derives for them are taken, a reach-in mapping that derives
//     none is a finding, and reached names the mappings so the caller takes
//     them out of the judgment accountKind walks (whose block no longer holds
//     their args).
func (s *sharedTypes) delegate(block *Block, rm *ResourceManifest, spec KubernetesSpecCensus, refs map[string]string, checkExamples bool) (*Block, []delegation, map[string]bool, []string, map[Mapping]bool, error) {
	type sharedField struct {
		md       protoreflect.MessageDescriptor
		upstream string
	}
	fields := map[string]sharedField{}
	for protoPath, md := range spec.Messages {
		if up := s.upstreamOf(md); up != "" {
			fields[spec.Nodes[protoPath]] = sharedField{md, up}
		}
	}
	if len(fields) == 0 {
		return block, nil, nil, nil, nil, nil
	}

	args := block.ConfigurableArgs("")
	seen := map[string]bool{}
	var positions []string
	for _, a := range args {
		segments := strings.Split(a.Path, ".")
		for i := 1; i <= len(segments); i++ {
			p := strings.Join(segments[:i], ".")
			if !seen[p] {
				seen[p] = true
				positions = append(positions, p)
			}
		}
	}
	// Outermost first: a delegated position covers everything under it.
	sort.Slice(positions, func(i, j int) bool {
		di, dj := strings.Count(positions[i], "."), strings.Count(positions[j], ".")
		if di != dj {
			return di < dj
		}
		return positions[i] < positions[j]
	})

	matcher := newArgMatcher(rm)
	var dels []delegation
	var findings []string
	under := func(path, prefix string) bool { return path == prefix || strings.HasPrefix(path, prefix+".") }
	covered := func(path string) bool {
		for _, d := range dels {
			if under(path, d.arg) {
				return true
			}
		}
		return false
	}
	for _, pos := range positions {
		if covered(pos) || matcher.excluded(pos) || matcher.moduleOwned(pos) {
			continue
		}
		derived, _, _ := matcher.derive(pos)
		var del *delegation
		for _, d := range derived {
			f, ok := fields[d]
			if !ok || (refs != nil && refs[pos] != f.upstream) {
				continue
			}
			if del != nil {
				// Fan-in: another field holding the same message reaches
				// the same position, and the same delegation covers it.
				if f.md == del.message {
					del.fanIn = append(del.fanIn, d)
				}
				continue
			}
			del = &delegation{arg: pos, spec: d, message: f.md, upstream: f.upstream}
		}
		if del == nil {
			continue
		}
		ts, err := s.schema(del.upstream)
		if err != nil {
			return nil, nil, nil, nil, nil, err
		}
		for _, a := range args {
			// A key under the value that the kind's judgment governs
			// (module-owned, excluded) stays with the kind's own
			// accounting.
			if !under(a.Path, pos) || matcher.excluded(a.Path) || matcher.moduleOwned(a.Path) {
				continue
			}
			del.leaves = append(del.leaves, a.Path)
			if !a.Deprecated {
				del.args++
			}
			rel := strings.TrimPrefix(strings.TrimPrefix(a.Path, pos), ".")
			if checkExamples && rel != "" && !typeHasPath(ts.args, rel) {
				findings = append(findings, fmt.Sprintf("%s spells out %s under %s, which %s has no setting named -- the value is not the Kubernetes type its spec field holds (%s); model it with the type it is",
					a.Path, rel, pos, del.upstream, del.message.Name()))
			}
		}
		dels = append(dels, *del)
	}
	if len(dels) == 0 {
		return block, nil, nil, nil, nil, nil
	}

	var taken []string
	for _, d := range dels {
		taken = append(taken, d.leaves...)
	}
	takenSpec := map[string]bool{}
	for _, j := range spec.Leaves {
		for _, d := range dels {
			for _, field := range append([]string{d.spec}, d.fanIn...) {
				if under(j, field) {
					takenSpec[j] = true
				}
			}
		}
	}
	reached, reachFindings := reachIn(rm, dels, spec, takenSpec)
	findings = append(findings, reachFindings...)
	return withoutPositions(block, "", taken), dels, takenSpec, findings, reached, nil
}

// reachIn honors the mappings at or inside a delegated position. One that
// names the position itself is the delegation's own judgment. One inside it
// derives, from the delegated settings it governs, the spec leaves that reach
// them, and those leaves are taken (added to takenSpec). It returns both
// kinds, which the caller takes out of the judgment accountKind walks, and a
// finding for each that holds nothing.
func reachIn(rm *ResourceManifest, dels []delegation, spec KubernetesSpecCensus, takenSpec map[string]bool) (map[Mapping]bool, []string) {
	if rm == nil {
		return nil, nil
	}
	leaves := map[string]bool{}
	for _, j := range spec.Leaves {
		leaves[j] = true
	}
	reached := map[Mapping]bool{}
	var findings []string
	for _, d := range dels {
		var inside []Mapping
		for _, mp := range rm.Mappings {
			switch {
			case mp.Arg == d.arg:
				// The mapping that names the delegated position itself: the
				// delegation is its judgment, and its arg left the block
				// with the position.
				reached[mp] = true
				if !slices.Contains(append([]string{d.spec}, d.fanIn...), mp.Spec) {
					findings = append(findings, fmt.Sprintf("mapping %s -> %s names a position delegated to %s, which %s does not hold -- map a field holding %s there, or remove the mapping",
						mp.Arg, mp.Spec, d.message.Name(), mp.Spec, d.message.Name()))
				}
			case strings.HasPrefix(mp.Arg, d.arg+"."):
				inside = append(inside, mp)
			}
		}
		if len(inside) == 0 {
			continue
		}
		m := newArgMatcher(&ResourceManifest{Mappings: inside})
		governs := map[Mapping]bool{}
		for _, leaf := range d.leaves {
			derived, used, mapped := m.derive(leaf)
			if !mapped {
				continue
			}
			for i, path := range derived {
				if leaves[path] {
					takenSpec[path] = true
					governs[used[i]] = true
				}
			}
		}
		for _, mp := range inside {
			reached[mp] = true
			if !governs[mp] {
				findings = append(findings, fmt.Sprintf("mapping %s -> %s reaches into %s, which is delegated to %s, and derives no spec field from its settings -- fix the mapping's arg or spec, or remove it",
					mp.Arg, mp.Spec, d.arg, d.message.Name()))
			}
		}
	}
	return reached, findings
}

// dropReached takes the mappings a delegation honored (reachIn) out of a
// source's translated judgment: their args left the block with the delegated
// positions, so accountKind would read them as governing nothing.
func dropReached(rm *ResourceManifest, reached map[Mapping]bool) {
	if rm == nil || len(reached) == 0 {
		return
	}
	var kept []Mapping
	for _, mp := range rm.Mappings {
		if !reached[mp] {
			kept = append(kept, mp)
		}
	}
	rm.Mappings = kept
}

// typeHasPath reports whether a path a chart spells out under a delegated
// value is part of the type: one of its settings, a key inside one of them
// (an entry of a free-keyed map such as resources.limits.cpu), or a subtree
// holding some of them.
func typeHasPath(typeArgs []Arg, rel string) bool {
	for _, t := range typeArgs {
		if t.Path == rel || strings.HasPrefix(rel, t.Path+".") || strings.HasPrefix(t.Path, rel+".") {
			return true
		}
	}
	return false
}

// withoutPositions copies b without the settings at the given positions
// (leaf paths, as ConfigurableArgs spells them). A nested block left with
// nothing in it is dropped too: an empty block would read as a presence
// setting of its own.
func withoutPositions(b *Block, prefix string, positions []string) *Block {
	gone := func(path string) bool {
		for _, p := range positions {
			if path == p {
				return true
			}
		}
		return false
	}
	out := &Block{Deprecated: b.Deprecated}
	for name, a := range b.Attributes {
		if gone(joinPath(prefix, name)) {
			continue
		}
		if out.Attributes == nil {
			out.Attributes = map[string]*Attribute{}
		}
		out.Attributes[name] = a
	}
	for name, nb := range b.Blocks {
		path := joinPath(prefix, name)
		if gone(path) || nb.Block == nil {
			continue
		}
		inner := withoutPositions(nb.Block, path, positions)
		if len(inner.Attributes) == 0 && len(inner.Blocks) == 0 && (len(nb.Block.Attributes) > 0 || len(nb.Block.Blocks) > 0) {
			continue
		}
		if out.Blocks == nil {
			out.Blocks = map[string]*NestedBlock{}
		}
		out.Blocks[name] = &NestedBlock{NestingMode: nb.NestingMode, Block: inner}
	}
	return out
}

// account measures one shared type against its named schema, both
// directions, through the same accountKind walk as a kind. It returns the
// type's accounting (Kind is the message's name) and the nested shared types
// it delegated to.
func (s *sharedTypes) account(md protoreflect.MessageDescriptor) (KindAccounting, []delegation, error) {
	name := string(md.Name())
	up := s.upstreamOf(md)
	ts, err := s.schema(up)
	if err != nil {
		return KindAccounting{}, nil, err
	}
	census := CollectKubernetesSpecCensus(md, false)

	manifest := &Manifest{Resources: map[string]*ResourceManifest{}}
	if t := s.manifest.Types[name]; t != nil {
		if len(t.Mappings) > 0 || len(t.Exclusions) > 0 {
			rm := &ResourceManifest{Exclusions: t.Exclusions}
			for _, mp := range t.Mappings {
				mp.Spec = specPathRoot + "." + mp.Spec
				rm.Mappings = append(rm.Mappings, mp)
			}
			manifest.Resources[up] = rm
		}
		for _, ex := range t.SpecExclusions {
			ex.Field = specPathRoot + "." + ex.Field
			manifest.SpecExclusions = append(manifest.SpecExclusions, ex)
		}
	}
	translated := translateManifest(manifest, census)

	block, dels, takenSpec, _, reached, err := s.delegate(ts.block, translated.Resources[up], census, ts.refs, false)
	if err != nil {
		return KindAccounting{}, nil, err
	}
	dropReached(translated.Resources[up], reached)
	var specPaths []string
	seen := map[string]bool{}
	for _, j := range census.Leaves {
		if !takenSpec[j] && !seen[j] {
			seen[j] = true
			specPaths = append(specPaths, j)
		}
	}
	sort.Strings(specPaths)
	var withoutCounterpart []string
	for _, p := range census.WithoutCounterpart {
		withoutCounterpart = append(withoutCounterpart, census.Leaves[p])
	}
	schemas := map[string]*Schema{kubernetesSourceSchema: {Provider: kubernetesSourceSchema, Resources: map[string]*Block{up: block}}}
	ka := accountKind(ModuleCensus{Kind: name, Resources: []string{up}}, specPaths, withoutCounterpart, schemas,
		[]string{kubernetesSourceSchema}, kubernetesSourceSchema, s.manifest.Types[name] != nil, translated, nil)
	ka.Upstream = up
	ka.Sources = []string{s.k8s.pinOf(up).String()}
	ka.UnmarkedIntOrString = unmarkedIntOrString(ka.intOrStringSpec, census)
	for i, field := range ka.UnmarkedIntOrString {
		ka.UnmarkedIntOrString[i] = name + strings.TrimPrefix(field, specPathRoot)
	}
	recordDelegations(&ka, dels)
	// A person reads the type's fields from the message, not from a spec.
	for i, j := range ka.UncoveredSpecFields {
		ka.UncoveredSpecFields[i] = name + strings.TrimPrefix(census.protoPathOf(j), specPathRoot)
	}
	sort.Strings(ka.UncoveredSpecFields)
	return ka, dels, nil
}

// recordDelegations adds a pre-pass's delegations to an accounting: the
// settings delegated join the total, and each type delegated to is named.
func recordDelegations(ka *KindAccounting, dels []delegation) {
	types := map[string]bool{}
	for _, d := range dels {
		ka.DelegatedArgs += d.args
		ka.TotalArgs += d.args
		types[string(d.message.Name())] = true
	}
	for t := range types {
		ka.DelegatedTo = append(ka.DelegatedTo, t)
	}
	sort.Strings(ka.DelegatedTo)
}

// opaqueWithoutType names, for one source, the opaque values (a chart's `{}`,
// `[]` or null, or a schema object with no properties) whose spec
// counterpart is one of the catalog's shared messages that is not declared a
// shared type: the accounting cannot see inside either side, and the finding
// names the fix. A kind's own message under an opaque value is no such case
// (it models the chart's own structure) and is accounted as any field is.
func (s *sharedTypes) opaqueWithoutType(source string, block *Block, rm *ResourceManifest, spec KubernetesSpecCensus) []string {
	matcher := newArgMatcher(rm)
	var out []string
	var walk func(b *Block, prefix string)
	walk = func(b *Block, prefix string) {
		for name, a := range b.Attributes {
			path := joinPath(prefix, name)
			if !opaqueType(a) || matcher.excluded(path) || matcher.moduleOwned(path) {
				continue
			}
			derived, _, _ := matcher.derive(path)
			for _, d := range derived {
				for protoPath, md := range spec.Messages {
					if spec.Nodes[protoPath] != d || string(md.FullName()) != s.pkg+"."+string(md.Name()) || s.upstreamOf(md) != "" {
						continue
					}
					out = append(out, fmt.Sprintf("%s: %s is a value the chart declares no shape for, and %s holds the shared message %s, which is not declared a shared type -- model the field with the exact KubernetesCoreV1Api type for the value, or declare %s in catalog/kubernetes/%s with the Kubernetes type it stands for",
						source, path, protoPath, md.Name(), md.Name(), SharedTypesManifestFileName))
				}
			}
		}
		for name, nb := range b.Blocks {
			if nb.Block != nil {
				walk(nb.Block, joinPath(prefix, name))
			}
		}
	}
	walk(block, "")
	sort.Strings(out)
	return out
}

// opaqueType reports whether a leaf is a value of no declared shape: an
// object or a list with nothing declared inside, or a null.
func opaqueType(a *Attribute) bool {
	switch string(a.Type) {
	case `"object"`, `"array"`, "":
		return true
	}
	return false
}

// measure accounts each shared type the kinds delegate to, once, and every
// shared type those delegate to in turn. A curated type the manifest declares
// that nothing uses is a finding: nothing is measured ahead of its user. A
// type is at total accounting only when the types it delegates to are.
func (s *sharedTypes) measure(used map[string]protoreflect.MessageDescriptor) ([]KindAccounting, []Finding, error) {
	queue := make([]protoreflect.MessageDescriptor, 0, len(used))
	for _, name := range sortedNames(used) {
		queue = append(queue, used[name])
	}
	measured := map[string]*KindAccounting{}
	for len(queue) > 0 {
		md := queue[0]
		queue = queue[1:]
		name := string(md.Name())
		if measured[name] != nil {
			continue
		}
		ka, dels, err := s.account(md)
		if err != nil {
			return nil, nil, errors.Wrapf(err, "measuring %s", name)
		}
		measured[name] = &ka
		for _, d := range dels {
			queue = append(queue, d.message)
		}
	}

	// A type is clean when its own accounting holds and every type it
	// delegates to is clean.
	clean := map[string]bool{}
	for changed := true; changed; {
		changed = false
		for name, ka := range measured {
			if clean[name] || !ka.Accounted() {
				continue
			}
			ready := true
			for _, dep := range ka.DelegatedTo {
				ready = ready && clean[dep]
			}
			if ready {
				clean[name] = true
				changed = true
			}
		}
	}

	var out []KindAccounting
	var findings []Finding
	judgment := "catalog/kubernetes/" + SharedTypesManifestFileName
	fix := "add it to the message (every kind using the type gains it), or move the kinds that use the type to the exact KubernetesCoreV1Api type"
	for _, name := range sortedNames(measured) {
		ka := measured[name]
		for _, dep := range ka.DelegatedTo {
			if !clean[dep] {
				ka.WaitingOn = append(ka.WaitingOn, dep)
			}
		}
		out = append(out, *ka)
		findings = append(findings, accountingFindings("type:"+name, *ka, "upstream setting", fix)...)
		for _, field := range ka.UnmarkedIntOrString {
			findings = append(findings, Finding{"type:" + name, unmarkedIntOrStringFinding(field)})
		}
	}
	for _, name := range sortedNames(s.manifest.Types) {
		if measured[name] == nil {
			findings = append(findings, Finding{"type:" + name,
				fmt.Sprintf("%s declares %s, but no measured kind places it under an upstream key -- remove the declaration until a kind uses it (nothing is measured ahead of its user)", judgment, name)})
		}
	}
	return out, findings, nil
}

// waitingOn names, on each kind, the shared types it delegates to that are
// not at total accounting: their gap is the kind's too, recorded once on the
// type.
func waitingOn(kinds []KindAccounting, types []KindAccounting) {
	clean := map[string]bool{}
	for _, t := range types {
		if t.Accounted() {
			clean[t.Kind] = true
		}
	}
	for i := range kinds {
		for _, dep := range kinds[i].DelegatedTo {
			if !clean[dep] {
				kinds[i].WaitingOn = append(kinds[i].WaitingOn, dep)
			}
		}
	}
}

// sortedNames returns a map's keys, sorted.
func sortedNames[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
