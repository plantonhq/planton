package tofumodule

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	cloudflareworkerv1alpha1 "github.com/plantonhq/planton/catalog/cloudflare/cloudflareworker/v1alpha1"
	"github.com/plantonhq/planton/internal/manifest"
	"github.com/plantonhq/planton/pkg/iac/iacinput"
	"github.com/plantonhq/planton/pkg/iac/iacinput/iacinputproviderconfig"
	"github.com/plantonhq/planton/pkg/iac/tofu/generators"
	"github.com/plantonhq/planton/shared"
	"github.com/plantonhq/planton/shared/catalogkind"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
	"google.golang.org/protobuf/proto"
)

// Credential-isolated plans of the CloudflareWorker OpenTofu module, driven through the same
// seam the CLI and the platform runner use: an IaC input built from a manifest and a provider
// config, handed to GetProviderConfigEnvVars, then `init` + `plan` with ONLY those variables and
// PATH in the environment -- no AWS_*, an empty HOME, no ~/.aws. `tofu validate` never configures
// a provider, so a module that configures a provider it does not use on the default path (and
// that provider demands a credential the connection never supplies) passes validate and every
// live lane whose machine happens to hold that credential, and fails only for a customer whose
// runner does not. Only a plan run like this one catches that class.
//
// Two cases:
//   - inline: the committed e2e manifest (inline content). Nothing but the Cloudflare token may be
//     needed to plan it.
//   - r2 bundle: the connection carries an R2 key pair and an endpoint override pointing at a
//     local fake S3 server that serves the bundle as application/javascript (a type the storage
//     provider's plain `body` attribute leaves empty). The plan must sign with exactly the
//     connection's key, and the bundle's bytes must land in the version's planned main module.
//
// The providers are downloaded from the registry on a cold plugin cache (pass TF_PLUGIN_CACHE_DIR
// to reuse one), so this runs only when asked: PLANTON_TF_PLAN_GUARDS=1 with `tofu` on PATH.
// `terraform` is exercised too when it is on PATH -- the module serves both engines. The guard
// reads the catalog source tree, which the Bazel sandbox does not carry.

const planGuardsEnv = "PLANTON_TF_PLAN_GUARDS"

const (
	isolatedPlanToken     = "cf-isolated-plan-token-0123456789abcdef"
	isolatedPlanAccountID = "0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d"
	isolatedPlanAccessKey = "r2-isolated-plan-access-key"
	isolatedPlanSecretKey = "r2-isolated-plan-secret-access-key-0123456789"
	isolatedPlanBucket    = "worker-builds"
	isolatedPlanKey       = "api/index.js"
	isolatedPlanBundle    = "export default { async fetch() { return new Response(\"from-r2-bundle\"); } };\n"
)

func TestCloudflareWorkerPlansWithOnlyItsConnection_Inline(t *testing.T) {
	root, binaries := isolatedPlanPreconditions(t)
	manifestObject, err := manifest.LoadManifest(filepath.Join(root,
		"catalog", "cloudflare", "cloudflareworker", "e2e", "manifest.yaml"))
	if err != nil {
		t.Fatalf("load the Worker's e2e manifest: %v", err)
	}

	for _, binary := range binaries {
		t.Run(binary, func(t *testing.T) {
			workDir := isolatedWorkerModule(t, root)
			providerConfig := writeCloudflareProviderConfig(t, "")
			cloudflare := newFakeCloudflare(t, nil)
			out, err := isolatedPlan(t, binary, workDir, manifestObject, providerConfig, cloudflare.env())
			if err != nil {
				t.Fatalf("an inline-content Worker must plan with nothing but its Cloudflare connection:\n%s", out)
			}
		})
	}
}

