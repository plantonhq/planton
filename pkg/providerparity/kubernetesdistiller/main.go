//go:build !codegen
// +build !codegen

// Writes the upstream definitions Kubernetes catalog kinds are measured
// against into the committed store, pkg/kubernetes/upstreamschemas/definitions
// (see that package for the file format and who reads it).
//
// Two kinds of document are written, each upstream's own bytes under the
// store's comment header:
//
//   - definitions/values/<chart>@<version>.yaml: the values.yaml of every
//     chart a module's helm_release installs, and, when the chart ships one,
//     definitions/values/<chart>@<version>.schema.yaml: its values.schema.json
//     (JSON is YAML, so it carries the same header).
//   - definitions/crds/<group>_<plural>.yaml: the CustomResourceDefinition of
//     every projection kind (kubernetes_manifest_projection), found in what
//     the kind's prerequisite installs: that kind's chart releases (their
//     crds/ directories, subcharts included, then their templates), its
//     derived CRD sources (local.helm_crds_args), or the manifests its
//     `data "http"` blocks download.
//   - definitions/openapi/kubernetes-<group>-<version>@<release>.yaml: the
//     OpenAPI v3 document Kubernetes publishes for each API group the catalog
//     is measured against (core/v1, apps/v1, batch/v1;
//     providerparity.KubernetesAPIGroups), at the release
//     catalog/kubernetes/shared-types-parity.yaml names (kubernetesApi): the
//     definition of Kubernetes' own types and of the built-in objects
//     modules apply.
//
// The version is never chosen here. Every pin comes from what each module
// installs when its manifest sets nothing, as providerparity's
// KubernetesSourceCensus reads it, so the store holds exactly the releases the
// catalog deploys; moving a module's pin and re-running replaces the older
// release's files rather than accumulating them, and a file no module names
// any more is removed.
//
// A projection kind's definition is refreshed when the store already holds
// it, and added only when asked (--add <Kind>, `make
// generate-kubernetes-schemas KIND=<Kind>`). Adding a definition is the
// moment a projection kind is held to it, type for type, by
// pkg/kubernetes/manifestprojection's mirror test: a kind is added once its
// spec mirrors the definition, never as a side effect of refreshing another
// kind's pin. The run lists every projection kind whose definition is not
// stored yet.
//
// A served definition (a projection kind with no installer, such as GKE's
// ComputeClass) is never fetched: no URL publishes it. Its file is captured
// from a cluster by hand, by the command its header records, and this tool
// keeps it as it is. Likewise a source that fails to fetch, or a projection
// whose definition its installer does not install with the spec left unset,
// keeps whatever the store already holds for it, and the run says so.
//
// Running it twice writes byte-identical files.
//
// Run via Makefile: make generate-kubernetes-schemas
//
//	go run ./pkg/providerparity/kubernetesdistiller
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/plantonhq/planton/pkg/kubernetes/helmcrds"
	"github.com/plantonhq/planton/pkg/kubernetes/upstreamschemas"
	"github.com/plantonhq/planton/pkg/providerparity"
	"github.com/plantonhq/planton/shared/catalogkind"
	"sigs.k8s.io/yaml"
)

const regenerate = "Written by `make generate-kubernetes-schemas`; never edit by hand."

