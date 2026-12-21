//go:build !codegen
// +build !codegen

// The sources lane: total accounting for the Kubernetes catalog.
//
// Kubernetes has no canonical provider schema to hold a kind to. What a
// Kubernetes kind must cover is the upstream definition its own module
// installs: the values of the Helm chart its helm_release installs, or the
// CustomResourceDefinition of the custom resource it mirrors. So the lane
// differs from the Terraform lane only in where the measured surface comes
// from, and shares everything after that:
//
//   - The source census (kubernetes_sources.go) reads, from each module, what
//     it installs: every helm_release's chart and version, evaluated against
//     the module's locals and the spec's defaults, and, for a projection
//     kind, the custom resource its registry entry names, installed by its
//     prerequisite.
//   - The definitions come from the one store of pinned upstream documents
//     (pkg/kubernetes/upstreamschemas), read into the same Block model the
//     Terraform lane walks (upstream_definitions.go).
//   - Each kind's spec is censused in proto paths and the JSON keys its
//     module writes upstream (kubernetes_spec_census.go), and accountKind --
//     the Terraform lane's own per-kind walk, both directions, every
//     staleness rule -- runs with the upstream definitions standing in for
//     provider resources and the kind's judgment translated to JSON.
//
// Each upstream source is keyed in the kind's iac/provider-parity.yaml the
// way a Terraform resource is: "values:<chart>" for a chart's values (the
// release's label when one module installs one chart twice) and
// "crd:<group>/<Kind>" for a custom resource. A release whose chart is the
// user's choice (the generic Helm kind) is keyed "release:<label>", where an
// external judgment records why no upstream can be named.
//
// Four kinds of gap are the lane's own, beside the accounting's:
//
//   - not measured: a kind whose module installs nothing the census can name.
//     Its reason says what would make it measurable (core kinds wait for the
//     Kubernetes API their objects belong to; a kind rendering a custom resource it reshapes
//     needs that source recorded).
//   - missing definition: the module installs a pin the store does not hold.
//   - stale pin: the store holds the upstream at another version than the
//     module installs -- after a chart bump these ARE the migration work list.
//   - unused definition: a stored document no kind is measured against.
//     Nothing is pinned ahead of the kind that uses it.
package providerparity

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/pkg/errors"
	"github.com/plantonhq/planton/pkg/catalogkindreflect"
	"github.com/plantonhq/planton/pkg/kubernetes/upstreamschemas"
	"github.com/plantonhq/planton/shared/catalogkind"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// Lanes: how an enrolled provider's depth is measured.
const (
	// LaneTerraform measures a cloud provider's kinds against the pinned
	// Terraform provider's schema.
	LaneTerraform = "terraform"
	// LaneSources measures each kind against the upstream definitions its
	// module installs (the Kubernetes catalog).
	LaneSources = "sources"
)

// kubernetesSourceSchema names the synthetic schema the sources lane hands
// accountKind: every upstream definition a kind is measured against, keyed
// by source.
const kubernetesSourceSchema = "upstream"

// regenerateDefinitions is the fix every missing-definition and stale-pin
// finding names.
const regenerateDefinitions = "run `make generate-kubernetes-schemas`"

// BuildSourcesAccounting runs the sources lane over one provider's catalog
// (the Kubernetes catalog): the census and manifests from the tree, the
// definitions from the store at storeDir.
func BuildSourcesAccounting(repoRoot string, provider catalogkind.CatalogProvider, storeDir string) (Accounting, error) {
	store, err := upstreamschemas.Load(storeDir)
	if err != nil {
		return Accounting{}, err
	}
	census, err := KubernetesSourceCensus(repoRoot)
	if err != nil {
		return Accounting{}, err
	}
	sharedManifest, err := LoadSharedTypesManifest(repoRoot, provider)
	if err != nil {
		return Accounting{}, err
	}
	shared, sharedFindings, err := loadSharedTypes(sharedManifest, store)
	if err != nil {
		return Accounting{}, err
	}
	manifests := map[string]*Manifest{}
	specs := map[string]KubernetesSpecCensus{}
	for _, ks := range census {
		kind := catalogkindreflect.KindFromString(ks.Kind)
		m, err := LoadKindManifest(repoRoot, provider, kind)
		if err != nil {
			return Accounting{}, err
		}
		if m != nil {
			manifests[ks.Kind] = m
		}
		msg, err := catalogkindreflect.NewInstance(kind)
		if err != nil {
			return Accounting{}, errors.Wrapf(err, "loading %s", ks.Kind)
		}
		specField := msg.ProtoReflect().Descriptor().Fields().ByName("spec")
		if specField == nil || specField.Kind() != protoreflect.MessageKind {
			return Accounting{}, errors.Errorf("%s has no spec message", ks.Kind)
		}
		specs[ks.Kind] = CollectKubernetesSpecCensus(specField.Message(), ks.Projection != nil)
	}
	return buildSourcesAccounting(catalogkindreflect.ProviderDirName(provider), census, specs, manifests, store, shared, sharedFindings)
}

