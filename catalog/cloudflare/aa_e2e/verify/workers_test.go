package verify

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pkg/errors"

	"github.com/plantonhq/planton/e2e/framework/provider"
)

// fakeAPI answers GetResult from a path-keyed table and finds every Worker.
type fakeAPI struct {
	results map[string]string
}

func (f *fakeAPI) ResourceExists(context.Context, string) (bool, error) { return true, nil }
func (f *fakeAPI) ResourceActive(context.Context, string) (bool, error) { return true, nil }
func (f *fakeAPI) ResourcePresent(context.Context, string, EnvelopePresence) (bool, error) {
	return true, nil
}
func (f *fakeAPI) AccountID() string { return "acct" }
func (f *fakeAPI) GetResult(_ context.Context, path string) (json.RawMessage, error) {
	body, ok := f.results[path]
	if !ok {
		return nil, errors.Errorf("GET %s returned 404", path)
	}
	return json.RawMessage(body), nil
}

// The probe's real split: 90% v1, 10% v2, made with the cf CLI.
const splitDeployments = `{"deployments":[
 {"id":"bb3cd008-749d-4071-ad73-ac8375e5fb5d","source":"cf_cli","strategy":"percentage",
  "versions":[{"version_id":"91ebe1bd-09dd-4d1d-a855-b2db81a0eb3d","percentage":90},{"version_id":"0e0d00f1-9ead-4883-926f-b303366c5dd0","percentage":10}]},
 {"id":"cacbd47c-7796-449c-ad53-9375619edf43","source":"terraform","strategy":"percentage",
  "versions":[{"version_id":"0e0d00f1-9ead-4883-926f-b303366c5dd0","percentage":100}]}]}`

func workerOutputs(deploymentID string) map[string]string {
	return map[string]string{
		"script_name":   "probe",
		"worker_id":     "w1",
		"version_id":    "0e0d00f1-9ead-4883-926f-b303366c5dd0",
		"deployment_id": deploymentID,
	}
}

func TestWorkerVerifier_TheDeclaredDeploymentMustServe(t *testing.T) {
	api := &fakeAPI{results: map[string]string{"accounts/acct/workers/scripts/probe/deployments": splitDeployments}}
	v := verifiers["cloudflareworker"]

	if err := v.VerifyExists(context.Background(), api, workerOutputs("bb3cd008-749d-4071-ad73-ac8375e5fb5d")); err != nil {
		t.Fatalf("the declared split serves, want no error: %v", err)
	}
	err := v.VerifyExists(context.Background(), api, workerOutputs("cacbd47c-7796-449c-ad53-9375619edf43"))
	if err == nil {
		t.Fatal("a split made outside the apply serves: the verifier must say so")
	}
	for _, want := range []string{"bb3cd008", "91ebe1bd-09dd-4d1d-a855-b2db81a0eb3d at 90%", "cf_cli"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal must name %q: %v", want, err)
		}
	}
}

func TestWorkerVerifier_InheritedBindingsMustBeOnTheUploadedVersion(t *testing.T) {
	manifest := filepath.Join(t.TempDir(), "inherit-secret.to.yaml")
	if err := os.WriteFile(manifest, []byte("spec:\n  inheritBindings:\n    - name: API_TOKEN\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx := context.WithValue(context.Background(), provider.ManifestPathKey{}, manifest)
	deployments := `{"deployments":[{"id":"d1","versions":[{"version_id":"0e0d00f1-9ead-4883-926f-b303366c5dd0","percentage":100}]}]}`
	versionPath := "accounts/acct/workers/workers/w1/versions/0e0d00f1-9ead-4883-926f-b303366c5dd0"
	v := verifiers["cloudflareworker"]

	kept := &fakeAPI{results: map[string]string{
		"accounts/acct/workers/scripts/probe/deployments": deployments,
		versionPath: `{"bindings":[{"name":"API_TOKEN","type":"secret_text"}]}`,
	}}
	if err := v.VerifyExists(ctx, kept, workerOutputs("d1")); err != nil {
		t.Fatalf("the secret is on the version, want no error: %v", err)
	}

	lost := &fakeAPI{results: map[string]string{
		"accounts/acct/workers/scripts/probe/deployments": deployments,
		versionPath: `{"bindings":[]}`,
	}}
	err := v.VerifyExists(ctx, lost, workerOutputs("d1"))
	if err == nil || !strings.Contains(err.Error(), "lost the inherited bindings API_TOKEN") {
		t.Fatalf("a lost secret must be named, got %v", err)
	}
}

func TestWorkerVerifier_WorkersLogsMustBeWhatTheManifestDeclares(t *testing.T) {
	deployments := `{"deployments":[{"id":"d1","versions":[{"version_id":"0e0d00f1-9ead-4883-926f-b303366c5dd0","percentage":100}]}]}`
	held := func(enabled, logs bool) *fakeAPI {
		worker, _ := json.Marshal(map[string]any{"observability": map[string]any{"enabled": enabled, "logs": map[string]any{"enabled": logs}}})
		return &fakeAPI{results: map[string]string{
			"accounts/acct/workers/scripts/probe/deployments": deployments,
			"accounts/acct/workers/workers/w1":                string(worker),
		}}
	}
	v := verifiers["cloudflareworker"]
	for _, tc := range []struct {
		name     string
		manifest string
		enabled  bool
		logs     bool
		wantErr  string
	}{
		// Observability on with no logs block means Workers Logs on: what Kiln29's
		// site met, where Cloudflare kept logs off.
		{"no logs block, logs off in Cloudflare", "spec:\n  observability:\n    enabled: true\n", true, false, "Workers Logs false, the manifest declares observability true and Workers Logs true"},
		{"no logs block, logs on in Cloudflare", "spec:\n  observability:\n    enabled: true\n", true, true, ""},
		{"logs turned off explicitly", "spec:\n  observability:\n    enabled: true\n    logs:\n      enabled: false\n", true, false, ""},
		{"no observability in the manifest", "spec: {}\n", false, false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			manifest := filepath.Join(t.TempDir(), "worker.yaml")
			if err := os.WriteFile(manifest, []byte(tc.manifest), 0o600); err != nil {
				t.Fatal(err)
			}
			ctx := context.WithValue(context.Background(), provider.ManifestPathKey{}, manifest)
			err := v.VerifyExists(ctx, held(tc.enabled, tc.logs), workerOutputs("d1"))
			if tc.wantErr == "" && err != nil {
				t.Fatalf("want no error, got %v", err)
			}
			if tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Fatalf("want %q, got %v", tc.wantErr, err)
			}
		})
	}
}
