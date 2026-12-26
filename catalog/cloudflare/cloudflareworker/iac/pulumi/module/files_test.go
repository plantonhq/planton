package module

import (
	"encoding/base64"
	"fmt"
	"strings"
	"sync"
	"testing"

	cloudflareprovider "github.com/plantonhq/planton/catalog/cloudflare"
	cloudflareworkerv1alpha1 "github.com/plantonhq/planton/catalog/cloudflare/cloudflareworker/v1alpha1"
	"github.com/plantonhq/planton/shared"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
	"github.com/pulumi/pulumi/sdk/v3/go/common/resource"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"google.golang.org/protobuf/proto"
)

// The program's version modules (the script, spec.files and the assets'
// _headers and _redirects rules), its Worker settings and its declared
// deployment, run against mocks. It pins what the tofu module does for the
// other engine: an inline module's base64 is passed through as written, an R2
// module is read as raw bytes and handed on still base64-encoded (so a Wasm
// module's bytes are never decoded to text), the R2 reader signs with the
// connection's pair even when the script itself is inline, an empty R2 module
// stops the program by name, empty lists are never sent, and "current" in the
// deployment is the uploaded version.

// wasmBytes is the smallest valid WebAssembly module: magic and version. Its
// NUL and high bytes are what a decode-to-text round trip would corrupt.
var wasmBytes = []byte{0x00, 0x61, 0x73, 0x6d, 0x01, 0x00, 0x00, 0x00}

const (
	inlineScript    = "import { answer } from './lib.js'; export default { fetch() { return new Response(String(answer)); } };"
	testFilesBucket = "worker-builds"
	testWasmKey     = "api/add.wasm"
	testModuleKey   = "api/lib.js"
	testModuleBody  = "export const answer = 42;\n"
)

// filesMocks serves R2 objects by key and records what the program registered.
type filesMocks struct {
	objects map[string][]byte

	mu                 sync.Mutex
	reads              []resource.PropertyMap
	r2ProviderInputs   resource.PropertyMap
	workerInput        resource.PropertyMap
	versionInput       resource.PropertyMap
	deploymentInput    resource.PropertyMap
	deploymentOptions  pulumi.MockResourceArgs
	workerOptions      pulumi.MockResourceArgs
	customDomainInputs []resource.PropertyMap

	// existingWorkers are the account's Workers the list read returns, by
	// name to id.
	existingWorkers map[string]string
	listedAccount   string
}

func (m *filesMocks) NewResource(args pulumi.MockResourceArgs) (string, resource.PropertyMap, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	switch args.TypeToken {
	case "pulumi:providers:aws":
		m.r2ProviderInputs = args.Inputs.Copy()
	case "cloudflare:index/worker:Worker":
		m.workerInput = args.Inputs.Copy()
		m.workerOptions = args
	case "pulumi:index:Stash":
		// The stash's output is the input it was first given.
		state := args.Inputs.Copy()
		state["output"] = args.Inputs["input"]
		return args.Name + "-id", state, nil
	case "cloudflare:index/workerVersion:WorkerVersion":
		m.versionInput = args.Inputs.Copy()
		return args.Name + "-id", args.Inputs.Copy(), nil
	case "cloudflare:index/workersDeployment:WorkersDeployment":
		m.deploymentInput = args.Inputs.Copy()
		m.deploymentOptions = args
	case "cloudflare:index/workersCustomDomain:WorkersCustomDomain":
		m.customDomainInputs = append(m.customDomainInputs, args.Inputs.Copy())
	}
	return args.Name + "-id", args.Inputs.Copy(), nil
}

func (m *filesMocks) Call(args pulumi.MockCallArgs) (resource.PropertyMap, error) {
	if args.Token == "cloudflare:index/getWorkers:getWorkers" {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.listedAccount = args.Args["accountId"].StringValue()
		var results []resource.PropertyValue
		for name, id := range m.existingWorkers {
			results = append(results, resource.NewObjectProperty(resource.PropertyMap{
				"id":   resource.NewStringProperty(id),
				"name": resource.NewStringProperty(name),
			}))
		}
		out := args.Args.Copy()
		out["results"] = resource.NewArrayProperty(results)
		return out, nil
	}
	if args.Token != "aws:s3/getObject:getObject" {
		return args.Args, nil
	}
	m.mu.Lock()
	m.reads = append(m.reads, args.Args.Copy())
	m.mu.Unlock()
	result := args.Args.Copy()
	key := args.Args["key"].StringValue()
	result["bodyBase64"] = resource.NewStringProperty(base64.StdEncoding.EncodeToString(m.objects[key]))
	result["body"] = resource.NewStringProperty("")
	return result, nil
}