func TestCloudflareWorkerPlansWithOnlyItsConnection_R2Bundle(t *testing.T) {
	root, binaries := isolatedPlanPreconditions(t)

	for _, binary := range binaries {
		t.Run(binary, func(t *testing.T) {
			s3 := newFakeR2(t)
			workDir := isolatedWorkerModule(t, root)
			providerConfig := writeCloudflareProviderConfig(t, fmt.Sprintf(`r2:
  accessKeyId: %s
  secretAccessKey: %s
  endpoint: %s
`, isolatedPlanAccessKey, isolatedPlanSecretKey, s3.URL))

			cloudflare := newFakeCloudflare(t, nil)
			out, err := isolatedPlan(t, binary, workDir, bundleWorker(), providerConfig, cloudflare.env(), "-out=tfplan")
			if err != nil {
				t.Fatalf("an R2-bundle Worker must plan with the connection's R2 pair alone:\n%s", out)
			}

			if !s3.servedObjectTo(isolatedPlanAccessKey) {
				t.Errorf("the bundle was never read with the connection's R2 access key; requests seen: %v", s3.seen())
			}
			if got := plannedScriptContent(t, binary, workDir); got != isolatedPlanBundle {
				t.Errorf("planned main module = %q, want the bundle's bytes %q", got, isolatedPlanBundle)
			}
		})
	}
}

// A Worker already named spec.worker_name in the account is adopted: the plan
// imports it as cloudflare_worker.main by <account_id>/<worker_id>, read from
// the account's list of Workers, instead of creating a second one (which
// Cloudflare refuses with 409, "A Worker with the name ... already exists").
func TestCloudflareWorkerAdoptsAnExistingWorkerOfItsName(t *testing.T) {
	root, binaries := isolatedPlanPreconditions(t)
	manifestObject, err := manifest.LoadManifest(filepath.Join(root,
		"catalog", "cloudflare", "cloudflareworker", "e2e", "manifest.yaml"))
	if err != nil {
		t.Fatalf("load the Worker's e2e manifest: %v", err)
	}
	const existingID = "e3c4d5f6a7b84c9d8e7f6a5b4c3d2e1f"

	for _, binary := range binaries {
		t.Run(binary, func(t *testing.T) {
			workDir := isolatedWorkerModule(t, root)
			providerConfig := writeCloudflareProviderConfig(t, "")
			cloudflare := newFakeCloudflare(t, map[string]string{"test-worker": existingID, "another-worker": "aaaa"})
			out, err := isolatedPlan(t, binary, workDir, manifestObject, providerConfig, cloudflare.env(), "-out=tfplan")
			if err != nil {
				t.Fatalf("a Worker that already exists must plan its adoption:\n%s", out)
			}
			changes := plannedChanges(t, binary, workDir)
			worker, ok := changes["cloudflare_worker.main"]
			if !ok {
				t.Fatal("the plan carries no cloudflare_worker.main")
			}
			if want := isolatedPlanAccountID + "/" + existingID; worker.Importing.ID != want {
				t.Errorf("cloudflare_worker.main imports %q, want %q (actions %v)", worker.Importing.ID, want, worker.Actions)
			}
			for _, action := range worker.Actions {
				if action == "create" || action == "delete" {
					t.Errorf("an adopted Worker must never be created or deleted, planned %v", worker.Actions)
				}
			}
		})
	}
}

// plannedChange is one resource change of a saved plan, as show -json writes it.
type plannedChange struct {
	Actions   []string
	Importing struct {
		ID string `json:"id"`
	}
}

// plannedChanges reads every resource change of the saved plan, by address.
func plannedChanges(t *testing.T, binary, workDir string) map[string]plannedChange {
	t.Helper()
	cmd := exec.Command(binary, "show", "-json", "tfplan")
	cmd.Dir = workDir
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + t.TempDir()}
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s show -json: %v", binary, err)
	}
	var plan struct {
		ResourceChanges []struct {
			Address string `json:"address"`
			Change  struct {
				Actions   []string `json:"actions"`
				Importing *struct {
					ID string `json:"id"`
				} `json:"importing"`
			} `json:"change"`
		} `json:"resource_changes"`
	}
	if err := json.Unmarshal(out, &plan); err != nil {
		t.Fatalf("parse plan json: %v", err)
	}
	changes := map[string]plannedChange{}
	for _, rc := range plan.ResourceChanges {
		change := plannedChange{Actions: rc.Change.Actions}
		if rc.Change.Importing != nil {
			change.Importing.ID = rc.Change.Importing.ID
		}
		changes[rc.Address] = change
	}
	return changes
}

