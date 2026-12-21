//go:build !codegen
// +build !codegen

package root

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/plantonhq/planton/internal/cli/cliprint"
	"github.com/plantonhq/planton/pkg/catalogkindreflect"
	"github.com/plantonhq/planton/pkg/kubernetes/upstreamschemas"
	"github.com/plantonhq/planton/pkg/providerparity"
	"github.com/plantonhq/planton/shared/catalogkind"
	"github.com/spf13/cobra"
)

// ProviderParity is a developer tool (registered by the standalone binary
// beside e2e, never in the engine set): it reads committed schema artifacts
// and the catalog source tree, which exist only in a repo checkout --
// embedding it in the platform CLI would ship a command that always fails.
var ProviderParity = &cobra.Command{
	Use:   "provider-parity",
	Short: "Total-accounting check of a catalog against what its kinds deploy",
	Long: `Measure one provider's catalog against what its kinds actually deploy, at the
exact pinned version, and check TOTAL accounting. Each provider is measured in
one of two lanes:

  terraform -- every cloud provider (gcp, aws, cloudflare, ...) is measured
               against the Terraform provider it deploys through; --ga-schema
               names that provider's committed schema.
  sources   -- the Kubernetes catalog has no single provider schema, so each
               kind is measured against the upstream definitions its own module
               installs: the Helm chart's values or the CustomResourceDefinition
               it creates, at the version the module installs by default
               (stored under pkg/kubernetes/upstreamschemas/definitions).

Both lanes hold every kind to the same depth rule:

  depth   -- every configurable, non-deprecated provider argument or upstream
             setting is exact-matched to a spec field, mapped by the kind's
             iac/provider-parity.yaml, owned by the module, or excluded there
             with a reason; and every spec field reaches that surface
             (reverse drift check).

The terraform lane also checks breadth:

  breadth -- every GA resource carries exactly one disposition: modeled,
             iam-covered, and iam-uncovered are computed; composed/
             model-planned/deferred/excluded-deprecated are recorded in the
             dispositions ledger.

Kubernetes breadth is demand-driven: which kinds exist follows demand, and
every admitted kind is held to full depth.

This is PROVIDER parity -- a different axis from the cross-engine parity the
kind audit's --parity focus checks (one kind's two IaC modules
implementing the same contract).

Run from the repository root. Default output is a per-kind accounting
summary; --kind details one kind (what the kind audit invokes);
--output json emits the full accounting (what the public parity report
renders from); --check gates every enrolled provider against the burn-down
baseline for CI; --write-baseline regenerates the baseline after judged work;
--write-report renders the provider's public parity page
(catalog/<provider>/terraform-parity.md, or catalog/kubernetes/kubernetes-parity.md),
drift-gated by CI once committed.`,
	Example: `  planton provider-parity --provider gcp --ga-schema google
  planton provider-parity --provider gcp --ga-schema google --kind GcpGcsBucket
  planton provider-parity --provider gcp --ga-schema google --check
  planton provider-parity --provider gcp --ga-schema google --write-report
  planton provider-parity --provider kubernetes
  planton provider-parity --provider kubernetes --kind KubernetesPerconaMongoOperator
  planton provider-parity --provider kubernetes --write-report`,
	Run: providerParityHandler,
}

