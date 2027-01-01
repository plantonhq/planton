// Command e2eprove proves a provider's catalog kinds: it runs each kind's
// existing e2e lanes in prove mode (OpenTofu, as an identity holding exactly
// the kind's iac/permissions.yaml, importing by adoption), then records what
// passed. For a kind whose every proving scenario passed it writes
// e2e/proof.yaml and marks the groups the run held proven; it lists the kinds
// a cloud refused (with the permission it named) and the kinds that broke for
// any other reason. A kind with a scenario that never finished is broken,
// never proven. Before the lanes start it waits for one of the machine's
// heavy-work slots (~/.cache/planton-heavy) and for enough free disk, and it
// gives the slot back however it ends. It never commits: review the diff,
// then commit it.
//
//	make e2e-prove provider=aws [kinds=awss3bucket,awsvpc]
package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/plantonhq/planton/e2e/framework/runner"
	"github.com/plantonhq/planton/pkg/e2e/profile"
	kindv1 "github.com/plantonhq/planton/qa/catalogkinde2eprofile/v1"
)

func main() {
	provider := flag.String("provider", "", "the provider to prove (aws, gcp, azure, kubernetes, cloudflare, digitalocean, auth0, stripe, openfga)")
	kinds := flag.String("kinds", "", "comma-separated kind directories to prove (default: every kind of the provider)")
	repo := flag.String("repo", ".", "the open-source checkout")
	timeout := flag.String("timeout", "600m", "go test's timeout for the whole run; size a batch (--kinds) to fit under it")
	tofuDir := flag.String("tofu", "", "a directory holding the tofu binary the lanes run, put first on their PATH (the release customers' runners pin)")
	restamp := flag.Bool("restamp-import-digests", false, "rewrite every committed proof's import recipe digest from the files in the commit that wrote it, then exit")
	recordFromDir := flag.String("record-from", "", "record a finished run again from its folder (build/e2e-prove/<run>), with this recorder and every usual check, then exit")
	reattestRule := flag.String("reattest", "", "an inert change (comments, delete-wait, label-rename): re-record against today's modules every proof whose module changed only by it, list the rest, then exit; --kinds scopes it")
	renameMap := flag.String("rename-map", "", "with --reattest label-rename, the label-key rename map (keys, prefixes, dropped) it applies")
	backfillActs := flag.Bool("backfill-update-acts", false, "record on every committed OpenTofu proof that predates update acts whether its run updated the kind, from its scenarios as they stood when the run began, then exit")
	scrubReasons := flag.Bool("scrub-import-reasons", false, "remove the proving machine's paths from every committed proof's import reason, keeping every date and digest, then exit")
	dryRun := flag.Bool("dry-run", false, "with --reattest, print what would change and write nothing")
	flag.Parse()
	// The tool is prove mode: the profile rule it applies to pick kinds is
	// the one the lanes apply under it.
	os.Setenv(runner.ProveEnvVar, "1")
	if *provider == "" {
		fail(fmt.Errorf("--provider is required"))
	}
	root, err := filepath.Abs(*repo)
	if err != nil {
		fail(err)
	}
	if *backfillActs {
		if err := backfillUpdateActs(root, *provider); err != nil {
			fail(err)
		}
		return
	}
	if *scrubReasons {
		if err := scrubImportReasons(root, *provider); err != nil {
			fail(err)
		}
		return
	}
	if *restamp {
		if err := restampImportDigests(root, *provider); err != nil {
			fail(err)
		}
		return
	}
	if *reattestRule != "" {
		change, err := inertChangeNamed(*reattestRule, *renameMap, *provider)
		if err != nil {
			fail(err)
		}
		if err := reattest(root, *provider, change, splitList(*kinds), *dryRun); err != nil {
			fail(err)
		}
		return
	}
	if *recordFromDir != "" {
		summary, err := recordFrom(root, *provider, *recordFromDir, splitList(*kinds))
		if err != nil {
			fail(err)
		}
		fmt.Print(summary)
		return
	}
	startedAt := headCommit(root)
	state, err := readCheckout(root, *provider)
	if err != nil {
		fail(err)
	}
	wanted := splitList(*kinds)
	if len(wanted) == 0 {
		if wanted, err = providerKinds(root, *provider); err != nil {
			fail(err)
		}
	}
	var run, skipKinds []string
	var skipped []skippedEntry
	for _, kind := range wanted {
		switch reason := notRunReason(root, *provider, kind, state); {
		case reason == "":
			run = append(run, kind)
		default:
			skipped = append(skipped, skippedEntry{Kind: kind, Reason: reason})
			skipKinds = append(skipKinds, kind)
		}
	}
	runDir := filepath.Join(root, "build", "e2e-prove", *provider+"-"+time.Now().UTC().Format("20060102-150405"))
	resultsDir := filepath.Join(runDir, "results")
	if err := os.MkdirAll(resultsDir, 0o755); err != nil {
		fail(err)
	}
	fmt.Printf("proving %d %s kinds (%d not run, listed at the end); lane results in %s\n", len(run), *provider, len(skipped), resultsDir)
	var testErr error
	if len(run) > 0 {
		share, err := newMachineShare(root, fmt.Sprintf("e2eprove --provider %s --kinds %d kinds", *provider, len(run)))
		if err != nil {
			fail(err)
		}
		releaseOnSignal()
		slot, err := share.take()
		if err != nil {
			fail(err)
		}
		held.Store(slot)
		defer releaseSlot()
		lanes := laneRun{root: root, provider: *provider, resultsDir: resultsDir, runDir: runDir, timeout: *timeout, tofuDir: *tofuDir}
		if *kinds != "" {
			lanes.kinds = run
		} else {
			lanes.skipKinds = skipKinds
		}
		testErr = runLanes(lanes)
	}
	if now := headCommit(root); startedAt != "" && now != "" && now != startedAt {
		// The tree moved while this run waited and ran: record with the
		// recorder the tree holds now, which reads what the tree holds now.
		fmt.Printf("the checkout moved from %s to %s during the run; recording with the current recorder\n", startedAt[:10], now[:10])
		if err := writeSkipped(runDir, skipped); err != nil {
			fail(err)
		}
		if err := recordWithCurrentRecorder(root, *provider, runDir, wanted); err != nil {
			fail(err)
		}
		if testErr != nil {
			fmt.Printf("\ngo test ended with: %v (the lanes above that failed say why)\n", testErr)
		}
		return
	}
	results, err := readResults(resultsDir)
	if err != nil {
		fail(err)
	}
	summary, err := record(runAccount{root: root, provider: *provider, runDir: runDir, results: results, kinds: wanted, skipped: skipped, noted: state.noted})
	if err != nil {
		fail(err)
	}
	fmt.Print(summary)
	if testErr != nil {
		fmt.Printf("\ngo test ended with: %v (the lanes above that failed say why)\n", testErr)
	}
}