// fakeCloudflare stands in for Cloudflare's API where the plan reads it: the
// account's list of Workers, and each listed Worker by id (an import reads
// it). The provider reaches it through CLOUDFLARE_BASE_URL.
type fakeCloudflare struct {
	*httptest.Server
}

func newFakeCloudflare(t *testing.T, workers map[string]string) *fakeCloudflare {
	t.Helper()
	worker := func(name, id string) map[string]any {
		return map[string]any{
			"id": id, "name": name, "logpush": false, "tags": []string{}, "tail_consumers": []any{},
			"created_on": "2026-12-26T00:00:00Z", "updated_on": "2026-12-26T00:00:00Z", "deployed_on": "2026-12-26T00:00:00Z",
			"observability": map[string]any{"enabled": false},
			"subdomain":     map[string]any{"enabled": false, "previews_enabled": false},
		}
	}
	listPath := "/client/v4/accounts/" + isolatedPlanAccountID + "/workers/workers"
	f := &fakeCloudflare{}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		envelope := map[string]any{"success": true, "errors": []any{}, "messages": []any{}}
		switch {
		case r.URL.Path == listPath:
			list := []any{}
			for name, id := range workers {
				list = append(list, worker(name, id))
			}
			envelope["result"] = list
			envelope["result_info"] = map[string]any{"page": 1, "per_page": 100, "count": len(list), "total_count": len(list)}
		case strings.HasPrefix(r.URL.Path, listPath+"/"):
			id := strings.TrimPrefix(r.URL.Path, listPath+"/")
			found := false
			for name, wid := range workers {
				if wid == id {
					envelope["result"], found = worker(name, id), true
				}
			}
			if !found {
				http.Error(w, `{"success":false,"errors":[{"code":10007,"message":"not found"}]}`, http.StatusNotFound)
				return
			}
		default:
			http.Error(w, `{"success":false,"errors":[{"code":7003,"message":"unexpected path `+r.URL.Path+`"}]}`, http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(envelope)
	}))
	t.Cleanup(f.Close)
	return f
}

// env points the Cloudflare provider at the fake.
func (f *fakeCloudflare) env() []string {
	return []string{"CLOUDFLARE_BASE_URL=" + f.URL + "/client/v4"}
}

// isolatedPlanPreconditions gates the guard and returns the repo root and the engines to run.
func isolatedPlanPreconditions(t *testing.T) (string, []string) {
	t.Helper()
	if os.Getenv(planGuardsEnv) != "1" {
		t.Skipf("set %s=1 (with tofu on PATH and registry egress) to run the credential-isolated plan guards", planGuardsEnv)
	}
	if os.Getenv("TEST_SRCDIR") != "" {
		t.Skip("the guard reads the catalog source tree; skipped in the bazel sandbox")
	}
	if _, err := exec.LookPath("tofu"); err != nil {
		t.Fatal("tofu is not on PATH")
	}
	binaries := []string{"tofu"}
	if _, err := exec.LookPath("terraform"); err == nil {
		binaries = append(binaries, "terraform")
	}
	return isolatedPlanRepoRoot(t), binaries
}

