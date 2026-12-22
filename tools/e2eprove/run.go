package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/plantonhq/planton/e2e/framework/runner"
)

// proveClusterName is the kind cluster a Kubernetes prove run deploys into.
// The open-source harness and the platform's e2e testbed both default to
// "planton-e2e", so a prove run that shared that name could have its cluster
// deleted by another session's teardown mid-run; the prover keeps its own.
const proveClusterName = "planton-e2e-prove"

// checkoutState is what the shared checkout's uncommitted work means for a
// run: the kinds to skip (another session is editing them, so their bytes are
// nobody's to prove) and the files that are only noted.
type checkoutState struct {
	dirtyKinds []string
	noted      []string
}

// readCheckout sorts every uncommitted path against what the run compiles
// and deploys:
//
//   - inside one of the provider's kind folders: that kind is skipped;
//   - inside another provider's kind folder: ignored (a broken compile fails
//     the run loudly, and each lane's module digest guards the bytes);
//   - a Go file the e2e test binary compiles, anywhere else (the harness, a
//     shared package, the provider's aa_ folders): the run is refused, since
//     it would change what every lane runs;
//   - anything else is noted in the summary.
func readCheckout(root, provider string) (checkoutState, error) {
	dirty, err := uncommittedPaths(root)
	if err != nil {
		return checkoutState{}, err
	}
	compiled, err := compiledGoFiles(root, lanePackage(provider))
	if err != nil {
		return checkoutState{}, err
	}
	return sortUncommitted(dirty, compiled, provider)
}

// sortUncommitted is readCheckout's rule over paths already read.
func sortUncommitted(dirty []string, compiled map[string]bool, provider string) (checkoutState, error) {
	var state checkoutState
	var refused []string
	for _, path := range dirty {
		parts := strings.Split(path, "/")
		if len(parts) >= 4 && parts[0] == "catalog" && !strings.HasPrefix(parts[2], "aa_") {
			if parts[1] == provider {
				state.dirtyKinds = append(state.dirtyKinds, parts[2])
			}
			continue
		}
		if compiled[path] {
			refused = append(refused, path)
			continue
		}
		state.noted = append(state.noted, path)
	}
	if len(refused) > 0 {
		return state, fmt.Errorf("uncommitted Go files that every lane compiles; land them (or wait for the session that owns them) before proving: %s", strings.Join(refused, ", "))
	}
	state.dirtyKinds = unique(state.dirtyKinds)
	return state, nil
}

func uncommittedPaths(root string) ([]string, error) {
	cmd := exec.Command("git", "status", "--porcelain", "-uall")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("reading the checkout's state: %w", err)
	}
	var paths []string
	for _, line := range strings.Split(string(out), "\n") {
		if len(line) < 4 {
			continue
		}
		path := line[3:]
		if i := strings.Index(path, " -> "); i >= 0 {
			path = path[i+4:]
		}
		paths = append(paths, path)
	}
	return paths, nil
}

// compiledGoFiles is every non-test Go file of every package the provider's
// e2e test binary compiles, relative to the repository root. A dependency's
// own _test.go files never reach the binary, so they never count.
func compiledGoFiles(root, pkg string) (map[string]bool, error) {
	cmd := exec.Command("go", "list", "-tags=e2e", "-deps", "-test", "-f", `{{.Dir}}|{{join .GoFiles ","}}|{{join .TestGoFiles ","}}|{{.ImportPath}}`, pkg)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("listing what the e2e binary compiles: %w", err)
	}
	files := map[string]bool{}
	lanePkg := strings.TrimSuffix(strings.TrimPrefix(pkg, "./"), "/")
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		fields := strings.SplitN(line, "|", 4)
		if len(fields) != 4 {
			continue
		}
		rel, err := filepath.Rel(root, fields[0])
		if err != nil || strings.HasPrefix(rel, "..") {
			continue
		}
		names := strings.Split(fields[1], ",")
		if filepath.ToSlash(rel) == lanePkg {
			// The lane package's own tests are the lanes.
			names = append(names, strings.Split(fields[2], ",")...)
		}
		for _, name := range names {
			if name != "" {
				files[filepath.ToSlash(filepath.Join(rel, name))] = true
			}
		}
	}
	return files, nil
}

// lanePackage is where a provider's lanes live: Kubernetes' in the e2e
// package itself, every other provider's in e2e/<provider>.
func lanePackage(provider string) string {
	if provider == "kubernetes" {
		return "./e2e/"
	}
	return "./e2e/" + provider + "/"
}

// laneRun is how one prove run invokes go test.
type laneRun struct {
	root, provider, resultsDir, runDir, timeout string
	kinds, skipKinds                            []string
	// tofuDir, when set, is put first on the lanes' PATH, so they run the
	// OpenTofu release customers' runners run.
	tofuDir string
}

// runLanes runs the provider's OpenTofu lanes in prove mode. go test's JSON
// stream is kept whole in lanes.jsonl, and each finished lane is printed as it
// ends: a run takes hours, and go test prints nothing for a package until it
// finishes.
func runLanes(r laneRun) error {
	args := []string{"test", "-tags=e2e", "-count=1", "-json", "-timeout", r.timeout, "-run", testPattern(r.kinds)}
	if len(r.skipKinds) > 0 {
		args = append(args, "-skip", testPattern(r.skipKinds))
	}
	args = append(args, lanePackage(r.provider))
	cmd := exec.Command("go", args...)
	cmd.Dir = r.root
	cmd.Env = append(os.Environ(), runner.ProveEnvVar+"=1", runner.ProveResultsDirEnvVar+"="+r.resultsDir)
	if r.provider == "kubernetes" && os.Getenv("PLANTON_E2E_KIND_CLUSTER_NAME") == "" {
		cmd.Env = append(cmd.Env, "PLANTON_E2E_KIND_CLUSTER_NAME="+proveClusterName)
	}
	if r.tofuDir != "" {
		cmd.Env = append(cmd.Env, "PATH="+r.tofuDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	}
	log, err := os.Create(filepath.Join(r.runDir, "lanes.jsonl"))
	if err != nil {
		return err
	}
	defer log.Close()
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	lanesProcess.Store(cmd.Process)
	defer lanesProcess.Store(nil)
	printFinishedLanes(io.TeeReader(stdout, log))
	return cmd.Wait()
}

// testPattern matches the OpenTofu lanes of the given kind folders, or of
// every kind when none is given. Test names spell the kind in Go's case
// (TestKubernetesCertManager_Terraform), so the match ignores case.
func testPattern(kinds []string) string {
	if len(kinds) == 0 {
		return "_(Terraform|Tofu)$"
	}
	return "(?i)^Test(" + strings.Join(kinds, "|") + ")_(Terraform|Tofu)$"
}

// printFinishedLanes prints one line for every top-level test go test
// reports finished.
func printFinishedLanes(stream io.Reader) {
	scanner := bufio.NewScanner(stream)
	scanner.Buffer(make([]byte, 1024*1024), 16*1024*1024)
	for scanner.Scan() {
		var event struct {
			Action  string
			Test    string
			Elapsed float64
		}
		if json.Unmarshal(scanner.Bytes(), &event) != nil || event.Test == "" || strings.Contains(event.Test, "/") {
			continue
		}
		switch event.Action {
		case "pass", "fail", "skip":
			fmt.Printf("  %-4s %s (%.0fs)\n", event.Action, event.Test, event.Elapsed)
		}
	}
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
	sort.Strings(out)
	return out
}