// buildSourcesAccounting is the lane's pure join, I/O-free for hermetic tests.
// shared (nil when the catalog declares no shared types) measures the shared
// Kubernetes types and delegates kinds' chart values to them;
// sharedFindings are its loading's own findings (a stale or missing pin).
func buildSourcesAccounting(cloudProvider string, census []KindSource, specs map[string]KubernetesSpecCensus, manifests map[string]*Manifest, store *upstreamschemas.Store, shared *sharedTypes, sharedFindings []Finding) (Accounting, error) {
	acc := Accounting{CloudProvider: cloudProvider, Lane: LaneSources}
	acc.Findings = append(acc.Findings, sharedFindings...)
	byKind := map[string]KindSource{}
	for _, ks := range census {
		byKind[ks.Kind] = ks
	}
	used := map[string]bool{} // stored document paths some kind is measured against
	pins := map[string]bool{}
	// typesUsed are the shared types some measured kind delegates to: each
	// is measured once, after the kinds.
	typesUsed := map[string]protoreflect.MessageDescriptor{}

	for _, ks := range census {
		manifest := manifests[ks.Kind]
		hasManifest := manifest != nil
		if manifest == nil {
			manifest = &Manifest{}
		}
		spec := specs[ks.Kind]
		sources, gaps, external, err := kindSources(ks, byKind, store, manifest, used, shared)
		if err != nil {
			return Accounting{}, err
		}
		key := "kind:" + ks.Kind

		if len(sources) == 0 && len(gaps) == 0 && len(external) == 0 {
			reason := ks.NotMeasured
			if reason == "" && len(ks.CRDInstalls) > 0 {
				// An installer of definitions (agent-sandbox, Agent
				// Substrate): what it installs is measured where it is
				// used, by the projection kinds; its own settings shape
				// upstream's release manifests, which publish no schema.
				var installs []string
				for _, c := range ks.CRDInstalls {
					if c.Unresolved == "" {
						installs = append(installs, c.Pin.String())
					}
				}
				reason = "installs the definitions other kinds are measured against (" + strings.Join(installs, ", ") +
					"); its own settings configure upstream's release manifests, which publish no schema to measure them against"
			}
			if reason == "" {
				reason = "no upstream definition the module installs could be named"
			}
			acc.Kinds = append(acc.Kinds, KindAccounting{Kind: ks.Kind, HasManifest: hasManifest, NotMeasured: reason})
			acc.Findings = append(acc.Findings, Finding{key, "not measured: " + reason})
			continue
		}

		if len(sources) == 0 && len(external) == 0 {
			// Every source is a gap (missing from the store, or a chart
			// the module does not name): there is nothing to walk the
			// spec against, and listing every spec field as uncovered
			// would bury the one real finding.
			acc.Kinds = append(acc.Kinds, KindAccounting{Kind: ks.Kind, HasManifest: hasManifest, SourceGaps: gaps})
			for _, gap := range gaps {
				acc.Findings = append(acc.Findings, Finding{key, gap})
			}
			continue
		}

		// A projection kind measured against its own stored definition is
		// keyed projection:<Kind>, which the gate never accepts from the
		// baseline: its spec mirrors the definition, so every gap is closed
		// in the change that opens it (see ProjectionKeyPrefix).
		if p := ks.Projection; p != nil {
			for _, s := range sources {
				if s.key == "crd:"+p.Group+"/"+p.Kind {
					key = ProjectionKeyPrefix + ks.Kind
				}
			}
		}

		translated := translateManifest(manifest, spec)
		module := ModuleCensus{Kind: ks.Kind}
		blocks := map[string]*Block{}
		var measured []string
		var dels []delegation
		var delegationGaps []string
		takenSpec := map[string]bool{}
		for _, s := range sources {
			module.Resources = append(module.Resources, s.key)
			blocks[s.key] = s.block
			measured = append(measured, s.pin.String())
			pins[s.pin.String()] = true
			// A chart's values and a Kubernetes API object are delegated to
			// shared types: a chart declares Kubernetes' own types as
			// opaque values or examples, and an API object's fields ARE
			// Kubernetes' types (delegated type for type, by the schema
			// each refers to). A custom resource's definition inlines its
			// own copy of a Kubernetes type, at its own Kubernetes version,
			// and is matched against it exactly.
			isValues, isAPI := strings.HasPrefix(s.key, "values:"), strings.HasPrefix(s.key, "api:")
			if shared == nil || (!isValues && !isAPI) {
				continue
			}
			block, sd, taken, gaps, reached, err := shared.delegate(s.block, translated.Resources[s.key], spec, s.refs, isValues)
			if err != nil {
				return Accounting{}, errors.Wrapf(err, "%s: delegating %s", ks.Kind, s.key)
			}
			dropReached(translated.Resources[s.key], reached)
			blocks[s.key] = block
			dels = append(dels, sd...)
			for j := range taken {
				takenSpec[j] = true
			}
			for _, g := range gaps {
				delegationGaps = append(delegationGaps, s.key+": "+g)
			}
			if isValues {
				delegationGaps = append(delegationGaps, shared.opaqueWithoutType(s.key, block, translated.Resources[s.key], spec)...)
			}
		}
		for _, d := range dels {
			typesUsed[string(d.message.FullName())] = d.message
		}
		module.Resources = append(module.Resources, external...)
		sort.Strings(module.Resources)
		schemas := map[string]*Schema{kubernetesSourceSchema: {Provider: kubernetesSourceSchema, Resources: blocks}}

		jsonLeaves := map[string]bool{}
		for _, j := range spec.Leaves {
			if !takenSpec[j] {
				jsonLeaves[j] = true
			}
		}
		kindSpecPaths := make([]string, 0, len(jsonLeaves))
		for j := range jsonLeaves {
			kindSpecPaths = append(kindSpecPaths, j)
		}
		sort.Strings(kindSpecPaths)
		var withoutCounterpart []string
		for _, p := range spec.WithoutCounterpart {
			withoutCounterpart = append(withoutCounterpart, spec.Leaves[p])
		}

		ka := accountKind(module, kindSpecPaths, withoutCounterpart, schemas,
			[]string{kubernetesSourceSchema}, kubernetesSourceSchema, hasManifest,
			translated, nil)
		ka.HasManifest = hasManifest
		sort.Strings(measured)
		ka.Sources = measured
		ka.SourceGaps = gaps
		recordDelegations(&ka, dels)
		sort.Strings(delegationGaps)
		ka.DelegationGaps = delegationGaps
		// A person reads and writes judgments in proto paths: report the
		// uncovered spec fields that way.
		for i, j := range ka.UncoveredSpecFields {
			ka.UncoveredSpecFields[i] = spec.protoPathOf(j)
		}
		sort.Strings(ka.UncoveredSpecFields)
		ka.UnmarkedIntOrString = unmarkedIntOrString(ka.intOrStringSpec, spec)
		acc.Kinds = append(acc.Kinds, ka)
		for _, gap := range ka.SourceGaps {
			acc.Findings = append(acc.Findings, Finding{key, gap})
		}
		for _, gap := range ka.DelegationGaps {
			acc.Findings = append(acc.Findings, Finding{key, gap})
		}
		for _, field := range ka.UnmarkedIntOrString {
			acc.Findings = append(acc.Findings, Finding{key, unmarkedIntOrStringFinding(field)})
		}
		acc.Findings = append(acc.Findings, accountingFindings(key, ka, "upstream setting", kindFix)...)
	}

	if shared != nil {
		for _, p := range shared.k8s.docPaths {
			used[p] = true
		}
		types, findings, err := shared.measure(typesUsed)
		if err != nil {
			return Accounting{}, err
		}
		acc.SharedTypes = types
		acc.Findings = append(acc.Findings, findings...)
		for _, t := range types {
			pins[t.Sources[0]] = true
		}
		waitingOn(acc.Kinds, types)
	}

	for _, d := range store.Documents {
		if !used[d.Path] {
			acc.Findings = append(acc.Findings, Finding{"definition:" + d.Pin.String(),
				fmt.Sprintf("%s is stored but no kind is measured against it -- delete it, or forge the kind that installs or renders it (nothing is pinned ahead of its user)", d.Path)})
		}
	}
	for p := range pins {
		acc.Sources = append(acc.Sources, p)
	}
	sort.Strings(acc.Sources)
	sort.Slice(acc.Kinds, func(i, j int) bool { return acc.Kinds[i].Kind < acc.Kinds[j].Kind })
	sortFindings(acc.Findings)
	return acc, nil
}