// isolatedWorkerModule copies the module into a disposable directory: init writes into it.
func isolatedWorkerModule(t *testing.T, root string) string {
	t.Helper()
	workDir := t.TempDir()
	src := filepath.Join(root, "catalog", "cloudflare", "cloudflareworker", "iac", "tf")
	// The module's own files only: a local init's leftovers (.terraform, plans,
	// tfvars) stay behind, and the committed provider lock comes along, so the plan
	// runs the provider releases every deploy of the module runs.
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatalf("read the Worker module: %v", err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if !entry.Type().IsRegular() || (filepath.Ext(name) != ".tf" && name != ".terraform.lock.hcl") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(src, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if err := os.WriteFile(filepath.Join(workDir, name), data, 0o644); err != nil {
			t.Fatalf("copy %s: %v", name, err)
		}
	}
	return workDir
}

// writeCloudflareProviderConfig writes the provider config a Cloudflare connection resolves to:
// the API token, plus the given extra YAML (the R2 block).
func writeCloudflareProviderConfig(t *testing.T, extra string) *iacinputproviderconfig.ProviderConfig {
	t.Helper()
	path := filepath.Join(t.TempDir(), "cloudflare-provider-config.yaml")
	content := fmt.Sprintf("authScheme: api_token\napiToken: %s\n%s", isolatedPlanToken, extra)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write provider config: %v", err)
	}
	return &iacinputproviderconfig.ProviderConfig{
		Path:     path,
		Provider: catalogkind.CatalogProvider_cloudflare,
	}
}

// isolatedPlan renders the tfvars, derives the provider environment exactly as a deploy does,
// and runs init + plan with that environment and nothing else of the machine's.
func isolatedPlan(t *testing.T, binary, workDir string, manifestObject proto.Message,
	providerConfig *iacinputproviderconfig.ProviderConfig, extraEnv []string, planArgs ...string) (string, error) {
	t.Helper()
	if err := generators.WriteVarFile(manifestObject, filepath.Join(workDir, "terraform.tfvars")); err != nil {
		t.Fatalf("render tfvars: %v", err)
	}
	iacInputYaml, err := iacinput.BuildIacInputYaml(manifestObject, providerConfig)
	if err != nil {
		t.Fatalf("build IaC input: %v", err)
	}
	providerEnv, err := GetProviderConfigEnvVars(iacInputYaml, workDir, "")
	if err != nil {
		t.Fatalf("derive provider env: %v", err)
	}

	env := append([]string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + t.TempDir(),
		"TF_IN_AUTOMATION=1",
	}, providerEnv...)
	env = append(env, extraEnv...)
	if cache := os.Getenv("TF_PLUGIN_CACHE_DIR"); cache != "" {
		env = append(env, "TF_PLUGIN_CACHE_DIR="+cache)
	}
	for _, kv := range env {
		if strings.HasPrefix(kv, "AWS_") {
			t.Fatalf("the isolated environment must hold no AWS_* variable, found %s", strings.SplitN(kv, "=", 2)[0])
		}
	}

	var combined strings.Builder
	for _, args := range [][]string{
		{"init", "-input=false", "-no-color"},
		append([]string{"plan", "-input=false", "-no-color", "-refresh=false"}, planArgs...),
	} {
		cmd := exec.Command(binary, args...)
		cmd.Dir = workDir
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		fmt.Fprintf(&combined, "$ %s %s\n%s\n", binary, strings.Join(args, " "), out)
		if err != nil {
			return combined.String(), err
		}
	}
	return combined.String(), nil
}

// plannedScriptContent reads the planned main module of the Worker's version from the saved
// plan: the bytes of the module named index.js, decoded from the base64 the version carries.
func plannedScriptContent(t *testing.T, binary, workDir string) string {
	t.Helper()
	cmd := exec.Command(binary, "show", "-json", "tfplan")
	cmd.Dir = workDir
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + t.TempDir()}
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s show -json: %v", binary, err)
	}
	var plan struct {
		ResourceChanges []struct {
			Address string `json:"address"`
			Change  struct {
				After map[string]any `json:"after"`
			} `json:"change"`
		} `json:"resource_changes"`
	}
	if err := json.Unmarshal(out, &plan); err != nil {
		t.Fatalf("parse plan json: %v", err)
	}
	for _, rc := range plan.ResourceChanges {
		if rc.Address != "cloudflare_worker_version.main" {
			continue
		}
		modules, _ := rc.Change.After["modules"].([]any)
		for _, m := range modules {
			module, _ := m.(map[string]any)
			if module["name"] != "index.js" {
				continue
			}
			encoded, _ := module["content_base64"].(string)
			decoded, err := base64.StdEncoding.DecodeString(encoded)
			if err != nil {
				t.Fatalf("the main module's content is not base64: %v", err)
			}
			return string(decoded)
		}
		t.Fatalf("the planned version carries no index.js module: %v", modules)
	}
	t.Fatal("the plan carries no cloudflare_worker_version.main")
	return ""
}

