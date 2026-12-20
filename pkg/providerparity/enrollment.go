//go:build !codegen
// +build !codegen

// Enrollment: which catalog providers are under provider-parity accounting,
// in which lane, and (in the Terraform lane) against which GA schema.
// Enrollment is FILE PRESENCE: a provider is enrolled exactly when its
// generated parity page is committed under catalog/<provider>/ --
// terraform-parity.md in the Terraform lane, <provider>-parity.md in the
// sources lane -- and the provider-to-GA-schema pairing is read from the
// page's embedded generation parameters -- the same machine-read line the
// public-report drift gate already trusts. The pairing stays explicit and
// reviewed (a page is only ever produced by --write-report with explicit
// flags), but it lives in ONE committed artifact instead of a code table
// that would drift from the pages.
//
// Onboarding a provider is therefore one reviewed change: generate its page
// with explicit flags (generation never consults the enrollment set, so no
// chicken-and-egg) and commit it alongside what its lane measures against
// (the schema artifact and dispositions ledger, or the stored upstream
// definitions); the CI gate, every baseline write, and the drift gate all
// follow from the committed page.
//
// The enrollment set is also what makes the shared baseline SAFE to touch:
// baseline.yaml is one file for every provider, so any gate or write must
// consume ALL enrolled providers' findings. EnrolledAccountings +
// MergeFindings are the single input path for the CI gate test, its
// regeneration mode, and the CLI's --check and --write-baseline -- one
// source of truth, so no caller can gate the shared baseline against (or
// truncate it to) a single provider's findings.

package providerparity

import (
	"os"
	"path/filepath"
	"sort"

	"github.com/pkg/errors"
	"github.com/plantonhq/planton/pkg/catalogkindreflect"
	"github.com/plantonhq/planton/pkg/kubernetes/upstreamschemas"
	"github.com/plantonhq/planton/shared/catalogkind"
)

// LaneOf is how a provider's depth is measured. Every cloud provider is
// measured against the Terraform provider it deploys through. Kubernetes has
// no canonical provider schema -- what a Kubernetes kind must cover is the
// chart or custom resource its own module installs -- so its catalog is
// measured against those upstream definitions instead.
func LaneOf(provider catalogkind.CatalogProvider) string {
	if provider == catalogkind.CatalogProvider_kubernetes {
		return LaneSources
	}
	return LaneTerraform
}

// Enrollment binds one catalog provider to its lane and, in the Terraform
// lane, the GA schema its parity is declared against.
type Enrollment struct {
	Provider catalogkind.CatalogProvider
	// Lane is LaneOf(Provider), confirmed by the committed page.
	Lane string
	// GASchema names the committed schema artifact (schemas/<name>-*.json.gz)
	// that is this provider's parity baseline; empty in the sources lane.
	GASchema string
}

// DiscoverEnrollments reads the enrolled provider set from the committed
// parity pages under <repoRoot>/catalog/<dir>/: terraform-parity.md or
// <dir>-parity.md. Order is stable (lexical by page path). A page whose
// parameters are unreadable, whose embedded provider does not match its
// directory, or whose name or embedded lane does not match the provider's
// lane is a hard error -- a malformed page must fail loudly, never silently
// narrow the baseline's gate and write scope.
func DiscoverEnrollments(repoRoot string) ([]Enrollment, error) {
	dirs, err := filepath.Glob(filepath.Join(repoRoot, catalogRoot, "*"))
	if err != nil {
		return nil, errors.Wrap(err, "globbing catalog provider directories")
	}
	var pages []string
	for _, dir := range dirs {
		for _, name := range []string{TerraformReportFileName, filepath.Base(dir) + sourcesReportSuffix} {
			page := filepath.Join(dir, name)
			if info, err := os.Stat(page); err == nil && !info.IsDir() {
				pages = append(pages, page)
			}
		}
	}
	sort.Strings(pages)
	enrollments := make([]Enrollment, 0, len(pages))
	for _, page := range pages {
		raw, err := os.ReadFile(page)
		if err != nil {
			return nil, errors.Wrapf(err, "reading %s", page)
		}
		params, err := ParseReportParams(string(raw))
		if err != nil {
			return nil, errors.Wrapf(err, "%s", page)
		}
		provider, err := providerFromName(params.Provider)
		if err != nil {
			return nil, errors.Wrapf(err, "%s", page)
		}
		if dir := filepath.Base(filepath.Dir(page)); dir != catalogkindreflect.ProviderDirName(provider) {
			return nil, errors.Errorf("%s: embedded provider %q does not match its directory %q", page, params.Provider, dir)
		}
		lane := LaneOf(provider)
		if params.Lane != lane {
			return nil, errors.Errorf("%s: the page was generated in the %s lane, but %s is measured in the %s lane -- regenerate it with --write-report", page, params.Lane, params.Provider, lane)
		}
		if want := PublicReportFileName(provider); filepath.Base(page) != want {
			return nil, errors.Errorf("%s: a %s-lane page for %s is named %s -- delete this page and regenerate it with --write-report", page, lane, params.Provider, want)
		}
		enrollments = append(enrollments, Enrollment{Provider: provider, Lane: lane, GASchema: params.GASchema})
	}
	return enrollments, nil
}

// EnrolledAccountings runs the full accounting for every enrolled provider.
// It is the input side of every baseline gate and write: gating or writing
// from any subset would report the other providers' baseline entries as
// stale (the gate) or silently drop them (the write). Zero enrollments is
// an error, not an empty result -- a vacuously passing gate is the failure
// mode this package exists to prevent.
func EnrolledAccountings(repoRoot string, schemas map[string]*Schema) ([]Accounting, error) {
	enrollments, err := DiscoverEnrollments(repoRoot)
	if err != nil {
		return nil, err
	}
	if len(enrollments) == 0 {
		return nil, errors.New("no committed parity pages found -- the gate would vacuously pass (run from the repository root)")
	}
	accountings := make([]Accounting, 0, len(enrollments))
	for _, e := range enrollments {
		if e.Lane == LaneSources {
			acc, err := BuildSourcesAccounting(repoRoot, e.Provider, filepath.Join(repoRoot, upstreamschemas.DefaultDir))
			if err != nil {
				return nil, errors.Wrapf(err, "accounting %s catalog against its upstream definitions", e.Provider)
			}
			accountings = append(accountings, acc)
			continue
		}
		acc, err := BuildAccounting(repoRoot, e.Provider, schemas, e.GASchema, "", "")
		if err != nil {
			return nil, errors.Wrapf(err, "accounting %s catalog against GA schema %q", e.Provider, e.GASchema)
		}
		accountings = append(accountings, acc)
	}
	return accountings, nil
}

// MergeFindings flattens the enrolled accountings' findings into the one
// slice WriteBaseline and Gate consume. Trivial on purpose: the value is
// that every baseline write and gate check goes through the same union.
func MergeFindings(accountings []Accounting) []Finding {
	var all []Finding
	for _, acc := range accountings {
		all = append(all, acc.Findings...)
	}
	return all
}