func init() {
	ProviderParity.Flags().String("provider", "", "provider whose catalog to account (e.g. gcp, kubernetes)")
	ProviderParity.Flags().String("ga-schema", "", "terraform lane: the parity-baseline Terraform provider schema (e.g. google); required for every provider except kubernetes")
	ProviderParity.Flags().Bool("check", false, "exit non-zero if the parity gate fails (for CI; always gates every enrolled provider's findings)")
	ProviderParity.Flags().Bool("write-baseline", false, "regenerate the accepted-gap baseline file (always from every enrolled provider's findings)")
	ProviderParity.Flags().Bool("write-report", false, "render the public parity page from the accounting")
	ProviderParity.Flags().String("report-path", "", "public parity page path (default catalog/<provider>/terraform-parity.md, or catalog/kubernetes/kubernetes-parity.md)")
	ProviderParity.Flags().String("baseline", providerparity.DefaultBaselinePath, "path to the baseline file")
	ProviderParity.Flags().String("schema-dir", providerparity.DefaultSchemaDir, "directory of committed provider schema artifacts")
	ProviderParity.Flags().String("dispositions", "", "terraform lane: path to the dispositions ledger (default <dispositions dir>/<ga-schema>.yaml)")
	ProviderParity.Flags().String("admissions-dir", "", "terraform lane: directory of secondary-channel admission lists (default "+providerparity.DefaultAdmissionsDir+")")
	ProviderParity.Flags().String("kind", "", "detail one kind's accounting")
	ProviderParity.Flags().String("output", "text", "output format: text | json")
	_ = ProviderParity.MarkFlagRequired("provider")
}

func providerParityHandler(cmd *cobra.Command, _ []string) {
	providerName, _ := cmd.Flags().GetString("provider")
	gaSchema, _ := cmd.Flags().GetString("ga-schema")
	schemaDir, _ := cmd.Flags().GetString("schema-dir")
	dispositionsPath, _ := cmd.Flags().GetString("dispositions")
	admissionsDir, _ := cmd.Flags().GetString("admissions-dir")
	baselinePath, _ := cmd.Flags().GetString("baseline")

	// Accepts the catalog directory name ("gcp", "digitalocean") as well as
	// the registry enum name ("digital_ocean") -- the same resolution the
	// committed pages' embedded parameters go through.
	provider := catalogkindreflect.ProviderFromString(providerName)
	if provider == catalogkind.CatalogProvider_catalog_provider_unspecified {
		cliprint.PrintError(fmt.Sprintf("unknown cloud provider %q", providerName))
		os.Exit(1)
	}
	lane := providerparity.LaneOf(provider)
	if lane == providerparity.LaneSources {
		for _, flag := range []string{"ga-schema", "dispositions", "admissions-dir"} {
			if cmd.Flags().Changed(flag) {
				cliprint.PrintError(fmt.Sprintf("--%s does not apply to the %s catalog: it is measured against the upstream definitions its modules install (chart values, CustomResourceDefinitions in %s), not a Terraform schema -- drop the flag",
					flag, providerName, upstreamschemas.DefaultDir))
				os.Exit(1)
			}
		}
	} else if gaSchema == "" {
		cliprint.PrintError(fmt.Sprintf("--ga-schema is required for %s: name the Terraform provider schema its catalog is measured against (e.g. --provider gcp --ga-schema google; the committed schemas are in %s)",
			providerName, schemaDir))
		os.Exit(1)
	}
	schemas, err := providerparity.LoadSchemas(schemaDir)
	if err != nil {
		cliprint.PrintError(fmt.Sprintf("failed to load schema artifacts: %v (run from the repository root)", err))
		os.Exit(1)
	}

	if write, _ := cmd.Flags().GetBool("write-baseline"); write {
		// The baseline is ONE file for every enrolled provider, so a write
		// is always computed from all enrollments' merged findings -- writing
		// this run's single-provider findings would silently drop every
		// other provider's entries.
		accountings, err := providerparity.EnrolledAccountings(".", schemas)
		if err != nil {
			cliprint.PrintError(fmt.Sprintf("failed to account enrolled providers: %v", err))
			os.Exit(1)
		}
		if err := providerparity.WriteBaseline(baselinePath, providerparity.MergeFindings(accountings)); err != nil {
			cliprint.PrintError(fmt.Sprintf("failed to write baseline: %v", err))
			os.Exit(1)
		}
		cliprint.PrintSuccess(fmt.Sprintf("baseline written to %s from all enrolled providers -- review the diff before committing", baselinePath))
		return
	}

	if check, _ := cmd.Flags().GetBool("check"); check {
		// The gate reads the same one-file-for-every-provider baseline the
		// write above regenerates, so it too must consume the merged
		// findings of ALL enrollments -- gating this run's single-provider
		// findings against the shared baseline would misreport every other
		// provider's entries as stale.
		accountings, err := providerparity.EnrolledAccountings(".", schemas)
		if err != nil {
			cliprint.PrintError(fmt.Sprintf("failed to account enrolled providers: %v", err))
			os.Exit(1)
		}
		runProviderParityCheck(providerparity.MergeFindings(accountings), baselinePath)
		return
	}

	if write, _ := cmd.Flags().GetBool("write-report"); write {
		reportPath, _ := cmd.Flags().GetString("report-path")
		if reportPath == "" {
			reportPath = providerparity.PublicReportPath(provider)
		}
		page, err := providerparity.GeneratePublicReport(".",
			provider, schemas, gaSchema, dispositionsPath, admissionsDir)
		if err != nil {
			cliprint.PrintError(fmt.Sprintf("failed to render the parity page: %v", err))
			os.Exit(1)
		}
		if err := os.WriteFile(reportPath, []byte(page), 0o644); err != nil {
			cliprint.PrintError(fmt.Sprintf("failed to write the parity page: %v", err))
			os.Exit(1)
		}
		cliprint.PrintSuccess(fmt.Sprintf("parity page written to %s -- drift-gated by CI once committed", reportPath))
		return
	}

	var acc providerparity.Accounting
	if lane == providerparity.LaneSources {
		acc, err = providerparity.BuildSourcesAccounting(".", provider, upstreamschemas.DefaultDir)
	} else {
		acc, err = providerparity.BuildAccounting(".",
			provider, schemas, gaSchema, dispositionsPath, admissionsDir)
	}
	if err != nil {
		cliprint.PrintError(fmt.Sprintf("accounting failed: %v", err))
		os.Exit(1)
	}

	if kind, _ := cmd.Flags().GetString("kind"); kind != "" {
		printKindAccounting(acc, kind)
		return
	}

	if output, _ := cmd.Flags().GetString("output"); output == "json" {
		encoded, err := json.MarshalIndent(acc, "", "  ")
		if err != nil {
			cliprint.PrintError(fmt.Sprintf("failed to marshal accounting: %v", err))
			os.Exit(1)
		}
		fmt.Println(string(encoded))
		return
	}

	printAccountingSummary(acc)
}