// measuredSource is one upstream definition a kind is measured against.
type measuredSource struct {
	key   string
	pin   upstreamschemas.Pin
	block *Block
	// refs is set on a Kubernetes API object: each position's named schema,
	// so a field holding a shared type is delegated type for type.
	refs map[string]string
}

// kindSources resolves a kind's census entry to the stored definitions it is
// measured against. gaps are the lane's own findings for the kind (missing
// definitions, stale pins, unresolved releases); external are source keys the
// manifest judges external.
func kindSources(ks KindSource, byKind map[string]KindSource, store *upstreamschemas.Store, manifest *Manifest, used map[string]bool, shared *sharedTypes) ([]measuredSource, []string, []string, error) {
	var sources []measuredSource
	var gaps, external []string

	// A built-in object the module applies is keyed by what it is, or by its
	// resource label when the module applies two of one kind (the rule
	// values: keys follow).
	objects := map[string]int{}
	for _, o := range ks.Objects {
		objects[o.APIVersion+"/"+o.Kind]++
	}
	for _, o := range ks.Objects {
		key := "api:" + o.APIVersion + "/" + o.Kind
		if objects[o.APIVersion+"/"+o.Kind] > 1 {
			key = "api:" + o.Label
		}
		group, ok := kubernetesAPIGroupOf(o.APIVersion)
		schema := group.Schemas + o.Kind + "Spec"
		if !ok || shared == nil || !shared.api.Has(schema) {
			gaps = append(gaps, fmt.Sprintf("%s.%s applies a %s %s, whose Kubernetes API is not in the store -- name the release in catalog/kubernetes/%s (kubernetesApi) and %s",
				o.Resource, o.Label, o.APIVersion, o.Kind, SharedTypesManifestFileName, regenerateDefinitions))
			continue
		}
		ts, err := shared.schema(schema)
		if err != nil {
			return nil, nil, nil, errors.Wrapf(err, "%s: reading %s", ks.Kind, schema)
		}
		sources = append(sources, measuredSource{key: key, pin: shared.k8s.pinOf(schema), block: ts.block, refs: ts.refs})
	}

	charts := map[string]int{}
	for _, r := range ks.Releases {
		if r.Unresolved == "" {
			charts[r.Chart.ChartName()]++
		}
	}
	for _, r := range ks.Releases {
		if r.Unresolved != "" {
			key := "release:" + r.Label
			if rm := manifest.Resources[key]; rm != nil && rm.External != "" {
				external = append(external, key)
				continue
			}
			gaps = append(gaps, fmt.Sprintf("helm_release.%s is not measured: %s -- when no upstream can be named by design, record an external judgment under %q in the kind's %s", r.Label, r.Unresolved, key, ManifestFileName))
			continue
		}
		key := "values:" + r.Chart.ChartName()
		if charts[r.Chart.ChartName()] > 1 {
			key = "values:" + r.Label
		}
		docs := store.Family(r.Chart.Family())
		values, schema, version := pickValues(docs, r.Chart.Version)
		if values == nil {
			gaps = append(gaps, fmt.Sprintf("helm_release.%s installs %s, whose values are not in the store -- %s", r.Label, r.Chart, regenerateDefinitions))
			continue
		}
		if version != r.Chart.Version {
			gaps = append(gaps, fmt.Sprintf("stale pin: helm_release.%s installs %s, but the store holds %s -- %s", r.Label, r.Chart, values.Pin, regenerateDefinitions))
		}
		var schemaBody []byte
		used[values.Path] = true
		if schema != nil {
			schemaBody = schema.Body
			used[schema.Path] = true
		}
		block, err := ValuesBlock(values.Body, schemaBody)
		if err != nil {
			return nil, nil, nil, errors.Wrapf(err, "%s: reading %s", ks.Kind, values.Path)
		}
		sources = append(sources, measuredSource{key: key, pin: values.Pin, block: block})
	}

	if p := ks.Projection; p != nil {
		key := "crd:" + p.Group + "/" + p.Kind
		docs := store.CRDs(p.Group, p.Kind)
		switch {
		case len(docs) == 0:
			gaps = append(gaps, fmt.Sprintf("not measured: %s/%s's definition is not in the store -- once the spec mirrors it, add it with `make generate-kubernetes-schemas KIND=%s` (for a definition a platform serves, capture it by hand into %s)", p.Group, p.Kind, ks.Kind, upstreamschemas.DefaultDir))
		case len(docs) > 1:
			var paths []string
			for _, d := range docs {
				paths = append(paths, d.Path)
			}
			return nil, nil, nil, errors.Errorf("%s: the store holds %d definitions of %s/%s (%s) -- keep the one its installer installs", ks.Kind, len(docs), p.Group, p.Kind, strings.Join(paths, ", "))
		default:
			doc := docs[0]
			used[doc.Path] = true
			if gap := installerPinGap(doc.Pin, p.Installer, byKind); gap != "" {
				gaps = append(gaps, gap)
			}
			// Measured at the version the kind applies, never the
			// storage version: that is the schema its manifests meet.
			block, err := CRDVersionBlock(doc.Body, p.Version)
			if err != nil {
				return nil, nil, nil, errors.Wrapf(err, "%s: reading %s", ks.Kind, doc.Path)
			}
			sources = append(sources, measuredSource{key: key, pin: doc.Pin, block: block})
		}
	}
	sort.Strings(gaps)
	return sources, gaps, external, nil
}

