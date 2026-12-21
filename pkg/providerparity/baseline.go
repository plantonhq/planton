//go:build !codegen
// +build !codegen

// Baseline of accepted provider-parity gaps and the gate that compares live
// findings against it -- the pkg/anatomy / pkg/secretcoverage burn-down
// shape (a reader who knows one knows all three). Entries are baseline KEYS,
// one per kind or resource, never per argument: the file reads as the depth
// and breadth work lists and burns down one line per closed kind or judged
// resource. The permanent record lives in the manifests and the dispositions
// ledger; this file only holds what has not been judged YET.

package providerparity

import (
	"os"
	"sort"
	"strings"

	"github.com/pkg/errors"
	"gopkg.in/yaml.v3"
)

// DefaultBaselinePath is repo-root-relative (where the CLI and CI run).
const DefaultBaselinePath = "pkg/providerparity/baseline.yaml"

const baselineHeader = `# Provider-parity baseline -- the accepted backlog of parity gaps: kinds not
# yet at total accounting against the pinned provider, GA resources whose
# breadth disposition is not recorded yet, and provider blocks not yet at
# total provider-config accounting. This list trends to 0. It grows only in
# the change that moves a provider to a newer release (the canonical lock and
# its schema artifact move together, and the findings that follow are the
# move's migration work list), or a Kubernetes kind's module to a newer chart
# or definition; once in the change that enrolls a provider, which seeds that
# provider's backlog; and when a Kubernetes kind joins that the lane cannot
# measure yet (its finding names what would make it measurable), or a shared
# Kubernetes type is first measured (a curated message declared in
# catalog/kubernetes/shared-types-parity.yaml, whose gaps every kind using it
# shares), or the Kubernetes API those types are measured against moves to a
# newer release. Otherwise it only shrinks. A gap that needs only a judgment (a rename, a value the module
# sets, a deprecated field) is recorded as that judgment in the kind's
# manifest, never listed here. The permanent record
# lives in each kind's iac/provider-parity.yaml, each provider's
# provider-config-parity.yaml, catalog/kubernetes/shared-types-parity.yaml,
# and pkg/providerparity/dispositions/.
#
# The CI guardrail (go test ./pkg/providerparity/...) fails when:
#   - a finding appears for a kind/resource/provider NOT listed here (new gap
#     shipped, or a pin bump surfaced migration work), or
#   - a listed entry has no findings left (it was closed -- remove it here).
#
# Entry format: kind:<Kind> | resource:<terraform resource type> | provider:<cloud>
#   | admission:<resource> | type:<shared Kubernetes type> | definition:<pin>
# A projection kind measured against its own stored definition
# (projection:<Kind>) is never listed: the gate refuses it, so its spec
# stays a full mirror of the definition.
# Regenerate with:  PLANTON_REGEN_PROVIDERPARITY_BASELINE=1 go test ./pkg/providerparity/
`

type baselineDoc struct {
	Entries []string `yaml:"entries"`
}

// LoadBaseline reads the accepted-gap set from a baseline file.
func LoadBaseline(path string) (map[string]bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc baselineDoc
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, errors.Wrapf(err, "parse baseline %s", path)
	}
	set := make(map[string]bool, len(doc.Entries))
	for _, e := range doc.Entries {
		set[e] = true
	}
	return set, nil
}

// WriteBaseline writes the current findings' baseline keys as the accepted
// baseline, one line per kind/resource, sorted.
func WriteBaseline(path string, findings []Finding) error {
	keys := map[string]bool{}
	for _, f := range findings {
		if strings.HasPrefix(f.BaselineKey, ProjectionKeyPrefix) {
			continue
		}
		keys[f.BaselineKey] = true
	}
	sorted := make([]string, 0, len(keys))
	for k := range keys {
		sorted = append(sorted, k)
	}
	sort.Strings(sorted)
	var b strings.Builder
	b.WriteString(baselineHeader)
	if len(sorted) == 0 {
		b.WriteString("entries: []\n")
	} else {
		b.WriteString("entries:\n")
		for _, k := range sorted {
			b.WriteString("  - " + k + "\n")
		}
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// ProjectionKeyPrefix keys the findings of a Kubernetes projection kind
// measured against its own stored CustomResourceDefinition. The gate never
// accepts such a key from the baseline, and WriteBaseline never writes one:
// a projection kind's spec mirrors its definition, so a definition is stored
// only once the spec mirrors it, and every field a newer definition adds is
// modeled (or recorded as an exclusion) in the change that stores it. This
// is what keeps an unmodeled served field a hard failure -- the coverage half
// of the projection promise, whose type-for-type half is the mirror test in
// pkg/kubernetes/manifestprojection.
const ProjectionKeyPrefix = "projection:"

// GateResult is the verdict of comparing live findings to the baseline.
type GateResult struct {
	// NewFindings hit kinds/resources the baseline does not list -- a new
	// gap shipped, or a pin bump surfaced migration work.
	NewFindings []Finding
	// StaleEntries are baseline keys with no findings left -- closed;
	// remove them so the ledger only ever shrinks truthfully.
	StaleEntries []string
}

// OK reports whether the gate passes.
func (g GateResult) OK() bool {
	return len(g.NewFindings) == 0 && len(g.StaleEntries) == 0
}

// Gate compares findings against the accepted baseline. It is the single
// source of truth for the CI test and the CLI --check, so the two can never
// disagree.
func Gate(findings []Finding, baseline map[string]bool) GateResult {
	var res GateResult
	current := map[string]bool{}
	for _, f := range findings {
		current[f.BaselineKey] = true
		if !baseline[f.BaselineKey] || strings.HasPrefix(f.BaselineKey, ProjectionKeyPrefix) {
			res.NewFindings = append(res.NewFindings, f)
		}
	}
	for key := range baseline {
		// A projection key in the baseline is never an accepted gap: with
		// findings it fails as new above, without them it is stale here.
		if !current[key] || strings.HasPrefix(key, ProjectionKeyPrefix) {
			res.StaleEntries = append(res.StaleEntries, key)
		}
	}
	sort.Slice(res.NewFindings, func(i, j int) bool {
		if res.NewFindings[i].BaselineKey != res.NewFindings[j].BaselineKey {
			return res.NewFindings[i].BaselineKey < res.NewFindings[j].BaselineKey
		}
		return res.NewFindings[i].Detail < res.NewFindings[j].Detail
	})
	sort.Strings(res.StaleEntries)
	return res
}
