package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sigs.k8s.io/yaml"

	"github.com/plantonhq/planton/e2e/framework/runner"
)

// scenarioRoot is a checkout holding only the named scenario files of
// catalog/aws/awsvpc, each with the given annotations.
func scenarioRoot(t *testing.T, scenarios map[string]map[string]string) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "catalog", "aws", "awsvpc", "e2e", "scenarios")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, annotations := range scenarios {
		body := "apiVersion: aws.planton.ai/v1\nkind: AwsVpc\nmetadata:\n  name: " + name + "\n"
		if len(annotations) > 0 {
			body += "  annotations:\n"
			for k, v := range annotations {
				body += "    " + k + ": " + v + "\n"
			}
		}
		if err := os.WriteFile(filepath.Join(dir, name+".yaml"), []byte(body+"spec: {}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func readQueue[T any](t *testing.T, runDir, name string) []T {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(runDir, name))
	if err != nil {
		t.Fatal(err)
	}
	var entries []T
	if err := yaml.Unmarshal(raw, &entries); err != nil {
		t.Fatal(err)
	}
	return entries
}

func TestAScenarioThatNeverFinishedKeepsItsKindUnproven(t *testing.T) {
	root := scenarioRoot(t, map[string]map[string]string{"minimal": nil, "full": nil})
	runDir := t.TempDir()
	summary, err := record(runAccount{
		root: root, provider: "aws", runDir: runDir, kinds: []string{"awsvpc"},
		results: []runner.ProveResult{{Kind: "awsvpc", Scenario: "minimal", Passed: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "catalog", "aws", "awsvpc", "e2e", "proof.yaml")); err == nil {
		t.Fatal("a kind with an unfinished scenario must get no proof")
	}
	if !strings.Contains(summary, "proven (0)") {
		t.Fatalf("the kind must not be listed proven:\n%s", summary)
	}
	broken := readQueue[queueEntry](t, runDir, "broken.yaml")
	if len(broken) != 1 || broken[0].Kind != "awsvpc" || broken[0].Scenario != "full" || broken[0].Error != "scenario full did not finish (timeout or interrupted run)" {
		t.Fatalf("the unfinished scenario must be listed broken, got %+v", broken)
	}
}

func TestAScenarioSkippedForUnsetRequiredEnvIsSkippedNotUnfinished(t *testing.T) {
	const unset = "PLANTON_E2E_PROVER_TEST_NEVER_SET"
	os.Unsetenv(unset)
	root := scenarioRoot(t, map[string]map[string]string{
		"minimal": nil,
		"peer":    {runner.ScenarioRequiredEnvAnnotation: unset},
	})
	o := &kindOutcome{kind: "awsvpc", ran: map[string]bool{"minimal": true}, proved: []runner.ProveResult{{Kind: "awsvpc", Scenario: "minimal", Passed: true}}}
	owed, err := owedScenarios(root, "aws", "awsvpc")
	if err != nil {
		t.Fatal(err)
	}
	unfinished, skips := reconcile(o, owed, laneAccount{})
	if len(unfinished) != 0 {
		t.Fatalf("a scenario whose required env is unset never runs here, so it is not unfinished: %v", unfinished)
	}
	if len(skips) != 1 || skips[0].Scenario != "peer" || !strings.Contains(skips[0].Reason, unset) {
		t.Fatalf("the skip must be listed per scenario with the missing variable, got %+v", skips)
	}

	// Through the recorder: nothing broken, and the per-scenario skip is
	// written beside whatever became of the kind.
	runDir := t.TempDir()
	if _, err := record(runAccount{root: root, provider: "aws", runDir: runDir, kinds: []string{"awsvpc"}, results: o.proved}); err != nil {
		t.Fatal(err)
	}
	if broken := readQueue[queueEntry](t, runDir, "broken.yaml"); len(broken) != 0 {
		t.Fatalf("an env-skipped scenario must not break the kind, got %+v", broken)
	}
	var found bool
	for _, s := range readQueue[skippedEntry](t, runDir, "skipped.yaml") {
		found = found || (s.Kind == "awsvpc" && s.Scenario == "peer")
	}
	if !found {
		t.Fatal("skipped.yaml must name the env-skipped scenario")
	}
}

func TestAScenarioTheLaneSkippedIsNotUnfinished(t *testing.T) {
	stream := strings.Join([]string{
		`{"Action":"run","Test":"TestAwsVpc_Terraform"}`,
		`{"Action":"run","Test":"TestAwsVpc_Terraform/minimal"}`,
		`{"Action":"pass","Test":"TestAwsVpc_Terraform/minimal"}`,
		`{"Action":"run","Test":"TestAwsVpc_Terraform/real"}`,
		`{"Action":"output","Test":"TestAwsVpc_Terraform/real","Output":"=== RUN   TestAwsVpc_Terraform/real\n"}`,
		`{"Action":"output","Test":"TestAwsVpc_Terraform/real","Output":"    aws_test.go:12: scenario awsvpc/real: needs a real cluster\n"}`,
		`{"Action":"output","Test":"TestAwsVpc_Terraform/real","Output":"--- SKIP: TestAwsVpc_Terraform/real (0.00s)\n"}`,
		`{"Action":"skip","Test":"TestAwsVpc_Terraform/real"}`,
		`{"Action":"run","Test":"TestAwsVpc_Terraform/full"}`,
	}, "\n")
	lanes := parseLaneAccount(strings.NewReader(stream))
	if !lanes.started["awsvpc"]["full"] {
		t.Fatalf("the lane's started subtests are keyed by kind folder, got %v", lanes.started)
	}
	o := &kindOutcome{kind: "awsvpc", ran: map[string]bool{"minimal": true}}
	unfinished, skips := reconcile(o, []owedScenario{{name: "minimal"}, {name: "real"}, {name: "full"}}, lanes)
	if len(unfinished) != 1 || unfinished[0] != "full" {
		t.Fatalf("only the scenario neither finished nor skipped is unfinished, got %v", unfinished)
	}
	if len(skips) != 1 || skips[0].Reason != "scenario awsvpc/real: needs a real cluster" {
		t.Fatalf("the lane's own skip reason is kept, got %+v", skips)
	}
}