func main() {
	var repoRoot, outDir string
	var add kindList
	flag.StringVar(&repoRoot, "repo-root", ".", "the repository root, where the catalog's modules are read from")
	flag.StringVar(&outDir, "out-dir", upstreamschemas.DefaultDir, "the store's definitions directory")
	flag.Var(&add, "add", "a projection kind whose definition to add to the store (repeatable); stored definitions are always refreshed")
	flag.Parse()

	stored := map[string]bool{}
	storedPins := map[string]upstreamschemas.Pin{}
	if _, err := os.Stat(outDir); err == nil {
		existing, err := upstreamschemas.Load(outDir)
		if err != nil {
			fatal("reading the store: %v", err)
		}
		for _, doc := range existing.Documents {
			if doc.Type == upstreamschemas.CRD {
				stored[doc.Group+"/"+doc.Kind] = true
				storedPins[doc.Group+"/"+doc.Kind] = doc.Pin
			}
		}
	}

	census, err := providerparity.KubernetesSourceCensus(repoRoot)
	if err != nil {
		fatal("reading what each Kubernetes module installs: %v", err)
	}
	d := &distiller{
		ctx:        context.Background(),
		outDir:     outDir,
		files:      map[string][]byte{},
		charts:     map[string]*loadedChart{},
		bundles:    map[string]bundleResult{},
		keepPins:   map[string]bool{},
		keepCRDs:   map[string]bool{},
		stored:     stored,
		storedPins: storedPins,
		toAdd:      map[string]bool{},
	}
	for _, kind := range add {
		d.toAdd[kind] = true
	}
	shared, err := providerparity.LoadSharedTypesManifest(repoRoot, catalogkind.CatalogProvider_kubernetes)
	if err != nil {
		fatal("reading the shared types' manifest: %v", err)
	}
	d.values(census)
	d.projections(census)
	d.kubernetesAPI(shared)
	removed, err := d.sweep()
	if err != nil {
		fatal("%v", err)
	}
	written, err := d.write()
	if err != nil {
		fatal("%v", err)
	}

	fmt.Printf("%d documents (%d changed), %d removed, in %s\n", len(d.files), written, len(removed), outDir)
	for _, path := range removed {
		fmt.Printf("  removed %s\n", path)
	}
	for _, note := range d.kept {
		fmt.Printf("  kept: %s\n", note)
	}
	if len(d.notStored) > 0 {
		fmt.Printf("%d projection kind(s) are not measured: their definitions are not stored. Add one once its spec mirrors the definition with `make generate-kubernetes-schemas KIND=<Kind>`:\n", len(d.notStored))
		for _, kind := range d.notStored {
			fmt.Printf("  %s\n", kind)
		}
	}
	if len(d.failures) > 0 {
		fmt.Fprintf(os.Stderr, "kubernetes distiller: %d source(s) failed; their stored files were kept as they were:\n", len(d.failures))
		for _, f := range d.failures {
			fmt.Fprintf(os.Stderr, "  - %s\n", f)
		}
		os.Exit(1)
	}
}

// distiller accumulates the store's next contents before anything touches
// the tree.
type distiller struct {
	ctx    context.Context
	outDir string
	// files is the store's next contents, path to bytes.
	files map[string][]byte
	// charts and bundles are fetched once per pin or URL.
	charts  map[string]*loadedChart
	bundles map[string]bundleResult
	// keepPins (chart families) and keepCRDs ("<group>/<Kind>") name stored
	// documents the sweep must leave alone: their source failed, or was
	// not found where its installer installs.
	keepPins map[string]bool
	keepCRDs map[string]bool
	failures []string
	kept     []string
	// stored ("<group>/<Kind>") are the projection definitions the store
	// held when the run began: refreshed. toAdd are the projection kinds the
	// run was asked to add. notStored lists every other projection kind.
	stored    map[string]bool
	toAdd     map[string]bool
	notStored []string
	// storedPins ("<group>/<Kind>") is the pin each stored projection
	// definition names, for a definition its installer ships in a release
	// asset it applies only when a setting turns it on (see releaseSibling).
	storedPins map[string]upstreamschemas.Pin
}

// kindList is a repeatable flag of kind names.
type kindList []string

func (k *kindList) String() string     { return strings.Join(*k, ",") }
func (k *kindList) Set(v string) error { *k = append(*k, v); return nil }

// ---------------------------------------------------------------------------
// Chart values
// ---------------------------------------------------------------------------

// values writes every resolved helm_release chart's values (and values
// schema), each chart release once.
func (d *distiller) values(census []providerparity.KindSource) {
	pins := map[string]upstreamschemas.Pin{}
	for _, ks := range census {
		for _, r := range ks.Releases {
			if r.Unresolved == "" {
				pins[r.Chart.String()] = r.Chart
			}
		}
	}
	for _, key := range sortedKeys(pins) {
		pin := pins[key]
		chart, err := d.chart(pin)
		if err != nil {
			d.fail(pin.Family(), "", fmt.Sprintf("%s: %v", pin, err))
			continue
		}
		name := pin.ChartName() + "@" + pin.Version
		from := fmt.Sprintf("at chart version %s, from %s, as the module installs it.", pin.Version, pin.ChartRepository())
		d.add(filepath.Join("values", name+".yaml"),
			upstreamschemas.Header(pin, upstreamschemas.Values, wrap(pin.ChartName()+"'s values.yaml "+from+" "+regenerate)),
			chart.Values)
		if chart.ValuesSchema != nil {
			d.add(filepath.Join("values", name+".schema.yaml"),
				upstreamschemas.Header(pin, upstreamschemas.ValuesSchema, wrap(pin.ChartName()+"'s values.schema.json "+from+" "+regenerate)),
				chart.ValuesSchema)
		}
	}
}