func runProviderParityCheck(findings []providerparity.Finding, baselinePath string) {
	baseline, err := providerparity.LoadBaseline(baselinePath)
	if err != nil {
		cliprint.PrintError(fmt.Sprintf("failed to load baseline: %v", err))
		os.Exit(1)
	}
	res := providerparity.Gate(findings, baseline)
	if res.OK() {
		cliprint.PrintSuccess("provider-parity gate passed (all enrolled providers)")
		return
	}
	for _, f := range res.NewFindings {
		cliprint.PrintError(fmt.Sprintf("new parity gap [%s]: %s", f.BaselineKey, f.Detail))
	}
	for _, key := range res.StaleEntries {
		cliprint.PrintError(fmt.Sprintf("stale baseline entry (closed -- remove it): %s", key))
	}
	os.Exit(1)
}

func printKindAccounting(acc providerparity.Accounting, kind string) {
	if acc.Lane == providerparity.LaneSources {
		printSourcesKindAccounting(acc, kind)
		return
	}
	for _, k := range acc.Kinds {
		if k.Kind != kind {
			continue
		}
		fmt.Printf("%s against %s@%s -- manifest: %v\n", k.Kind, acc.GASchema, acc.GASchemaVersion, k.HasManifest)
		fmt.Printf("  args: %d total = %d matched + %d mapped + %d excluded + %d unaccounted\n",
			k.TotalArgs, k.MatchedArgs, k.MappedArgs, k.ExcludedArgs, len(k.UnaccountedArgs))
		for _, res := range k.InternalResources {
			fmt.Printf("  internal resource: %s\n", res)
		}
		for _, res := range k.ExternalResources {
			fmt.Printf("  external resource: %s\n", res)
		}
		for _, res := range k.AdmittedResources {
			fmt.Printf("  ADMITTED secondary-channel resource: %s\n", res)
		}
		for _, gap := range k.AdmissionGaps {
			fmt.Printf("  ADMISSION gap: %s\n", gap)
		}
		for _, arg := range k.UnaccountedArgs {
			fmt.Printf("  UNACCOUNTED arg: %s\n", arg)
		}
		for _, field := range k.UncoveredSpecFields {
			fmt.Printf("  UNCOVERED spec field: %s\n", field)
		}
		for _, stale := range k.ManifestStale {
			fmt.Printf("  STALE manifest entry: %s\n", stale)
		}
		if k.Accounted() {
			cliprint.PrintSuccess("kind is at total accounting")
		} else {
			cliprint.PrintError("kind is NOT at total accounting")
			os.Exit(1)
		}
		return
	}
	cliprint.PrintError(fmt.Sprintf("kind %q not found in the %s catalog", kind, acc.CloudProvider))
	os.Exit(1)
}

