// Package aa_e2e implements the E2E provider harness for OpenFGA: it runs one local OpenFGA server
// per test process in Docker, and reads what the modules created, changed and left behind
// through the server's HTTP API.
package aa_e2e

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/pkg/errors"
	"github.com/plantonhq/planton/catalog/openfga/aa_e2e/verify"
	"github.com/plantonhq/planton/e2e/framework/provider"
	"github.com/plantonhq/planton/e2e/framework/runner"
)

const (
	// envAPIURL and envAPIToken are the variables the openfga/openfga provider reads. Setup
	// exports them, so every lane and prerequisite deploys against the harness's server.
	envAPIURL   = "FGA_API_URL"
	envAPIToken = "FGA_API_TOKEN"

	// healthTimeout bounds how long Setup waits for a started server to serve.
	healthTimeout = 90 * time.Second
)

// Harness manages the OpenFGA E2E lifecycle. Setup starts the server with a pre-shared key made
// for this process; Teardown stops and removes it. Nothing outlives the process.
type Harness struct {
	runID     string
	container string
	apiURL    string
	key       string
	client    *Client

	// mu guards deployed, written by VerifyDeployed and read by VerifyDestroyed, the upgrade's
	// judgment and the out-of-band act.
	mu       sync.Mutex
	deployed map[string]verify.Ref // manifest path + kind -> the object
}

// NewHarness creates an OpenFGA harness whose server's container carries the run id.
func NewHarness(runID string) *Harness {
	return &Harness{runID: runID, deployed: make(map[string]verify.Ref)}
}

// Setup removes the containers killed processes left, starts the server, waits for /healthz, proves the key authenticates, and exports the
// server's address and key for the lanes.
func (h *Harness) Setup(ctx context.Context) error {
	if h.runID == "" {
		return errors.New("the OpenFGA harness needs the run id that names its container")
	}
	if err := removeLeftovers(ctx); err != nil {
		return err
	}
	key, err := newKey()
	if err != nil {
		return err
	}
	name := containerName(h.runID)
	if _, err := docker(ctx, runArgs(name, key)...); err != nil {
		return errors.Wrapf(err, "starting the OpenFGA server (%s)", serverImage)
	}
	h.container = name
	if err := h.connect(ctx, key); err != nil {
		_ = h.Teardown(ctx)
		return err
	}
	fmt.Printf("  [openfga] %s serving at %s in container %s\n", serverImage, h.apiURL, name)
	return nil
}

func (h *Harness) connect(ctx context.Context, key string) error {
	out, err := docker(ctx, "port", h.container, "8080/tcp")
	if err != nil {
		return errors.Wrap(err, "reading the OpenFGA server's port")
	}
	apiURL, err := apiURLFromPort(out)
	if err != nil {
		return err
	}
	healthCtx, cancel := context.WithTimeout(ctx, healthTimeout)
	defer cancel()
	if err := waitHealthy(healthCtx, apiURL); err != nil {
		return err
	}
	client := NewClient(apiURL, key)
	if err := client.VerifyConnectivity(); err != nil {
		return err
	}
	h.apiURL, h.key, h.client = apiURL, key, client
	os.Setenv(envAPIURL, apiURL)
	os.Setenv(envAPIToken, key)
	return nil
}

// Teardown stops and removes the server's container, with every store in it.
func (h *Harness) Teardown(ctx context.Context) error {
	if h.container == "" {
		return nil
	}
	if _, err := docker(context.WithoutCancel(ctx), "rm", "-f", h.container); err != nil {
		return errors.Wrapf(err, "removing the OpenFGA container %s", h.container)
	}
	h.container = ""
	return nil
}

// VerifyDeployed locates the object from the outputs and the store the applied manifest declares,
// stores it for VerifyDestroyed, and reads it back. A second act is judged against the first.
func (h *Harness) VerifyDeployed(ctx context.Context, kindDir string, outputs map[string]interface{}) error {
	v, err := verify.GetVerifier(kindDir)
	if err != nil {
		return err
	}
	ref, err := h.locate(ctx, v, outputs)
	if err != nil {
		return err
	}
	h.mu.Lock()
	h.deployed[kindKey(ctx, kindDir)] = ref
	h.mu.Unlock()

	if err := v.VerifyExists(h.client, ref); err != nil {
		return err
	}
	if firstAct, _ := ctx.Value(provider.FirstActManifestPathKey{}).(string); firstAct != "" {
		return h.verifyUpgrade(ctx, v, kindDir, firstAct, ref)
	}
	return nil
}

