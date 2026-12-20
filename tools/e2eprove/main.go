// Command e2eprove proves a provider's catalog kinds: it runs each kind's
// existing e2e lanes in prove mode (OpenTofu, as an identity holding exactly
// the kind's iac/permissions.yaml, importing by adoption), then records what
// passed. For a kind whose every proving scenario passed it writes
// e2e/proof.yaml and marks the groups the run held proven; it lists the kinds
// a cloud refused (with the permission it named) and the kinds that broke for
// any other reason. It never commits: review the diff, then commit it.
//
//	make e2e-prove provider=aws [kinds=awss3bucket,awsvpc]
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	provider := flag.String("provider", "", "the provider to prove (aws, gcp, azure, kubernetes, cloudflare, digitalocean, auth0, stripe)")
	kinds := flag.String("kinds", "", "comma-separated kind directories to prove (default: every kind of the provider)")
	repo := flag.String("repo", ".", "the open-source checkout")
	timeout := flag.String("timeout", "600m", "go test's timeout for the whole run")
	flag.Parse()
	if *provider == "" {
		fail(fmt.Errorf("--provider is required"))
	}
	root, err := filepath.Abs(*repo)
	if err != nil {
		fail(err)
	}
	selected := splitList(*kinds)
	if err := refuseDirtyKinds(root, *provider, selected); err != nil {
		fail(err)
	}
	runDir := filepath.Join(root, "build", "e2e-prove", *provider+"-"+time.Now().UTC().Format("20060102-150405"))
	resultsDir := filepath.Join(runDir, "results")
	if err := os.MkdirAll(resultsDir, 0o755); err != nil {
		fail(err)
	}
	fmt.Printf("proving %s kinds; lane results in %s\n", *provider, resultsDir)
	testErr := runLanes(root, *provider, selected, resultsDir, *timeout)
	results, err := readResults(resultsDir)
	if err != nil {
		fail(err)
	}
	summary, err := record(root, *provider, results, runDir)
	if err != nil {
		fail(err)
	}
	fmt.Print(summary)
	if testErr != nil {
		fmt.Printf("\ngo test ended with: %v (the lanes above that failed say why)\n", testErr)
	}
}

func splitList(value string) []string {
	var out []string
	for _, v := range strings.Split(value, ",") {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "e2eprove:", err)
	os.Exit(1)
}
