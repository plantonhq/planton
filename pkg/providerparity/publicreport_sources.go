//go:build !codegen
// +build !codegen

// The sources lane's public parity page: the Kubernetes catalog measured
// against the upstream definitions its modules install. A sibling of
// RenderPublicReport under the same rules -- rendered only from the
// accounting and the E2E proofs, deterministic, drift-gated once committed,
// never a claim of achieved parity -- with the lane's own shape: the pins
// measured instead of a provider schema, per-kind gap lists a stranger can
// act on, the kinds not measured yet with the reason, and no breadth
// section, because which Kubernetes kinds exist follows demand.

package providerparity

import (
	"fmt"
	"path"
	"strings"

	"github.com/plantonhq/planton/pkg/kubernetes/upstreamschemas"
)

// sourcesGapListCap bounds each kind's gap list on the page; the CLI's
// --kind lists the rest. A kind with thousands of open settings would
// otherwise bury the page.
const sourcesGapListCap = 50

// RenderSourcesReport renders the sources lane's page from an already-built
// accounting. Pure and deterministic: no timestamps (freshness is the pins
// named on the page), every section in the accounting's own order.
func RenderSourcesReport(acc Accounting, proofs map[string]E2EProof) string {
	var b strings.Builder
	providerTitle := providerDisplayName(acc.CloudProvider)

	fmt.Fprintf(&b, `---
title: "%s Parity"
description: "Measured parity of the %s catalog against the upstream definitions its modules install"
icon: "check-circle"
order: 90
---

<!-- GENERATED FILE -- DO NOT EDIT.
     Rendered from the stored upstream definitions, the kind registry, the
     Kubernetes modules, the per-kind provider-parity manifests, and the
     E2E profiles.
     parameters: provider=%s lane=%s
     Regenerate: make generate-provider-parity-report -->

# %s Parity

This catalog is **built for 100%% parity** with the software it installs:
every setting of the upstream Helm chart or custom resource a kind deploys
is representable through the kind, or carries a recorded reason why it is
not -- omission is a decision, never an accident. This page is the
measurement, generated from the same accounting that gates the repository's
CI. It makes no achieved-parity claim: a kind counts as PROVEN only when
live end-to-end runs pass on every IaC engine it runs on, and the tables
below show exactly how far that has progressed.

## What is measured

Kubernetes has no single provider schema to measure against. Each kind is
measured against the upstream definitions its own module installs: the
values of the Helm chart it installs, or the CustomResourceDefinition of the
custom resource it creates, at the version the module installs by default.
Every upstream setting is one of:

- **matched** -- a spec field writes it under the same JSON key and path;
- **mapped** -- a spec field of another name writes it, recorded in the
  kind's `+"`iac/provider-parity.yaml`"+`;
- **module-owned** -- the module sets it itself, by recorded judgment;
- **excluded** -- deliberately not offered, with the reason recorded in the
  same file;
- **delegated** -- the value is one of Kubernetes' own types (a pod's
  affinity, a container's resources), which the kind models with a shared
  type: the type is measured once against the API Kubernetes publishes
  (below), and the kind is accounted only when the type is.

In reverse, every spec field must reach an upstream setting or carry a
recorded reason. **Accounted** means both directions hold with no
unexplained gap. **Proven** means live end-to-end runs passed on every IaC
engine the kind runs on.

Breadth is demand-driven for Kubernetes: which kinds exist follows what
people need to run, and every kind the catalog admits is held to full depth.

`, providerTitle, providerTitle, acc.CloudProvider, LaneSources, providerTitle)

	var measured, notMeasured []KindAccounting
	accounted, proven := 0, 0
	for _, k := range acc.Kinds {
		// Live proof is independent of measurement: a kind not measured yet
		// can still be proven to deploy.
		if proofs[k.Kind].Proven() {
			proven++
		}
		if k.NotMeasured != "" {
			notMeasured = append(notMeasured, k)
			continue
		}
		measured = append(measured, k)
		if k.Accounted() {
			accounted++
		}
	}

	// Measurement baseline: every pin measured, with the number of kinds
	// measured against it.
	// A kind reaches a pin directly (its own sources) or through the shared
	// types it delegates to (each measured against Kubernetes' API).
	typePin := map[string]string{}
	for _, t := range acc.SharedTypes {
		if len(t.Sources) > 0 {
			typePin[t.Kind] = t.Sources[0]
		}
	}
	kindsPerPin := map[string]int{}
	for _, k := range measured {
		reached := map[string]bool{}
		for _, s := range k.Sources {
			reached[s] = true
		}
		for _, t := range k.DelegatedTo {
			if p := typePin[t]; p != "" {
				reached[p] = true
			}
		}
		for p := range reached {
			kindsPerPin[p]++
		}
	}
	b.WriteString("## Measurement baseline\n\n")
	fmt.Fprintf(&b, "**%d of %d kinds measured; %d at total accounting; %d proven live.**\n\n",
		len(measured), len(acc.Kinds), accounted, proven)
	if len(acc.Sources) > 0 {
		b.WriteString("Every upstream definition measured, at the exact release it was taken from:\n\n")
		b.WriteString("| Source | Upstream | Version | Kinds measured against it |\n")
		b.WriteString("|---|---|---|---|\n")
		kubernetesAPI := false
		for _, s := range acc.Sources {
			label, source, version := describePin(s)
			kubernetesAPI = kubernetesAPI || label == kubernetesAPILabel
			fmt.Fprintf(&b, "| %s | `%s` | `%s` | %d |\n", label, source, version, kindsPerPin[s])
		}
		b.WriteString("\n")
		if kubernetesAPI {
			b.WriteString(kubernetesAPIReleaseNote + "\n\n")
		}
	}

	// Depth.
	b.WriteString("## Depth: per-kind accounting\n\n")
	if len(measured) == 0 {
		b.WriteString("No kind is measured yet.\n\n")
	} else {
		b.WriteString("| Kind | Measured against | Upstream settings | Matched | Mapped | Module-owned | Excluded | Delegated | Unaccounted | Uncovered spec fields | Accounted | Proven |\n")
		b.WriteString("|---|---|---|---|---|---|---|---|---|---|---|---|\n")
		for _, k := range measured {
			accountedCell := "❌"
			if k.Accounted() {
				accountedCell = "✅"
			}
			fmt.Fprintf(&b, "| %s | %s | %d | %d | %d | %d | %d | %d | %d | %d | %s | %s |\n",
				k.Kind, measuredAgainst(k), k.TotalArgs, k.MatchedArgs, k.MappedArgs, k.ModuleOwnedArgs,
				k.ExcludedArgs, k.DelegatedArgs, len(k.UnaccountedArgs), len(k.UncoveredSpecFields), accountedCell, renderProof(proofs[k.Kind]))
		}
		b.WriteString("\n")
	}

	// Shared types: Kubernetes' own types, measured once.
	if len(acc.SharedTypes) > 0 {
		typesAccounted := 0
		for _, t := range acc.SharedTypes {
			if t.Accounted() {
				typesAccounted++
			}
		}
		b.WriteString("## Shared types: Kubernetes' own types\n\n")
		b.WriteString("A chart value that is one of Kubernetes' own types (affinity, tolerations,\n")
		b.WriteString("resources, a security context) is modeled with a shared type, and measured\n")
		b.WriteString("once, against the API Kubernetes publishes, instead of in every kind. A type\n")
		b.WriteString("that holds another delegates that field to it. Every kind using a type\n")
		b.WriteString("with gaps shares them, and is not accounted until the type is.\n\n")
		fmt.Fprintf(&b, "**%d of %d shared types at total accounting.**\n\n", typesAccounted, len(acc.SharedTypes))
		b.WriteString("| Type | Kubernetes type | Kubernetes settings | Matched | Mapped | Delegated | Unaccounted | Uncovered fields | Accounted |\n")
		b.WriteString("|---|---|---|---|---|---|---|---|---|\n")
		for _, t := range acc.SharedTypes {
			accountedCell := "❌"
			if t.Accounted() {
				accountedCell = "✅"
			}
			fmt.Fprintf(&b, "| %s | `%s` | %d | %d | %d | %d | %d | %d | %s |\n",
				t.Kind, t.Upstream, t.TotalArgs, t.MatchedArgs, t.MappedArgs, t.DelegatedArgs,
				len(t.UnaccountedArgs), len(t.UncoveredSpecFields), accountedCell)
		}
		b.WriteString("\n")
		for _, t := range acc.SharedTypes {
			if t.Accounted() {
				continue
			}
			gaps := sourcesKindGaps(t)
			noun := "gaps"
			if len(gaps) == 1 {
				noun = "gap"
			}
			fmt.Fprintf(&b, "<details><summary>%s — %d %s</summary>\n\n", t.Kind, len(gaps), noun)
			for _, g := range gaps {
				fmt.Fprintf(&b, "- %s\n", g)
			}
			b.WriteString("\n</details>\n\n")
		}
	}

	// Open gaps, per kind, as a stranger can act on them.
	var inDebt []KindAccounting
	for _, k := range measured {
		if !k.Accounted() {
			inDebt = append(inDebt, k)
		}
	}
	if len(inDebt) > 0 {
		b.WriteString("## Open gaps\n\n")
		b.WriteString("Each kind not yet at total accounting, with what is still open.\n\n")
		for _, k := range inDebt {
			gaps := sourcesKindGaps(k)
			noun := "gaps"
			if len(gaps) == 1 {
				noun = "gap"
			}
			fmt.Fprintf(&b, "<details><summary>%s — %d %s</summary>\n\n", k.Kind, len(gaps), noun)
			shown := gaps
			if len(shown) > sourcesGapListCap {
				shown = shown[:sourcesGapListCap]
			}
			for _, g := range shown {
				fmt.Fprintf(&b, "- %s\n", g)
			}
			if rest := len(gaps) - len(shown); rest > 0 {
				fmt.Fprintf(&b, "\nand %d more — run `planton provider-parity --provider %s --kind %s`\n", rest, acc.CloudProvider, k.Kind)
			}
			b.WriteString("\n</details>\n\n")
		}
	}

	// Not measured.
	if len(notMeasured) > 0 {
		b.WriteString("## Not measured yet\n\n")
		b.WriteString("Kinds whose upstream definition the accounting cannot name yet, each\n")
		b.WriteString("with what would make it measurable.\n\n")
		b.WriteString("| Kind | Why it is not measured |\n|---|---|\n")
		for _, k := range notMeasured {
			fmt.Fprintf(&b, "| %s | %s |\n", k.Kind, tableCell(k.NotMeasured))
		}
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n") + "\n"
}

// sourcesKindGaps lists one kind's open gaps in reading order: what the
// lane could not measure first, then each direction of the accounting,
// then stale judgment.
func sourcesKindGaps(k KindAccounting) []string {
	gaps := append([]string(nil), k.SourceGaps...)
	for _, t := range k.WaitingOn {
		gaps = append(gaps, fmt.Sprintf("waiting on the shared type %s, which is not at total accounting (see Shared types)", t))
	}
	gaps = append(gaps, k.DelegationGaps...)
	for _, field := range k.UnmarkedIntOrString {
		gaps = append(gaps, unmarkedIntOrStringFinding(field))
	}
	for _, a := range k.UnaccountedArgs {
		gaps = append(gaps, fmt.Sprintf("unaccounted upstream setting `%s`", a))
	}
	for _, f := range k.UncoveredSpecFields {
		gaps = append(gaps, fmt.Sprintf("spec field `%s` reaches no upstream setting", f))
	}
	for _, s := range k.ManifestStale {
		gaps = append(gaps, "stale judgment: "+s)
	}
	return gaps
}

// measuredAgainst is the depth table's short name for a kind's sources:
// each pin's chart or file name at its version (the baseline table above
// carries the full source), then any release judged external.
func measuredAgainst(k KindAccounting) string {
	var parts []string
	for _, s := range k.Sources {
		parts = append(parts, "`"+shortPin(s)+"`")
	}
	for _, e := range k.ExternalResources {
		parts = append(parts, "`"+e+"` (external)")
	}
	if len(parts) == 0 {
		return "—"
	}
	return strings.Join(parts, ", ")
}

// describePin splits a pin's text form into the baseline table's columns.
// A pin that does not parse is shown whole rather than dropped.
func describePin(text string) (label, source, version string) {
	pin, err := upstreamschemas.ParsePin(text)
	if err != nil {
		return "Unknown", text, "—"
	}
	switch {
	case isKubernetesAPISource(pin.Source):
		label = kubernetesAPILabel
	case pin.Kind == upstreamschemas.PinChart:
		label = "Helm chart"
	case pin.Kind == upstreamschemas.PinBundle:
		label = "Release manifests"
	case pin.Kind == upstreamschemas.PinServed:
		label = "Served by the platform"
	}
	return label, pin.Source, pin.Version
}

// kubernetesAPILabel names Kubernetes' own published API in the
// measurement baseline.
const kubernetesAPILabel = "Kubernetes API"

// kubernetesAPIReleaseNote says why the Kubernetes API release can trail
// Kubernetes' latest: the exact core/v1 library is embedded by custom
// resources (a sandbox's pod template, a database's sidecars), and a field
// newer than the release their definitions are generated from would be
// offered by those kinds and pruned by the API server.
const kubernetesAPIReleaseNote = "The Kubernetes API release is the newest one every stored custom resource that embeds Kubernetes' own types is generated from. It moves when they do, so no kind offers a field its cluster would prune."

// shortPin names a pin by its chart, file or platform at its version.
func shortPin(text string) string {
	pin, err := upstreamschemas.ParsePin(text)
	if err != nil {
		return text
	}
	switch pin.Kind {
	case upstreamschemas.PinChart:
		return pin.ChartName() + "@" + pin.Version
	case upstreamschemas.PinBundle:
		return path.Base(pin.Source) + "@" + pin.Version
	default:
		return pin.Source + "@" + pin.Version
	}
}

// tableCell keeps free text inside one markdown table cell.
func tableCell(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "|", `\|`), "\n", " ")
}