// pickValues chooses a chart's stored values (and values schema) at the
// version the module installs, or, when the store holds another version
// only, the newest it holds -- the stale-pin finding then names both.
func pickValues(docs []upstreamschemas.Document, version string) (values, schema *upstreamschemas.Document, at string) {
	byVersion := map[string][2]*upstreamschemas.Document{}
	var versions []string
	for i := range docs {
		d := &docs[i]
		pair := byVersion[d.Pin.Version]
		switch d.Type {
		case upstreamschemas.Values:
			pair[0] = d
		case upstreamschemas.ValuesSchema:
			pair[1] = d
		default:
			continue
		}
		if _, seen := byVersion[d.Pin.Version]; !seen {
			versions = append(versions, d.Pin.Version)
		}
		byVersion[d.Pin.Version] = pair
	}
	if pair, ok := byVersion[version]; ok && pair[0] != nil {
		return pair[0], pair[1], version
	}
	sort.Strings(versions)
	for i := len(versions) - 1; i >= 0; i-- {
		if pair := byVersion[versions[i]]; pair[0] != nil {
			return pair[0], pair[1], versions[i]
		}
	}
	return nil, nil, ""
}

// installerPinGap checks a projection kind's stored definition against what
// its installer's module installs: the same chart or bundle family at
// another version is a stale pin; a definition whose upstream the installer
// does not install at all is named too. A definition with no installer (one
// a platform serves) carries its pin in its own header, and nothing in the
// tree can contradict it.
func installerPinGap(pin upstreamschemas.Pin, installer string, byKind map[string]KindSource) string {
	if installer == "" || pin.Kind == upstreamschemas.PinServed {
		return ""
	}
	ks, ok := byKind[installer]
	if !ok {
		return fmt.Sprintf("the installer %s is not a Kubernetes kind the census knows", installer)
	}
	var installs []upstreamschemas.Pin
	for _, r := range ks.Releases {
		if r.Unresolved == "" {
			installs = append(installs, r.Chart)
		}
	}
	for _, c := range ks.CRDInstalls {
		if c.Unresolved == "" {
			installs = append(installs, c.Pin)
		}
	}
	for _, p := range installs {
		// A bundle's release assets sit side by side, and a module may pick
		// among them by a spec switch (agent-sandbox's sandbox.yaml, or
		// sandbox-with-extensions.yaml when extensions are on): an asset
		// from the same release directory is the same upstream release.
		if p.Family() == pin.Family() || (p.Kind == upstreamschemas.PinBundle && pin.Kind == upstreamschemas.PinBundle && bundleDir(p.Source) == bundleDir(pin.Source)) {
			if p.Version == pin.Version {
				return ""
			}
			return fmt.Sprintf("stale pin: %s installs %s, but the store holds %s -- %s", installer, p, pin, regenerateDefinitions)
		}
	}
	if pin.Kind == upstreamschemas.PinBundle {
		for _, url := range ks.Fetches {
			if url == pin.BundleURL() {
				return ""
			}
			if v, ok := templateVersion(pin.Source, url); ok {
				return fmt.Sprintf("stale pin: %s fetches %s, but the store holds %s -- %s", installer, pin.At(v), pin, regenerateDefinitions)
			}
		}
	}
	return fmt.Sprintf("the store holds %s, which %s does not install -- the definition came from somewhere its installer no longer reads", pin, installer)
}