func printAccountingSummary(acc providerparity.Accounting) {
	if acc.Lane == providerparity.LaneSources {
		printSourcesAccountingSummary(acc)
		return
	}
	accounted := 0
	for _, k := range acc.Kinds {
		if k.Accounted() {
			accounted++
		}
	}
	fmt.Printf("Provider parity (%s catalog vs %s@%s): %d/%d kinds at total accounting\n",
		acc.CloudProvider, acc.GASchema, acc.GASchemaVersion, accounted, len(acc.Kinds))

	if pc := acc.ProviderConfig; pc != nil {
		verdict := "AT TOTAL ACCOUNTING"
		if !pc.Accounted() {
			verdict = fmt.Sprintf("IN DEBT (unaccounted=%d uncovered=%d unjudged-module=%d stale=%d)",
				len(pc.UnaccountedArgs), len(pc.UncoveredConfigFields), len(pc.UnjudgedModuleArgs), len(pc.ManifestStale))
		}
		fmt.Printf("Provider block: %d args = %d matched + %d mapped + %d module-owned + %d excluded -- %s\n",
			pc.TotalArgs, pc.MatchedArgs, pc.MappedArgs, pc.ModuleOwnedArgs, pc.ExcludedArgs, verdict)
	}

	fmt.Println("\nBreadth dispositions:")
	classes := make([]string, 0, len(acc.DispositionTotals))
	for class := range acc.DispositionTotals {
		classes = append(classes, class)
	}
	sort.Strings(classes)
	for _, class := range classes {
		label := class
		if label == "" {
			label = "UNDISPOSITIONED"
		}
		fmt.Printf("  %-22s %d\n", label, acc.DispositionTotals[class])
	}

	fmt.Println("\nKinds in debt (run --kind <Kind> for detail):")
	for _, k := range acc.Kinds {
		if k.Accounted() {
			continue
		}
		fmt.Printf("  %-32s unaccounted=%d uncovered=%d stale=%d of %d args\n",
			k.Kind, len(k.UnaccountedArgs), len(k.UncoveredSpecFields), len(k.ManifestStale), k.TotalArgs)
	}
}