// ---------------------------------------------------------------------------
// Projection CRDs
// ---------------------------------------------------------------------------

// projections writes every projection kind's CustomResourceDefinition, found
// in what its installer installs.
func (d *distiller) projections(census []providerparity.KindSource) {
	byKind := map[string]providerparity.KindSource{}
	for _, ks := range census {
		byKind[ks.Kind] = ks
	}
	for _, ks := range census {
		p := ks.Projection
		if p == nil || p.Installer == "" {
			continue // not a projection, or a served definition: captured by hand
		}
		gk := p.Group + "/" + p.Kind
		if !d.stored[gk] && !d.toAdd[ks.Kind] {
			d.notStored = append(d.notStored, ks.Kind)
			continue
		}
		installer, ok := byKind[p.Installer]
		if !ok {
			d.fail("", gk, fmt.Sprintf("%s: its installer %s is not a Kubernetes kind the census knows", ks.Kind, p.Installer))
			continue
		}
		found, err := d.findCRD(installer, p.Group, p.Kind)
		if err != nil {
			d.fail("", gk, fmt.Sprintf("%s (%s): %v", ks.Kind, gk, err))
			continue
		}
		if found == nil {
			found, err = d.releaseSibling(installer, d.storedPins[gk], p.Group, p.Kind)
			if err != nil {
				d.fail("", gk, fmt.Sprintf("%s (%s): %v", ks.Kind, gk, err))
				continue
			}
		}
		if found == nil {
			d.keepCRDs[gk] = true
			d.kept = append(d.kept, fmt.Sprintf("%s: %s installs no %s with its spec left unset; the stored definition, if any, is left as it is", ks.Kind, p.Installer, gk))
			continue
		}
		note := append(wrap(fmt.Sprintf("The %s custom resource definition (%s) as %s carries it at %s, the release %s installs, and the one the %s spec mirrors.",
			p.Kind, p.Group, found.origin, found.pin.Version, p.Installer, ks.Kind)),
			wrap("It is upstream's own document, byte for byte. "+regenerate+" When the installer's pin moves, re-run it: it replaces this file, header and all.")...)
		d.add(filepath.Join("crds", p.Group+"_"+found.plural+".yaml"),
			upstreamschemas.Header(found.pin, upstreamschemas.CRD, note), found.body)
	}
}

// releaseSibling refreshes a stored definition its installer does not apply
// with the spec left unset, but ships in a sibling asset of a release it
// does apply: agent-sandbox publishes sandbox.yaml and, beside it,
// sandbox-with-extensions.yaml, applied only when the extensions are turned
// on. The stored definition's own asset is fetched at the release the
// installer's applied asset resolves to, so moving the installer's pin moves
// every definition of that release together. It returns nil, nil when the
// stored pin is not a bundle, or no applied bundle shares its release.
func (d *distiller) releaseSibling(installer providerparity.KindSource, stored upstreamschemas.Pin, group, kind string) (*foundCRD, error) {
	if stored.Kind != upstreamschemas.PinBundle {
		return nil, nil
	}
	release, ok := releasePrefix(stored.Source)
	if !ok {
		return nil, nil
	}
	for _, c := range installer.CRDInstalls {
		if c.Unresolved != "" || c.Pin.Kind != upstreamschemas.PinBundle {
			continue
		}
		if prefix, ok := releasePrefix(c.Pin.Source); !ok || prefix != release {
			continue
		}
		pin := upstreamschemas.Pin{Kind: upstreamschemas.PinBundle, Source: stored.Source, Version: c.Pin.Version}
		crds, err := d.bundle(installer.Kind, pin)
		if err != nil {
			return nil, fmt.Errorf("%s: %v", pin, err)
		}
		for _, crd := range crds {
			id, err := identify(crd.YAML)
			if err != nil {
				return nil, fmt.Errorf("%s: %s: %v", pin, crd.Name, err)
			}
			if id.group == group && id.kind == kind {
				return &foundCRD{pin: pin, origin: "the manifest " + pin.BundleURL(), plural: id.plural, body: []byte(upstreamBody(crd.YAML))}, nil
			}
		}
	}
	return nil, nil
}