// bundleDir is a bundle URL template without its last path segment: the
// release directory its assets share.
func bundleDir(template string) string {
	if i := strings.LastIndex(template, "/"); i > 0 {
		return template[:i]
	}
	return template
}

// templateVersion reads the version a URL carries in a bundle pin's
// {{version}} slot, when the URL is that template at some version.
func templateVersion(template, url string) (string, bool) {
	parts := strings.SplitN(template, "{{version}}", 2)
	if len(parts) != 2 {
		return "", false
	}
	re, err := regexp.Compile("^" + regexp.QuoteMeta(parts[0]) + `([^/]+)` + regexp.QuoteMeta(parts[1]) + "$")
	if err != nil {
		return "", false
	}
	m := re.FindStringSubmatch(url)
	if m == nil {
		return "", false
	}
	return m[1], true
}

// translateManifest copies a kind's judgment into the JSON grammar the lane
// matches in: every spec-side path (specRoot, a mapping's spec, a
// specExclusions field) is translated through the kind's census; upstream
// paths are already upstream's own.
func translateManifest(m *Manifest, spec KubernetesSpecCensus) *Manifest {
	out := &Manifest{Resources: map[string]*ResourceManifest{}}
	for key, rm := range m.Resources {
		c := *rm
		if c.SpecRoot != "" {
			c.SpecRoot = spec.translateSpecPath(c.SpecRoot)
		}
		c.Mappings = nil
		for _, mp := range rm.Mappings {
			mp.Spec = spec.translateSpecPath(mp.Spec)
			c.Mappings = append(c.Mappings, mp)
		}
		out.Resources[key] = &c
	}
	for _, ex := range m.SpecExclusions {
		ex.Field = spec.translateSpecPath(ex.Field)
		out.SpecExclusions = append(out.SpecExclusions, ex)
	}
	return out
}

// unmarkedIntOrString lists, in proto paths, the spec fields an upstream
// Kubernetes IntOrString setting matched that are plain strings without the
// kubernetes_int_or_string marker. Such a field refuses the number Kubernetes
// takes there (`maxUnavailable: 1`), and its projection writes the value as
// text, which Kubernetes reads as a malformed percentage or port name.
func unmarkedIntOrString(matched []string, spec KubernetesSpecCensus) []string {
	seen := map[string]bool{}
	var out []string
	for _, j := range matched {
		if !spec.UnmarkedStrings[j] || seen[j] {
			continue
		}
		seen[j] = true
		out = append(out, spec.protoPathOf(j))
	}
	sort.Strings(out)
	return out
}

// unmarkedIntOrStringFinding is the gate's sentence for one unmarked field.
func unmarkedIntOrStringFinding(field string) string {
	return fmt.Sprintf("%s takes a Kubernetes IntOrString but is a plain string -- mark it "+
		"(dev.planton.shared.options.kubernetes_int_or_string) = true so a manifest takes a number there and every engine writes it as Kubernetes reads it", field)
}
