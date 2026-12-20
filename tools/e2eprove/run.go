package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/plantonhq/planton/e2e/framework/runner"
)

// refuseDirtyKinds refuses kinds whose folders carry uncommitted edits: a
// proof names the module digest the run deployed, and bytes nobody committed
// are another session's live work, never something to prove.
func refuseDirtyKinds(root, provider string, kinds []string) error {
	path := "catalog/" + provider
	cmd := exec.Command("git", "status", "--porcelain", "--", path)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("reading the checkout's state: %w", err)
	}
	var dirty []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if len(line) < 4 {
			continue
		}
		parts := strings.Split(strings.TrimSpace(line[3:]), "/")
		if len(parts) < 3 || (len(kinds) > 0 && !contains(kinds, parts[2])) {
			continue
		}
		dirty = append(dirty, parts[2])
	}
	if len(dirty) > 0 {
		return fmt.Errorf("these kinds have uncommitted edits and cannot be proven until they land: %s", strings.Join(unique(dirty), ", "))
	}
	return nil
}

// runLanes runs the provider's OpenTofu lanes in prove mode. Kubernetes'
// lanes live in the e2e package itself; every other provider's in
// e2e/<provider>.
func runLanes(root, provider string, kinds []string, resultsDir, timeout string) error {
	pkg := "./e2e/" + provider + "/"
	if provider == "kubernetes" {
		pkg = "./e2e/"
	}
	pattern := "_(Terraform|Tofu)$"
	if len(kinds) > 0 {
		pattern = "(?i)^Test(" + strings.Join(kinds, "|") + ")_(Terraform|Tofu)$"
	}
	cmd := exec.Command("go", "test", "-tags=e2e", "-count=1", "-timeout", timeout, "-run", pattern, pkg)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), runner.ProveEnvVar+"=1", runner.ProveResultsDirEnvVar+"="+resultsDir)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

func contains(list []string, v string) bool {
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}

func unique(list []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, v := range list {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}