// releasePrefix is a bundle URL template up to and including its version
// segment: two assets of one release share it.
func releasePrefix(template string) (string, bool) {
	i := strings.Index(template, "{{version}}")
	if i < 0 {
		return "", false
	}
	return template[:i+len("{{version}}")], true
}

// foundCRD is a projection kind's definition, where it was found.
type foundCRD struct {
	pin    upstreamschemas.Pin
	origin string // for the header: what carried it
	plural string
	body   []byte
}

// findCRD looks for group/kind in what an installer installs: its derived
// CRD sources first (they are what the module applies as CRDs), then its
// chart releases, then the manifests it downloads. It returns nil, nil when
// none carries it.
func (d *distiller) findCRD(installer providerparity.KindSource, group, kind string) (*foundCRD, error) {
	var errs []string
	try := func(pin upstreamschemas.Pin, origin string, crds []helmcrds.CRD, err error) *foundCRD {
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", pin, err))
			return nil
		}
		for _, c := range crds {
			id, err := identify(c.YAML)
			if err != nil {
				errs = append(errs, fmt.Sprintf("%s: %s: %v", pin, c.Name, err))
				continue
			}
			if id.group == group && id.kind == kind {
				return &foundCRD{pin: pin, origin: origin, plural: id.plural, body: []byte(upstreamBody(c.YAML))}
			}
		}
		return nil
	}

	for _, c := range installer.CRDInstalls {
		if c.Unresolved != "" {
			continue
		}
		switch c.Pin.Kind {
		case upstreamschemas.PinChart:
			if f := d.chartCRD(c.Pin, group, kind, try); f != nil {
				return f, nil
			}
		case upstreamschemas.PinBundle:
			crds, err := d.bundle(installer.Kind, c.Pin)
			if f := try(c.Pin, "the manifest "+c.Pin.BundleURL(), crds, err); f != nil {
				return f, nil
			}
		}
	}
	for _, r := range installer.Releases {
		if r.Unresolved != "" {
			continue
		}
		if f := d.chartCRD(r.Chart, group, kind, try); f != nil {
			return f, nil
		}
	}
	for _, url := range installer.Fetches {
		pin, err := fetchPin(url)
		if err != nil {
			errs = append(errs, err.Error())
			continue
		}
		crds, err := d.bundle(installer.Kind, pin)
		if f := try(pin, "the manifest "+url, crds, err); f != nil {
			return f, nil
		}
	}
	if len(errs) > 0 {
		return nil, fmt.Errorf("not found, and %s", strings.Join(errs, "; "))
	}
	return nil, nil
}

// chartCRD looks for group/kind on a chart's crds/ surface (subcharts
// included), and only when it is not there, among the CRDs the chart
// templates, rendered with the chart's own default values.
func (d *distiller) chartCRD(pin upstreamschemas.Pin, group, kind string,
	try func(upstreamschemas.Pin, string, []helmcrds.CRD, error) *foundCRD) *foundCRD {
	from := fmt.Sprintf("chart %s from %s", pin.ChartName(), pin.ChartRepository())
	chart, err := d.chart(pin)
	if err != nil {
		return try(pin, from, nil, err)
	}
	if f := try(pin, from+" (its crds/ directories)", chart.CRDs, nil); f != nil {
		return f
	}
	lc := d.charts[pin.String()]
	if !lc.rendered {
		lc.rendered = true
		lc.templated, lc.renderErr = helmcrds.Upstream(d.ctx, chartSource(pin), pin.ChartName(), "default")
	}
	return try(pin, from+" (its templates, rendered with the chart's default values)", lc.templated, lc.renderErr)
}

// ---------------------------------------------------------------------------
// Fetching, once per release
// ---------------------------------------------------------------------------

type loadedChart struct {
	chart     helmcrds.Chart
	err       error
	rendered  bool
	templated []helmcrds.CRD
	renderErr error
}

func (d *distiller) chart(pin upstreamschemas.Pin) (helmcrds.Chart, error) {
	lc, ok := d.charts[pin.String()]
	if !ok {
		fmt.Fprintf(os.Stderr, "fetching %s\n", pin)
		chart, err := helmcrds.LoadChart(chartSource(pin))
		lc = &loadedChart{chart: chart, err: err}
		d.charts[pin.String()] = lc
	}
	return lc.chart, lc.err
}