func r2Part(contentType, key string) *cloudflareworkerv1alpha1.CloudflareWorkerFile {
	return &cloudflareworkerv1alpha1.CloudflareWorkerFile{
		ContentType: contentType,
		Source: &cloudflareworkerv1alpha1.CloudflareWorkerFile_R2{R2: &cloudflareworkerv1alpha1.CloudflareWorkerScriptBundle{
			Bucket: &foreignkeyv1.StringValueOrRef{LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: testFilesBucket}},
			Path:   key,
		}},
	}
}

func inlineWorkerInput(mutate func(*cloudflareworkerv1alpha1.CloudflareWorkerSpec)) *cloudflareworkerv1alpha1.CloudflareWorkerIacInput {
	spec := &cloudflareworkerv1alpha1.CloudflareWorkerSpec{
		AccountId:  testAccountID,
		WorkerName: "parts",
		Source:     &cloudflareworkerv1alpha1.CloudflareWorkerSpec_Content{Content: inlineScript},
	}
	mutate(spec)
	return &cloudflareworkerv1alpha1.CloudflareWorkerIacInput{
		Target: &cloudflareworkerv1alpha1.CloudflareWorker{
			Metadata: &shared.CatalogObjectMetadata{Name: "parts"},
			Spec:     spec,
		},
		ProviderConfig: &cloudflareprovider.CloudflareProviderConfig{
			AuthScheme: cloudflareprovider.CloudflareAuthScheme_api_token,
			ApiToken:   "cf-test-token-0123456789abcdef",
			R2: &cloudflareprovider.CloudflareCredentialsR2Spec{
				AccessKeyId:     testR2AccessKey,
				SecretAccessKey: testR2SecretKey,
			},
		},
	}
}

func runWith(t *testing.T, mocks *filesMocks, input *cloudflareworkerv1alpha1.CloudflareWorkerIacInput) error {
	t.Helper()
	return pulumi.RunErr(func(ctx *pulumi.Context) error {
		return Resources(ctx, input)
	}, pulumi.WithMocks("cloudflare-worker", "test", mocks))
}

func objectInput(t *testing.T, props resource.PropertyMap, key resource.PropertyKey) resource.PropertyMap {
	t.Helper()
	v, ok := props[key]
	if !ok || !v.IsObject() {
		t.Fatalf("input %q is not an object: %v", key, props)
	}
	return v.ObjectValue()
}

// modulesByName indexes the version's modules by name.
func modulesByName(t *testing.T, version resource.PropertyMap) map[string]resource.PropertyMap {
	t.Helper()
	v, ok := version["modules"]
	if !ok || !v.IsArray() {
		t.Fatalf("the version carries no modules: %v", version)
	}
	out := map[string]resource.PropertyMap{}
	for _, m := range v.ArrayValue() {
		out[stringInput(t, m.ObjectValue(), "name")] = m.ObjectValue()
	}
	return out
}

