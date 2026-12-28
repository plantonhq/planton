package ruleregex

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// TestRuleRegexGate is the CI guardrail: no catalog rule may carry a pattern
// the browser's evaluator reads differently from RE2, outside the baseline,
// and no baseline entry may outlive its fix. On failure, rewrite the pattern
// (the detail says how) or, for a fix that changes what the rule accepts and
// waits on its owner, regenerate the baseline with
// PLANTON_REGEN_RULE_REGEX_BASELINE=1 and name the issue in review.
func TestRuleRegexGate(t *testing.T) {
	violations := Check()

	_, thisFile, _, _ := runtime.Caller(0)
	baselinePath := filepath.Join(filepath.Dir(thisFile), "baseline.yaml")
	if os.Getenv("PLANTON_REGEN_RULE_REGEX_BASELINE") == "1" {
		if err := WriteBaseline(baselinePath, violations); err != nil {
			t.Fatalf("write baseline: %v", err)
		}
		t.Logf("baseline regenerated with %d entries -- review the diff before committing", len(violations))
		return
	}

	baseline, err := LoadBaseline(baselinePath)
	if err != nil {
		t.Fatalf("load baseline: %v", err)
	}
	res := Gate(violations, baseline)
	for _, v := range res.NewViolations {
		t.Errorf("the console misreads %s -- %s", v.ID(), v.Detail())
	}
	for _, id := range res.StaleEntries {
		t.Errorf("stale baseline entry (no longer a finding): %s -- remove it from baseline.yaml", id)
	}
}

// TestPatternsReachTheCatalog proves the walk reads real rules, so an empty
// gate can't come from a registry that holds nothing: the PostgreSQL server's
// reserved-login rule is one of them.
func TestPatternsReachTheCatalog(t *testing.T) {
	const element = "dev.planton.azure.azurepostgresqlflexibleserver.v1alpha1.AzurePostgresqlFlexibleServerSpec.administrator_login"
	for _, p := range Patterns() {
		if p.Element == element && p.Pattern == "(?i)^pg_" {
			return
		}
	}
	t.Fatalf("no pattern (?i)^pg_ on %s: the walk missed the catalog's rules", element)
}