func chartSource(pin upstreamschemas.Pin) helmcrds.Source {
	return helmcrds.Source{Repository: pin.ChartRepository(), Chart: pin.ChartName(), Version: pin.Version}
}

type bundleResult struct {
	crds []helmcrds.CRD
	err  error
}

// bundle fetches a bundle pin's manifest and keeps its
// CustomResourceDefinitions. installerKind names the bundle for helmcrds'
// texts; nothing here is applied, so it is never a cluster label.
func (d *distiller) bundle(installerKind string, pin upstreamschemas.Pin) ([]helmcrds.CRD, error) {
	url := pin.BundleURL()
	b, ok := d.bundles[url]
	if !ok {
		fmt.Fprintf(os.Stderr, "fetching %s\n", url)
		crds, err := helmcrds.Upstream(d.ctx, helmcrds.Source{
			BundleURLs: []string{pin.Source},
			Version:    pin.Version,
			BundleName: strings.ToLower(installerKind),
		}, "", "")
		b = bundleResult{crds: crds, err: err}
		d.bundles[url] = b
	}
	return b.crds, b.err
}

// ---------------------------------------------------------------------------
// Kubernetes' own API
// ---------------------------------------------------------------------------

// kubernetesAPI writes the OpenAPI document Kubernetes publishes for each
// API group the catalog is measured against, at the release the shared
// types' manifest names. Each is staged on every run, so the sweep keeps it;
// a failed fetch keeps what the store holds.
func (d *distiller) kubernetesAPI(manifest *providerparity.SharedTypesManifest) {
	if manifest == nil {
		return
	}
	for _, g := range providerparity.KubernetesAPIGroups {
		pin := g.Pin(manifest.KubernetesAPI)
		body, err := d.get(pin.BundleURL())
		if err != nil {
			d.fail(pin.Family(), "", fmt.Sprintf("%s: %v", pin, err))
			continue
		}
		d.add(filepath.Join("openapi", g.FileName()+"@"+pin.Version+".yaml"),
			upstreamschemas.Header(pin, upstreamschemas.OpenAPI, wrap("Kubernetes' published OpenAPI v3 for its "+g.Name()+" API, at "+pin.Version+
				", the release catalog/kubernetes/"+providerparity.SharedTypesManifestFileName+" names (kubernetesApi). "+regenerate)),
			body)
	}
}