func TestResources_Files_PassBytesThroughAsBase64FromR2AndInline(t *testing.T) {
	inlineText := base64.StdEncoding.EncodeToString([]byte("hello"))
	mocks := &filesMocks{objects: map[string][]byte{testWasmKey: wasmBytes, testModuleKey: []byte(testModuleBody)}}
	input := inlineWorkerInput(func(spec *cloudflareworkerv1alpha1.CloudflareWorkerSpec) {
		spec.Files = map[string]*cloudflareworkerv1alpha1.CloudflareWorkerFile{
			"add.wasm": r2Part("application/wasm", testWasmKey),
			"lib.js":   r2Part("application/javascript+module", testModuleKey),
			"greeting.txt": {ContentType: "text/plain", Source: &cloudflareworkerv1alpha1.CloudflareWorkerFile_ContentBase64{
				ContentBase64: inlineText,
			}},
		}
	})
	if err := runWith(t, mocks, input); err != nil {
		t.Fatalf("the program must run to completion: %v", err)
	}

	mocks.mu.Lock()
	defer mocks.mu.Unlock()

	if mocks.r2ProviderInputs == nil {
		t.Fatal("an R2 part must set up the R2 reader even when the script is inline")
	}
	if got := stringInput(t, mocks.r2ProviderInputs, "accessKey"); got != testR2AccessKey {
		t.Errorf("R2 provider access key = %q, want the connection's %q", got, testR2AccessKey)
	}
	if len(mocks.reads) != 2 {
		t.Fatalf("want one R2 read per R2 part (2), got %d", len(mocks.reads))
	}
	for _, read := range mocks.reads {
		if got := stringInput(t, read, "downloadBody"); got != "true" {
			t.Errorf("an R2 part read must request the raw bytes (downloadBody=true), got %q", got)
		}
	}

	modules := modulesByName(t, mocks.versionInput)
	want := map[string]struct{ contentType, contentBase64 string }{
		"index.js":     {"application/javascript+module", base64.StdEncoding.EncodeToString([]byte(inlineScript))},
		"add.wasm":     {"application/wasm", base64.StdEncoding.EncodeToString(wasmBytes)},
		"lib.js":       {"application/javascript+module", base64.StdEncoding.EncodeToString([]byte(testModuleBody))},
		"greeting.txt": {"text/plain", inlineText},
	}
	if len(modules) != len(want) {
		t.Fatalf("modules = %v, want the script and the %d extra modules", modules, len(want)-1)
	}
	for name, w := range want {
		part, ok := modules[name]
		if !ok {
			t.Fatalf("no module named %s in %v", name, modules)
		}
		if got := stringInput(t, part, "contentType"); got != w.contentType {
			t.Errorf("%s content type = %q, want %q", name, got, w.contentType)
		}
		if got := stringInput(t, part, "contentBase64"); got != w.contentBase64 {
			t.Errorf("%s content = %q, want the exact bytes base64-encoded %q", name, got, w.contentBase64)
		}
	}
}

func TestResources_Files_InlineOnlyNeedsNoR2Reader(t *testing.T) {
	mocks := &filesMocks{}
	input := inlineWorkerInput(func(spec *cloudflareworkerv1alpha1.CloudflareWorkerSpec) {
		spec.Files = map[string]*cloudflareworkerv1alpha1.CloudflareWorkerFile{
			"lib.js": {ContentType: "application/javascript+module", Source: &cloudflareworkerv1alpha1.CloudflareWorkerFile_ContentBase64{
				ContentBase64: base64.StdEncoding.EncodeToString([]byte(testModuleBody)),
			}},
		}
	})
	if err := runWith(t, mocks, input); err != nil {
		t.Fatalf("the program must run to completion: %v", err)
	}
	mocks.mu.Lock()
	defer mocks.mu.Unlock()
	if mocks.r2ProviderInputs != nil || len(mocks.reads) != 0 {
		t.Error("a Worker whose parts are all inline must read nothing from R2")
	}
}

func TestResources_Files_EmptyR2PartStopsTheProgramByName(t *testing.T) {
	mocks := &filesMocks{objects: map[string][]byte{}}
	input := inlineWorkerInput(func(spec *cloudflareworkerv1alpha1.CloudflareWorkerSpec) {
		spec.Files = map[string]*cloudflareworkerv1alpha1.CloudflareWorkerFile{"add.wasm": r2Part("application/wasm", testWasmKey)}
	})
	err := runWith(t, mocks, input)
	if err == nil {
		t.Fatal("an empty R2 module must stop the program, never upload an empty module")
	}
	want := `"add.wasm", r2://` + testFilesBucket + "/" + testWasmKey + ", is empty"
	if !strings.Contains(err.Error(), want) {
		t.Errorf("error must name the part and the empty object (%q), got: %v", want, err)
	}
}