func (h *Harness) locate(ctx context.Context, v verify.Verifier, outputs map[string]interface{}) (verify.Ref, error) {
	manifestPath, _ := ctx.Value(provider.ManifestPathKey{}).(string)
	storeID, err := declaredStoreID(manifestPath)
	if err != nil {
		return verify.Ref{}, err
	}
	return v.Locate(outputs, storeID)
}

// verifyUpgrade judges a second act against the first: the second manifest declares whether the
// upgrade kept the object (in-place) or replaced it. A replaced object must meet its kind's
// destroy truth: an old store or tuple gone, an old model still readable. A second act that
// declares nothing is refused, never passed unjudged.
func (h *Harness) verifyUpgrade(ctx context.Context, v verify.Verifier, kindDir, firstAct string, ref verify.Ref) error {
	secondAct, _ := ctx.Value(provider.ManifestPathKey{}).(string)
	expectation, _ := runner.ManifestAnnotation(secondAct, provider.ExpectUpgradeAnnotation)
	h.mu.Lock()
	first, stored := h.deployed[firstAct+"::"+kindDir]
	h.mu.Unlock()
	if !stored {
		return errors.Errorf("%s: nothing stored for the first act (%s)", kindDir, firstAct)
	}
	switch expectation {
	case provider.UpgradeInPlace:
		if ref != first {
			return errors.Errorf("%s: the upgrade is declared %s, but it now holds %s where the first act created %s: the change replaced it",
				kindDir, provider.UpgradeInPlace, ref, first)
		}
		return nil
	case provider.UpgradeReplaced:
		if ref == first {
			return errors.Errorf("%s: the upgrade is declared %s, but %s is unchanged: the change was applied in place", kindDir, provider.UpgradeReplaced, ref)
		}
		return errors.Wrapf(v.VerifyDestroyed(h.client, first), "%s: the object the upgrade replaced (%s)", kindDir, first)
	default:
		return errors.Errorf("%s: the second act must declare %s: %s or %s (got %q)",
			kindDir, provider.ExpectUpgradeAnnotation, provider.UpgradeInPlace, provider.UpgradeReplaced, expectation)
	}
}

// VerifyDestroyed checks what destroy left: a store or tuple gone, a model still readable.
func (h *Harness) VerifyDestroyed(ctx context.Context, kindDir string) error {
	v, err := verify.GetVerifier(kindDir)
	if err != nil {
		return err
	}
	ref, err := h.stored(ctx, kindDir)
	if err != nil {
		return err
	}
	return v.VerifyDestroyed(h.client, ref)
}

// DeleteOutOfBand deletes the deployed object through OpenFGA's API, for the out-of-band act.
// Only a kind OpenFGA can delete qualifies: a model cannot be deleted.
func (h *Harness) DeleteOutOfBand(ctx context.Context, tc *provider.KindTestContext) error {
	v, err := verify.GetVerifier(tc.Kind)
	if err != nil {
		return err
	}
	d, ok := v.(verify.OutOfBandDeletable)
	if !ok {
		return errors.Errorf("%s: OpenFGA cannot delete this object, so the out-of-band act does not apply", tc.Kind)
	}
	ref, err := h.stored(ctx, tc.Kind)
	if err != nil {
		return err
	}
	if err := d.DeleteOutOfBand(h.client, ref); err != nil {
		return err
	}
	fmt.Printf("  [openfga] deleted %s outside Planton\n", ref)
	return nil
}

func (h *Harness) stored(ctx context.Context, kindDir string) (verify.Ref, error) {
	h.mu.Lock()
	ref, ok := h.deployed[kindKey(ctx, kindDir)]
	h.mu.Unlock()
	if !ok {
		return verify.Ref{}, errors.Errorf("nothing stored for %s -- VerifyDeployed may not have run", kindDir)
	}
	return ref, nil
}

// kindKey combines the manifest path from the context with the kind, so scenarios of one kind
// running side by side never share an object.
func kindKey(ctx context.Context, kindDir string) string {
	if mp, ok := ctx.Value(provider.ManifestPathKey{}).(string); ok && mp != "" {
		return mp + "::" + kindDir
	}
	return kindDir
}