// printSourcesKindAccounting details one Kubernetes kind: what it was
// measured against, how every upstream setting is accounted, and each open
// gap with what to do about it.
func printSourcesKindAccounting(acc providerparity.Accounting, kind string) {
	for _, k := range acc.Kinds {
		if k.Kind != kind {
			continue
		}
		manifest := "none yet (iac/" + providerparity.ManifestFileName + " beside the kind's modules)"
		if k.HasManifest {
			manifest = "iac/" + providerparity.ManifestFileName
		}
		fmt.Printf("%s -- measured against the upstream definitions its module installs\n", k.Kind)
		fmt.Printf("  judgment: %s\n", manifest)
		if k.NotMeasured != "" {
			fmt.Printf("  NOT MEASURED: %s\n", k.NotMeasured)
			cliprint.PrintError("kind is NOT at total accounting: nothing it installs could be measured yet")
			os.Exit(1)
		}
		for _, s := range k.Sources {
			fmt.Printf("  measured against: %s\n", s)
		}
		for _, res := range k.ExternalResources {
			fmt.Printf("  external release (no upstream can be named, by recorded judgment): %s\n", res)
		}
		fmt.Printf("  upstream settings: %d total = %d matched + %d mapped + %d module-owned + %d excluded + %d delegated + %d unaccounted\n",
			k.TotalArgs, k.MatchedArgs, k.MappedArgs, k.ModuleOwnedArgs, k.ExcludedArgs, k.DelegatedArgs, len(k.UnaccountedArgs))
		for _, name := range k.DelegatedTo {
			printDelegatedType(acc, name)
		}
		for _, gap := range k.SourceGaps {
			fmt.Printf("  SOURCE gap: %s\n", gap)
		}
		for _, gap := range k.DelegationGaps {
			fmt.Printf("  DELEGATION gap: %s\n", gap)
		}
		for _, setting := range k.UnaccountedArgs {
			fmt.Printf("  UNACCOUNTED upstream setting: %s\n", setting)
		}
		for _, field := range k.UncoveredSpecFields {
			fmt.Printf("  UNCOVERED spec field: %s\n", field)
		}
		for _, stale := range k.ManifestStale {
			fmt.Printf("  STALE judgment: %s\n", stale)
		}
		for _, field := range k.UnmarkedIntOrString {
			fmt.Printf("  UNMARKED IntOrString: %s\n", field)
		}
		if k.Accounted() {
			cliprint.PrintSuccess("kind is at total accounting")
			return
		}
		fmt.Println()
		if len(k.SourceGaps) > 0 {
			fmt.Println("  SOURCE gaps: the kind could not be measured against what its module installs -- each line names the fix.")
		}
		if len(k.UnaccountedArgs) > 0 {
			fmt.Printf("  UNACCOUNTED: an upstream setting no spec field reaches -- add the field, map it, or record why it is not offered, in iac/%s.\n", providerparity.ManifestFileName)
		}
		if len(k.UncoveredSpecFields) > 0 {
			fmt.Println("  UNCOVERED: a spec field that reaches no upstream setting -- a missing mapping, a renamed upstream key, or a platform field needing a specExclusions entry.")
		}
		if len(k.ManifestStale) > 0 {
			fmt.Println("  STALE: recorded judgment that no longer governs anything -- delete or correct it.")
		}
		if len(k.DelegationGaps) > 0 {
			fmt.Println("  DELEGATION: a chart value the kind models with a Kubernetes type, that the type does not account for -- each line names the fix.")
		}
		if len(k.UnmarkedIntOrString) > 0 {
			fmt.Println("  UNMARKED IntOrString: a field that takes Kubernetes' number-or-name is a plain string -- mark it (dev.planton.shared.options.kubernetes_int_or_string) = true, so a manifest takes a number there and every engine writes the value as Kubernetes reads it.")
		}
		if len(k.WaitingOn) > 0 {
			fmt.Printf("  WAITING ON: %s -- a shared type this kind uses is not at total accounting; its gaps (above) are this kind's too. Model the field with the exact KubernetesCoreV1Api type, or close the type's gaps.\n", strings.Join(k.WaitingOn, ", "))
		}
		cliprint.PrintError("kind is NOT at total accounting")
		os.Exit(1)
	}
	cliprint.PrintError(fmt.Sprintf("kind %q not found in the %s catalog", kind, acc.CloudProvider))
	os.Exit(1)
}