// persist is sent only when the manifest sets it, so an explicit false reaches
// Cloudflare and an unset one keeps Cloudflare's default; redact_query_string,
// which the provider resets when left out, is always sent with the block.
func TestResources_Observability_PersistFalseIsSentAndUnsetIsLeftOut(t *testing.T) {
	mocks := &filesMocks{}
	input := inlineWorkerInput(func(spec *cloudflareworkerv1alpha1.CloudflareWorkerSpec) {
		spec.Observability = &cloudflareworkerv1alpha1.CloudflareWorkerObservability{
			Enabled: true,
			Logs:    &cloudflareworkerv1alpha1.CloudflareWorkerObservabilityLogs{Enabled: true, InvocationLogs: true, Persist: proto.Bool(false)},
			Traces:  &cloudflareworkerv1alpha1.CloudflareWorkerObservabilityTraces{Enabled: true},
			Agents:  &cloudflareworkerv1alpha1.CloudflareWorkerObservabilityAgents{Enabled: true, Persist: proto.Bool(false)},
			Issues:  &cloudflareworkerv1alpha1.CloudflareWorkerObservabilityIssues{Enabled: proto.Bool(false)},
		}
	})
	if err := runWith(t, mocks, input); err != nil {
		t.Fatalf("the program must run to completion: %v", err)
	}
	mocks.mu.Lock()
	defer mocks.mu.Unlock()

	if _, ok := mocks.versionInput["observability"]; ok {
		t.Error("observability is a setting of the Worker, never of a version")
	}
	obs := objectInput(t, mocks.workerInput, "observability")
	for _, path := range []string{"logs", "agents"} {
		v, ok := objectInput(t, obs, resource.PropertyKey(path))["persist"]
		if !ok || !v.IsBool() || v.BoolValue() {
			t.Errorf("%s.persist = %v, want an explicit false", path, v)
		}
	}
	if _, ok := objectInput(t, obs, "traces")["persist"]; ok {
		t.Error("an unset traces.persist must be left out, keeping Cloudflare's default")
	}
	if v, ok := objectInput(t, obs, "issues")["enabled"]; !ok || !v.IsBool() || v.BoolValue() {
		t.Errorf("issues.enabled = %v, want an explicit false", v)
	}
	if v, ok := obs["redactQueryString"]; !ok || !v.IsBool() || v.BoolValue() {
		t.Errorf("redactQueryString = %v, want false sent with the block", v)
	}
}

// A custom domain's toggles are sent as written when set, and left to
// Cloudflare's defaults when unset.
func TestResources_CustomDomain_TogglesSentOnlyWhenSet(t *testing.T) {
	mocks := &filesMocks{}
	input := inlineWorkerInput(func(spec *cloudflareworkerv1alpha1.CloudflareWorkerSpec) {
		spec.CustomDomains = []*cloudflareworkerv1alpha1.CloudflareWorkerCustomDomain{
			{Hostname: "previews.example.com", Enabled: proto.Bool(false), PreviewsEnabled: proto.Bool(true)},
			{Hostname: "app.example.com"},
		}
	})
	if err := runWith(t, mocks, input); err != nil {
		t.Fatalf("the program must run to completion: %v", err)
	}
	mocks.mu.Lock()
	defer mocks.mu.Unlock()
	if len(mocks.customDomainInputs) != 2 {
		t.Fatalf("want two custom domains, got %d", len(mocks.customDomainInputs))
	}
	for _, cd := range mocks.customDomainInputs {
		enabled, hasEnabled := cd["enabled"]
		previews, hasPreviews := cd["previewsEnabled"]
		switch stringInput(t, cd, "hostname") {
		case "previews.example.com":
			if !hasEnabled || enabled.BoolValue() || !hasPreviews || !previews.BoolValue() {
				t.Errorf("previews.example.com: enabled=%v previewsEnabled=%v, want false and true", enabled, previews)
			}
		case "app.example.com":
			if hasEnabled || hasPreviews {
				t.Errorf("app.example.com: unset toggles must be left out, got enabled=%v previewsEnabled=%v", enabled, previews)
			}
		}
	}
}

func deploymentVersions(t *testing.T, deployment resource.PropertyMap) [][2]string {
	t.Helper()
	v, ok := deployment["versions"]
	if !ok || !v.IsArray() {
		t.Fatalf("the deployment carries no versions: %v", deployment)
	}
	var out [][2]string
	for _, e := range v.ArrayValue() {
		entry := e.ObjectValue()
		out = append(out, [2]string{stringInput(t, entry, "versionId"), fmt.Sprint(entry["percentage"].NumberValue())})
	}
	return out
}