// bundleWorker is the smallest Worker whose code is an R2 bundle.
func bundleWorker() *cloudflareworkerv1alpha1.CloudflareWorker {
	return &cloudflareworkerv1alpha1.CloudflareWorker{
		ApiVersion: "cloudflare.planton.dev/v1alpha1",
		Kind:       "CloudflareWorker",
		Metadata:   &shared.CatalogObjectMetadata{Name: "bundled-api"},
		Spec: &cloudflareworkerv1alpha1.CloudflareWorkerSpec{
			AccountId:         isolatedPlanAccountID,
			WorkerName:        "bundled-api",
			CompatibilityDate: "2025-01-15",
			Source: &cloudflareworkerv1alpha1.CloudflareWorkerSpec_R2Bundle{
				R2Bundle: &cloudflareworkerv1alpha1.CloudflareWorkerScriptBundle{
					Bucket: &foreignkeyv1.StringValueOrRef{
						LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: isolatedPlanBucket},
					},
					Path: isolatedPlanKey,
				},
			},
		},
	}
}

// fakeR2 is a path-style S3 endpoint holding one object, served the way R2 serves a bundle an
// upload tool typed as application/javascript. It records which access key signed each request.
type fakeR2 struct {
	*httptest.Server
	mu       sync.Mutex
	requests []string
}

func newFakeR2(t *testing.T) *fakeR2 {
	t.Helper()
	f := &fakeR2{}
	objectPath := "/" + isolatedPlanBucket + "/" + isolatedPlanKey
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		accessKey := signingAccessKey(r.Header.Get("Authorization"))
		f.mu.Lock()
		f.requests = append(f.requests, fmt.Sprintf("%s %s?%s key=%s", r.Method, r.URL.Path, r.URL.RawQuery, accessKey))
		f.mu.Unlock()

		if r.URL.Path != objectPath {
			http.Error(w, "NoSuchKey", http.StatusNotFound)
			return
		}
		if _, ok := r.URL.Query()["tagging"]; ok {
			w.Header().Set("Content-Type", "application/xml")
			_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><Tagging><TagSet></TagSet></Tagging>`))
			return
		}
		w.Header().Set("Content-Type", "application/javascript")
		w.Header().Set("Content-Length", fmt.Sprint(len(isolatedPlanBundle)))
		w.Header().Set("ETag", `"0123456789abcdef0123456789abcdef"`)
		w.Header().Set("Last-Modified", "Mon, 02 Jan 2006 15:04:05 GMT")
		if r.Method == http.MethodHead {
			return
		}
		_, _ = w.Write([]byte(isolatedPlanBundle))
	}))
	t.Cleanup(f.Close)
	return f
}

// servedObjectTo reports whether the object body was served to a request signed with accessKey.
func (f *fakeR2) servedObjectTo(accessKey string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	want := "GET /" + isolatedPlanBucket + "/" + isolatedPlanKey + "?"
	for _, r := range f.requests {
		if strings.HasPrefix(r, want) && strings.HasSuffix(r, " key="+accessKey) {
			return true
		}
	}
	return false
}

func (f *fakeR2) seen() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.requests...)
}

// signingAccessKey extracts the access key ID from a SigV4 Authorization header
// ("AWS4-HMAC-SHA256 Credential=<key>/<date>/<region>/s3/aws4_request, ...").
func signingAccessKey(authorization string) string {
	_, rest, ok := strings.Cut(authorization, "Credential=")
	if !ok {
		return ""
	}
	key, _, _ := strings.Cut(rest, "/")
	return key
}

// isolatedPlanRepoRoot walks up from this test file to the directory holding go.mod.
func isolatedPlanRepoRoot(t *testing.T) string {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	dir := filepath.Dir(thisFile)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("could not locate the repo root (go.mod)")
		}
		dir = parent
	}
}