// get fetches one document as published.
func (d *distiller) get(url string) ([]byte, error) {
	fmt.Fprintf(os.Stderr, "fetching %s\n", url)
	req, err := http.NewRequestWithContext(d.ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return io.ReadAll(resp.Body)
}

// versionSegment is a path segment that is a release version: 1.30.3,
// v1.6.1, v2.0.0-rc.1.
var versionSegment = regexp.MustCompile(`^v?\d+\.\d+\.\d+([-+][0-9A-Za-z.-]+)?$`)

// fetchPin turns a URL a module downloads into a bundle pin: the one path
// segment that is a version becomes {{version}}. A URL with no such segment,
// or several, cannot be pinned without guessing, so it is refused.
func fetchPin(url string) (upstreamschemas.Pin, error) {
	scheme, rest, ok := strings.Cut(url, "://")
	if !ok {
		return upstreamschemas.Pin{}, fmt.Errorf("%s is not an absolute URL", url)
	}
	segments := strings.Split(rest, "/")
	at := -1
	for i, s := range segments[1:] { // segments[0] is the host
		if versionSegment.MatchString(s) {
			if at >= 0 {
				return upstreamschemas.Pin{}, fmt.Errorf("%s has several path segments that read as a version (%s, %s): the release it names is ambiguous", url, segments[at], s)
			}
			at = i + 1
		}
	}
	if at < 0 {
		return upstreamschemas.Pin{}, fmt.Errorf("%s has no path segment that reads as a version, so the release it names cannot be pinned", url)
	}
	version := segments[at]
	segments[at] = "{{version}}"
	return upstreamschemas.Pin{Kind: upstreamschemas.PinBundle, Source: scheme + "://" + strings.Join(segments, "/"), Version: version}, nil
}

// ---------------------------------------------------------------------------
// Documents
// ---------------------------------------------------------------------------

type crdIdentity struct{ group, kind, plural string }

func identify(doc string) (crdIdentity, error) {
	var crd struct {
		Spec struct {
			Group string `json:"group"`
			Names struct {
				Kind   string `json:"kind"`
				Plural string `json:"plural"`
			} `json:"names"`
		} `json:"spec"`
	}
	if err := yaml.Unmarshal([]byte(doc), &crd); err != nil {
		return crdIdentity{}, err
	}
	if crd.Spec.Group == "" || crd.Spec.Names.Kind == "" || crd.Spec.Names.Plural == "" {
		return crdIdentity{}, fmt.Errorf("carries no spec.group, spec.names.kind and spec.names.plural")
	}
	return crdIdentity{crd.Spec.Group, crd.Spec.Names.Kind, crd.Spec.Names.Plural}, nil
}

// upstreamBody is one CRD document as upstream published it, without the
// comment lines in front of it: in a multi-document manifest they belong to
// the manifest (its license header) or to Helm's render (its "# Source:"
// line), never to the one definition stored.
func upstreamBody(doc string) string {
	for {
		line, rest, ok := strings.Cut(doc, "\n")
		if !ok || (strings.TrimSpace(line) != "" && !strings.HasPrefix(strings.TrimSpace(line), "#")) {
			return doc
		}
		doc = rest
	}
}

// add stages one document. Two sources writing different bytes to one path
// is a defect in the naming, never resolved by last-writer-wins.
func (d *distiller) add(rel, header string, body []byte) {
	path := filepath.Join(d.outDir, rel)
	content := append([]byte(header), body...)
	if prior, ok := d.files[path]; ok && !bytes.Equal(prior, content) {
		fatal("%s would be written by two different sources -- the file naming no longer tells them apart", path)
	}
	if _, err := upstreamschemas.ParseDocument(path, content); err != nil {
		fatal("the document written to %s would not load: %v", path, err)
	}
	d.files[path] = content
}

func (d *distiller) fail(family, gk, message string) {
	if family != "" {
		d.keepPins[family] = true
	}
	if gk != "" {
		d.keepCRDs[gk] = true
	}
	d.failures = append(d.failures, message)
}

// sweep removes every stored document no source names any more: an older
// release of a chart or definition this run rewrote, or one whose module
// stopped installing it. Served definitions, and documents whose source
// failed or was not found this run, stay.
func (d *distiller) sweep() ([]string, error) {
	if _, err := os.Stat(d.outDir); os.IsNotExist(err) {
		return nil, nil
	}
	store, err := upstreamschemas.Load(d.outDir)
	if err != nil {
		return nil, err
	}
	var removed []string
	for _, doc := range store.Documents {
		switch {
		case d.files[doc.Path] != nil,
			doc.Pin.Kind == upstreamschemas.PinServed,
			doc.Type == upstreamschemas.CRD && d.keepCRDs[doc.Group+"/"+doc.Kind],
			doc.Type != upstreamschemas.CRD && d.keepPins[doc.Pin.Family()]:
			continue
		}
		if err := os.Remove(doc.Path); err != nil {
			return nil, err
		}
		removed = append(removed, doc.Path)
	}
	return removed, nil
}

// write puts every staged document in place, touching only files whose
// bytes change.
func (d *distiller) write() (int, error) {
	changed := 0
	for _, path := range sortedKeys(d.files) {
		content := d.files[path]
		if prior, err := os.ReadFile(path); err == nil && bytes.Equal(prior, content) {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return changed, err
		}
		if err := os.WriteFile(path, content, 0o644); err != nil {
			return changed, err
		}
		changed++
	}
	return changed, nil
}

// wrap breaks a note into header lines of at most 76 characters (a longer
// word, such as a URL, stands on its own line). A `code span` is never
// broken.
func wrap(text string) []string {
	var words []string
	for _, word := range strings.Fields(text) {
		if n := len(words); n > 0 && strings.Count(words[n-1], "`")%2 == 1 {
			words[n-1] += " " + word
			continue
		}
		words = append(words, word)
	}
	var lines []string
	line := ""
	for _, word := range words {
		if line != "" && len(line)+1+len(word) > 76 {
			lines = append(lines, line)
			line = word
			continue
		}
		if line != "" {
			line += " "
		}
		line += word
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "kubernetes distiller: "+format+"\n", args...)
	os.Exit(1)
}