// Unset, the deployment serves the uploaded version at 100% with Cloudflare's
// one strategy, and the version is never deployed by its own upload.
func TestResources_Deployment_UnsetServesTheUploadedVersionAtFull(t *testing.T) {
	mocks := &filesMocks{}
	if err := runWith(t, mocks, inlineWorkerInput(func(*cloudflareworkerv1alpha1.CloudflareWorkerSpec) {})); err != nil {
		t.Fatalf("the program must run to completion: %v", err)
	}
	mocks.mu.Lock()
	defer mocks.mu.Unlock()
	if _, ok := mocks.versionInput["deploy"]; ok {
		t.Error("the version must never set deploy: the deployment decides what serves")
	}
	got := deploymentVersions(t, mocks.deploymentInput)
	if len(got) != 1 || got[0][0] != "worker-version-id" || got[0][1] != "100" {
		t.Errorf("deployment versions = %v, want the uploaded version at 100", got)
	}
	if got := stringInput(t, mocks.deploymentInput, "strategy"); got != "percentage" {
		t.Errorf("strategy = %q, want percentage", got)
	}
	if got := stringInput(t, mocks.deploymentInput, "scriptName"); got != "parts" {
		t.Errorf("the deployment's script = %q, want the Worker's name", got)
	}
}

// A canary keeps the serving version and sends a share to the uploaded one; a
// rollback names an earlier version alone. force, the deployment's message and
// its code update strategy reach the deployment, and force never replaces it
// on its own.
func TestResources_Deployment_CanaryAndRollback(t *testing.T) {
	const earlier = "91ebe1bd-09dd-4d1d-a855-b2db81a0eb3d"
	cases := map[string]struct {
		versions []*cloudflareworkerv1alpha1.CloudflareWorkerDeploymentVersion
		want     [][2]string
	}{
		"canary": {
			versions: []*cloudflareworkerv1alpha1.CloudflareWorkerDeploymentVersion{
				{Target: &cloudflareworkerv1alpha1.CloudflareWorkerDeploymentVersion_VersionId{VersionId: earlier}, Percentage: 90},
				{Target: &cloudflareworkerv1alpha1.CloudflareWorkerDeploymentVersion_Current{Current: true}, Percentage: 10},
			},
			want: [][2]string{{earlier, "90"}, {"worker-version-id", "10"}},
		},
		"rollback": {
			versions: []*cloudflareworkerv1alpha1.CloudflareWorkerDeploymentVersion{
				{Target: &cloudflareworkerv1alpha1.CloudflareWorkerDeploymentVersion_VersionId{VersionId: earlier}, Percentage: 100},
			},
			want: [][2]string{{earlier, "100"}},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			mocks := &filesMocks{}
			input := inlineWorkerInput(func(spec *cloudflareworkerv1alpha1.CloudflareWorkerSpec) {
				spec.Deployment = &cloudflareworkerv1alpha1.CloudflareWorkerDeployment{
					Versions:           c.versions,
					Annotations:        &cloudflareworkerv1alpha1.CloudflareWorkerDeploymentAnnotations{WorkersMessage: "canary for the new reader"},
					CodeUpdateStrategy: &cloudflareworkerv1alpha1.CloudflareWorkerCodeUpdateStrategy{Mode: "deferred", MaxDelay: proto.Float64(60)},
					Force:              proto.Bool(true),
				}
			})
			if err := runWith(t, mocks, input); err != nil {
				t.Fatalf("the program must run to completion: %v", err)
			}
			mocks.mu.Lock()
			defer mocks.mu.Unlock()
			got := deploymentVersions(t, mocks.deploymentInput)
			if len(got) != len(c.want) {
				t.Fatalf("deployment versions = %v, want %v", got, c.want)
			}
			for i := range got {
				if got[i] != c.want[i] {
					t.Errorf("deployment version %d = %v, want %v", i, got[i], c.want[i])
				}
			}
			if got := stringInput(t, objectInput(t, mocks.deploymentInput, "annotations"), "workersMessage"); got != "canary for the new reader" {
				t.Errorf("deployment message = %q", got)
			}
			if got := stringInput(t, objectInput(t, mocks.deploymentInput, "codeUpdateStrategy"), "mode"); got != "deferred" {
				t.Errorf("code update strategy mode = %q, want deferred", got)
			}
			if v, ok := mocks.deploymentInput["force"]; !ok || !v.BoolValue() {
				t.Errorf("deployment force = %v, want true", v)
			}
			if rpc := mocks.deploymentOptions.RegisterRPC; rpc == nil || !containsString(rpc.GetIgnoreChanges(), "force") || !containsString(rpc.GetIgnoreChanges(), "codeUpdateStrategy") {
				t.Errorf("the deployment must ignore changes to force, got %v", rpc)
			}
			if _, ok := mocks.versionInput["codeUpdateStrategy"]; ok {
				t.Error("the code update strategy belongs to the deployment, never the version")
			}
		})
	}
}

