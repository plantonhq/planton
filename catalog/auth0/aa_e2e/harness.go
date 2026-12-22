// Package aa_e2e implements the E2E provider harness for Auth0,
// using the Auth0 Management API for resource verification.
package aa_e2e

import (
	"context"
	"fmt"
	"os"
	"sync"

	"github.com/pkg/errors"
	"github.com/plantonhq/planton/catalog/auth0/aa_e2e/verify"
	"github.com/plantonhq/planton/e2e/framework/provider"
)

// Harness manages Auth0 E2E test lifecycle.
// Unlike Kubernetes (kind cluster), Auth0 is a SaaS API -- Setup validates
// credentials and Teardown is a no-op.
type Harness struct {
	client *ManagementClient
	// clientID is the harness's own application: fixtures enable it on
	// the connections they create.
	clientID string

	// mu guards deployedIDs which is written by VerifyDeployed
	// and read by VerifyDestroyed.
	mu          sync.Mutex
	deployedIDs map[string]string // kind -> resource ID
}

// NewHarness creates an Auth0 test harness.
// Credentials are read from AUTH0_DOMAIN, AUTH0_CLIENT_ID, AUTH0_CLIENT_SECRET env vars.
func NewHarness() *Harness {
	return &Harness{
		deployedIDs: make(map[string]string),
	}
}

// Setup authenticates with the Auth0 Management API and verifies connectivity.
func (h *Harness) Setup(ctx context.Context) error {
	domain := os.Getenv("AUTH0_DOMAIN")
	clientID := os.Getenv("AUTH0_CLIENT_ID")
	clientSecret := os.Getenv("AUTH0_CLIENT_SECRET")

	if domain == "" || clientID == "" || clientSecret == "" {
		return errors.New("AUTH0_DOMAIN, AUTH0_CLIENT_ID, and AUTH0_CLIENT_SECRET must be set")
	}

	fmt.Printf("  [auth0] Authenticating with tenant %s...\n", domain)

	client, err := NewManagementClient(domain, clientID, clientSecret)
	if err != nil {
		return errors.Wrap(err, "failed to create Auth0 Management API client")
	}
	h.clientID = clientID

	if err := client.VerifyConnectivity(); err != nil {
		return errors.Wrap(err, "Auth0 Management API connectivity check failed")
	}

	h.client = client
	fmt.Printf("  [auth0] Authenticated and connected to %s\n", domain)
	return nil
}

// Teardown is a no-op for Auth0 (no infrastructure to destroy).
func (h *Harness) Teardown(ctx context.Context) error {
	return nil
}

// VerifyDeployed checks that the deployed Auth0 resource exists via the Management API.
// The resource ID is extracted from outputs and stored for VerifyDestroyed.
func (h *Harness) VerifyDeployed(ctx context.Context, kindDir string, outputs map[string]interface{}) error {
	v, err := verify.GetVerifier(kindDir)
	if err != nil {
		return err
	}

	// A kind with no identifier (a tenant's settings: the tenant is the
	// object) names no id output and is verified with an empty id.
	id := ""
	if idOutput := v.IDOutput(); idOutput != "" {
		id = extractResourceID(outputs, idOutput)
		optional, _ := v.(verify.OptionalIDVerifier)
		if id == "" && (optional == nil || !optional.IDOutputOptional()) {
			return errors.Errorf("no resource ID found in outputs for %s (output %q)", kindDir, idOutput)
		}
	}

	// Store for VerifyDestroyed
	h.mu.Lock()
	key := kindKey(ctx, kindDir)
	h.deployedIDs[key] = id
	h.mu.Unlock()

	if err := v.VerifyExists(h.client, id); err != nil {
		return err
	}

	// A verifier that can read back what the manifest declared does so, with
	// the manifest this apply used (the upgrade manifest after an update).
	if sv, ok := v.(verify.SocialOptionsVerifier); ok {
		if manifestPath, _ := ctx.Value(provider.ManifestPathKey{}).(string); manifestPath != "" {
			declared, declares, err := declaredSocialOptions(manifestPath)
			if err != nil {
				return errors.Wrapf(err, "%s: reading what the manifest declares", kindDir)
			}
			if declares {
				return sv.VerifySocialOptions(h.client, id, declared)
			}
		}
	}
	return nil
}

// VerifyDestroyed confirms that the previously deployed Auth0 resource no longer exists.
func (h *Harness) VerifyDestroyed(ctx context.Context, kindDir string) error {
	v, err := verify.GetVerifier(kindDir)
	if err != nil {
		return err
	}

	h.mu.Lock()
	key := kindKey(ctx, kindDir)
	id, stored := h.deployedIDs[key]
	h.mu.Unlock()

	// An empty id is stored for a kind with no id output, and for one whose
	// id output is optional and was empty; only a missing entry means
	// VerifyDeployed never ran.
	if !stored && v.IDOutput() != "" {
		return errors.Errorf("no stored resource ID for %s -- VerifyDeployed may not have run", kindDir)
	}

	return v.VerifyAbsent(h.client, id)
}

// extractResourceID pulls the Auth0 resource ID from outputs, reading
// the output the kind's verifier names (both engines export the same
// output names for a kind, so one key serves both).
func extractResourceID(outputs map[string]interface{}, idOutput string) string {
	if outputs == nil {
		return ""
	}
	if id, ok := outputs[idOutput]; ok {
		switch v := id.(type) {
		case string:
			return v
		default:
			return fmt.Sprintf("%v", v)
		}
	}
	return ""
}

// kindKey creates a unique lookup key combining the manifest path (from context)
// and kind name, so concurrent tests for the same kind don't collide.
func kindKey(ctx context.Context, kindDir string) string {
	if mp, ok := ctx.Value(provider.ManifestPathKey{}).(string); ok && mp != "" {
		return mp + "::" + kindDir
	}
	return kindDir
}
