package module

import (
	"encoding/base64"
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

// The program's extra multipart parts (spec.files), run against mocks. It pins
// what the tofu module does for the other engine: an inline part's base64 is
// passed through as written, an R2 part is read as raw bytes and handed on still
// base64-encoded (so a Wasm module's bytes are never decoded to text), the R2
// reader signs with the connection's pair even when the script itself is
// inline, and an empty R2 part stops the program by name.

// wasmBytes is the smallest valid WebAssembly module: magic and version. Its
// NUL and high bytes are what a decode-to-text round trip would corrupt.
var wasmBytes = []byte{0x00, 0x61, 0x73, 0x6d, 0x01, 0x00, 0x00, 0x00}

const (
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
	workerScriptInput  resource.PropertyMap
	customDomainInputs []resource.PropertyMap
}

func (m *filesMocks) NewResource(args pulumi.MockResourceArgs) (string, resource.PropertyMap, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	switch args.TypeToken {
	case "pulumi:providers:aws":
		m.r2ProviderInputs = args.Inputs.Copy()
	case "cloudflare:index/workersScript:WorkersScript":
		m.workerScriptInput = args.Inputs.Copy()
	case "cloudflare:index/workersCustomDomain:WorkersCustomDomain":
		m.customDomainInputs = append(m.customDomainInputs, args.Inputs.Copy())
	}
	return args.Name + "-id", args.Inputs.Copy(), nil
}

func (m *filesMocks) Call(args pulumi.MockCallArgs) (resource.PropertyMap, error) {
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
		Source:     &cloudflareworkerv1alpha1.CloudflareWorkerSpec_Content{Content: "import { answer } from './lib.js'; export default { fetch() { return new Response(String(answer)); } };"},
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

	files := objectInput(t, mocks.workerScriptInput, "files")
	want := map[string]struct{ contentType, contentBase64 string }{
		"add.wasm":     {"application/wasm", base64.StdEncoding.EncodeToString(wasmBytes)},
		"lib.js":       {"application/javascript+module", base64.StdEncoding.EncodeToString([]byte(testModuleBody))},
		"greeting.txt": {"text/plain", inlineText},
	}
	if len(files) != len(want) {
		t.Fatalf("files = %v, want the %d parts", files, len(want))
	}
	for name, w := range want {
		part := objectInput(t, files, resource.PropertyKey(name))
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
		t.Fatal("an empty R2 part must stop the program, never upload an empty module")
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

	obs := objectInput(t, mocks.workerScriptInput, "observability")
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