func containsString(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

// Empty lists never reach the version (an empty compatibility_flags would
// upload a new version on every run), and set ones do.
func TestResources_Version_EmptyListsAreLeftOut(t *testing.T) {
	mocks := &filesMocks{}
	if err := runWith(t, mocks, inlineWorkerInput(func(*cloudflareworkerv1alpha1.CloudflareWorkerSpec) {})); err != nil {
		t.Fatalf("the program must run to completion: %v", err)
	}
	mocks.mu.Lock()
	for _, key := range []resource.PropertyKey{"compatibilityFlags", "bindings", "containers", "packageDependencies", "exports"} {
		if _, ok := mocks.versionInput[key]; ok {
			t.Errorf("an empty %s must be left out of the version, got %v", key, mocks.versionInput[key])
		}
	}
	mocks.mu.Unlock()

	mocks = &filesMocks{}
	input := inlineWorkerInput(func(spec *cloudflareworkerv1alpha1.CloudflareWorkerSpec) {
		spec.CompatibilityFlags = []string{"nodejs_compat"}
		spec.Containers = []*cloudflareworkerv1alpha1.CloudflareWorkerContainer{{ClassName: "Sandbox"}}
	})
	if err := runWith(t, mocks, input); err != nil {
		t.Fatalf("the program must run to completion: %v", err)
	}
	mocks.mu.Lock()
	defer mocks.mu.Unlock()
	if v, ok := mocks.versionInput["compatibilityFlags"]; !ok || len(v.ArrayValue()) != 1 {
		t.Errorf("compatibilityFlags = %v, want [nodejs_compat]", v)
	}
	if v, ok := mocks.versionInput["containers"]; !ok || len(v.ArrayValue()) != 1 {
		t.Errorf("containers = %v, want one", v)
	}
}

// The assets' _headers and _redirects rules are uploaded as text/plain modules
// of those names; the version's assets config carries the rest.
func TestResources_Assets_HeadersAndRedirectsAreModules(t *testing.T) {
	mocks := &filesMocks{}
	input := inlineWorkerInput(func(spec *cloudflareworkerv1alpha1.CloudflareWorkerSpec) {
		spec.Assets = &cloudflareworkerv1alpha1.CloudflareWorkerAssets{
			Source: &cloudflareworkerv1alpha1.CloudflareWorkerAssets_Directory{Directory: "dist"},
			Config: &cloudflareworkerv1alpha1.CloudflareWorkerAssetsConfig{
				Headers:          "/*\n  X-Frame-Options: DENY",
				Redirects:        "/old /new 301",
				NotFoundHandling: "single-page-application",
			},
		}
	})
	if err := runWith(t, mocks, input); err != nil {
		t.Fatalf("the program must run to completion: %v", err)
	}
	mocks.mu.Lock()
	defer mocks.mu.Unlock()
	modules := modulesByName(t, mocks.versionInput)
	for name, text := range map[string]string{"_headers": "/*\n  X-Frame-Options: DENY", "_redirects": "/old /new 301"} {
		m, ok := modules[name]
		if !ok {
			t.Fatalf("no %s module in %v", name, modules)
		}
		if got := stringInput(t, m, "contentType"); got != "text/plain" {
			t.Errorf("%s content type = %q, want text/plain", name, got)
		}
		if got := stringInput(t, m, "contentBase64"); got != base64.StdEncoding.EncodeToString([]byte(text)) {
			t.Errorf("%s content = %q", name, got)
		}
	}
	config := objectInput(t, objectInput(t, mocks.versionInput, "assets"), "config")
	if _, ok := config["headers"]; ok {
		t.Error("headers must travel as a module, never in the assets config")
	}
	if got := stringInput(t, config, "notFoundHandling"); got != "single-page-application" {
		t.Errorf("notFoundHandling = %q", got)
	}
}

// The Worker carries the Worker-level settings: workers.dev always written,
// tags, tail consumers by name, force, and the settings new Previews start
// from. The version carries none of them.
func TestResources_Worker_CarriesTheWorkerSettings(t *testing.T) {
	mocks := &filesMocks{}
	input := inlineWorkerInput(func(spec *cloudflareworkerv1alpha1.CloudflareWorkerSpec) {
		spec.Tags = []string{"team:checkout"}
		spec.TailConsumers = []*cloudflareworkerv1alpha1.CloudflareWorkerTailConsumer{
			{Service: &foreignkeyv1.StringValueOrRef{LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: "log-sink"}}},
		}
		spec.Force = proto.Bool(true)
		spec.PreviewsBaseConfig = &cloudflareworkerv1alpha1.CloudflareWorkerPreviewsBaseConfig{
			Logpush: proto.Bool(false),
			Env:     map[string]*cloudflareworkerv1alpha1.CloudflareWorkerPreviewsBaseConfigEnv{"CACHE": {Type: "kv_namespace"}},
		}
	})
	if err := runWith(t, mocks, input); err != nil {
		t.Fatalf("the program must run to completion: %v", err)
	}
	mocks.mu.Lock()
	defer mocks.mu.Unlock()
	w := mocks.workerInput
	if got := stringInput(t, w, "name"); got != "parts" {
		t.Errorf("worker name = %q", got)
	}
	sub := objectInput(t, w, "subdomain")
	if v := sub["enabled"]; !v.IsBool() || v.BoolValue() {
		t.Errorf("workers.dev must be written off when unset, got %v", v)
	}
	if v := w["tags"]; len(v.ArrayValue()) != 1 {
		t.Errorf("tags = %v", v)
	}
	tc := w["tailConsumers"].ArrayValue()
	if len(tc) != 1 || stringInput(t, tc[0].ObjectValue(), "name") != "log-sink" {
		t.Errorf("tail consumers = %v, want log-sink by name", tc)
	}
	if v, ok := w["force"]; !ok || !v.BoolValue() {
		t.Errorf("worker force = %v, want true", v)
	}
	pbc := objectInput(t, w, "previewsBaseConfig")
	if v, ok := pbc["logpush"]; !ok || v.BoolValue() {
		t.Errorf("previews logpush = %v, want an explicit false", v)
	}
	if got := stringInput(t, objectInput(t, objectInput(t, pbc, "env"), "CACHE"), "type"); got != "kv_namespace" {
		t.Errorf("previews env CACHE type = %q", got)
	}
	for _, key := range []resource.PropertyKey{"tags", "tailConsumers", "force", "subdomain"} {
		if _, ok := mocks.versionInput[key]; ok {
			t.Errorf("%s is a setting of the Worker, never of a version", key)
		}
	}
}