// providerKinds is every kind folder of the provider that carries an e2e
// profile.
func providerKinds(root, provider string) ([]string, error) {
	profiles, err := filepath.Glob(filepath.Join(root, "catalog", provider, "*", "e2e", "profile.yaml"))
	if err != nil {
		return nil, err
	}
	var kinds []string
	for _, p := range profiles {
		kinds = append(kinds, filepath.Base(filepath.Dir(filepath.Dir(p))))
	}
	return kinds, nil
}

// notRunReason says why the run leaves a kind out, or "" when it runs: another
// session's uncommitted edits, or its profile's status (the same rule the
// lanes apply, runner.ProfileSkipReason, under prove mode).
func notRunReason(root, provider, kind string, state checkoutState) string {
	if contains(state.dirtyKinds, kind) {
		return "uncommitted edits by another session; prove it once they land"
	}
	p, err := profile.LoadKindProfile(root, provider, kind)
	if err != nil || p.GetSpec() == nil {
		return ""
	}
	if p.GetSpec().GetStatus() == kindv1.CatalogKindE2EProfileSpec_real_cluster {
		return "runs only against a real cluster: " + p.GetSpec().GetDeferredReason()
	}
	return runner.ProfileSkipReason(p.GetSpec())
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

// held is the heavy-work slot this run holds; lanesProcess is the go test it
// started. Both are read by the signal handler.
var (
	held         atomic.Pointer[heldSlot]
	lanesProcess atomic.Pointer[os.Process]
)

func releaseSlot() {
	held.Load().release()
}

// releaseOnSignal gives the slot back on Ctrl-C or SIGTERM, passing the
// signal on to the lanes so no heavy work outlives its slot.
func releaseOnSignal() {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	go func() {
		sig := <-signals
		if p := lanesProcess.Load(); p != nil {
			_ = p.Signal(sig)
		}
		releaseSlot()
		fmt.Fprintf(os.Stderr, "e2eprove: %v; stopped and gave back the heavy-work slot\n", sig)
		code := 130
		if sig == syscall.SIGTERM {
			code = 143
		}
		os.Exit(code)
	}()
}

func fail(err error) {
	releaseSlot()
	fmt.Fprintln(os.Stderr, "e2eprove:", err)
	os.Exit(1)
}