// printDelegatedType names one shared type a kind's chart values are
// delegated to, and, when the type is not at total accounting, its gaps.
func printDelegatedType(acc providerparity.Accounting, name string) {
	for _, t := range acc.SharedTypes {
		if t.Kind != name {
			continue
		}
		if t.Accounted() {
			fmt.Printf("  delegated to %s (%s): at total accounting\n", t.Kind, t.Upstream)
			return
		}
		fmt.Printf("  delegated to %s (%s): NOT at total accounting\n", t.Kind, t.Upstream)
		for _, setting := range t.UnaccountedArgs {
			fmt.Printf("    unaccounted Kubernetes setting: %s\n", setting)
		}
		for _, field := range t.UncoveredSpecFields {
			fmt.Printf("    field reaching no Kubernetes setting: %s\n", field)
		}
		for _, stale := range t.ManifestStale {
			fmt.Printf("    stale judgment: %s\n", stale)
		}
		for _, dep := range t.WaitingOn {
			fmt.Printf("    waiting on %s\n", dep)
		}
		return
	}
	fmt.Printf("  delegated to %s\n", name)
}

// printSourcesAccountingSummary is the Kubernetes catalog at a glance: how
// many kinds are measured, which are in debt, which cannot be measured yet.
func printSourcesAccountingSummary(acc providerparity.Accounting) {
	var measured, accounted int
	var notMeasured, inDebt []providerparity.KindAccounting
	for _, k := range acc.Kinds {
		switch {
		case k.NotMeasured != "":
			notMeasured = append(notMeasured, k)
		case k.Accounted():
			measured++
			accounted++
		default:
			measured++
			inDebt = append(inDebt, k)
		}
	}
	fmt.Printf("Provider parity (%s catalog vs the upstream definitions its modules install)\n", acc.CloudProvider)
	fmt.Printf("  %d of %d kinds measured; %d at total accounting; %d not measured yet\n",
		measured, len(acc.Kinds), accounted, len(notMeasured))
	fmt.Printf("  %d upstream definitions measured (stored under %s)\n", len(acc.Sources), upstreamschemas.DefaultDir)

	if len(inDebt) > 0 {
		fmt.Println("\nKinds in debt (run --kind <Kind> for each gap and its fix):")
		for _, k := range inDebt {
			fmt.Printf("  %-40s unaccounted=%d uncovered=%d source-gaps=%d stale=%d of %d upstream settings\n",
				k.Kind, len(k.UnaccountedArgs), len(k.UncoveredSpecFields), len(k.SourceGaps), len(k.ManifestStale), k.TotalArgs)
		}
	}
	if len(notMeasured) > 0 {
		fmt.Println("\nNot measured yet (what would make each measurable):")
		for _, k := range notMeasured {
			fmt.Printf("  %-40s %s\n", k.Kind, k.NotMeasured)
		}
	}
	var typesInDebt []providerparity.KindAccounting
	for _, t := range acc.SharedTypes {
		if !t.Accounted() {
			typesInDebt = append(typesInDebt, t)
		}
	}
	if len(acc.SharedTypes) > 0 {
		fmt.Printf("\n%d shared Kubernetes types measured once against Kubernetes' own API; %d at total accounting\n",
			len(acc.SharedTypes), len(acc.SharedTypes)-len(typesInDebt))
		for _, t := range typesInDebt {
			fmt.Printf("  %-40s unaccounted=%d uncovered=%d stale=%d of %d Kubernetes settings (%s)\n",
				t.Kind, len(t.UnaccountedArgs), len(t.UncoveredSpecFields), len(t.ManifestStale), t.TotalArgs, t.Upstream)
		}
	}
	if len(inDebt) == 0 && len(notMeasured) == 0 && len(typesInDebt) == 0 {
		cliprint.PrintSuccess("every kind is measured and at total accounting")
	}
}