// A Worker already named spec.worker_name in the account is adopted: the
// Worker resource imports it by <account_id>/<worker_id>. A Worker of another
// name is left alone, and an account with none creates the Worker. force is
// fixed at create on either path.
func TestResources_Worker_AdoptsAnExistingWorkerOfTheSameName(t *testing.T) {
	cases := map[string]struct {
		existing map[string]string
		want     string
	}{
		"same name":    {existing: map[string]string{"parts": "e3c4d5f6a7b84c9d8e7f6a5b4c3d2e1f", "other": "aaaa"}, want: testAccountID + "/e3c4d5f6a7b84c9d8e7f6a5b4c3d2e1f"},
		"another name": {existing: map[string]string{"other": "aaaa"}, want: ""},
		"none":         {existing: nil, want: ""},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			mocks := &filesMocks{existingWorkers: c.existing}
			if err := runWith(t, mocks, inlineWorkerInput(func(*cloudflareworkerv1alpha1.CloudflareWorkerSpec) {})); err != nil {
				t.Fatalf("the program must run to completion: %v", err)
			}
			mocks.mu.Lock()
			defer mocks.mu.Unlock()
			if mocks.listedAccount != testAccountID {
				t.Errorf("the Workers were listed in account %q, want %q", mocks.listedAccount, testAccountID)
			}
			rpc := mocks.workerOptions.RegisterRPC
			if rpc == nil {
				t.Fatal("the Worker was never registered")
			}
			if got := rpc.GetImportId(); got != c.want {
				t.Errorf("the Worker's import id = %q, want %q", got, c.want)
			}
			if !containsString(rpc.GetIgnoreChanges(), "force") {
				t.Errorf("the Worker must ignore later changes to force, got %v", rpc.GetIgnoreChanges())
			}
		})
	}
}
