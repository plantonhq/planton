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
)

// The program's R2 bundle path, run against mocks. It pins what the tofu module's
// offline guard pins for the other engine: the storage provider signs with the
// connection's R2 pair, the object is read as raw bytes whatever its Content-Type
// (an application/javascript bundle would otherwise read back empty), those bytes
// become the main module's content (still base64-encoded), and an empty bundle
// stops the program by name.

const (
	testAccountID    = "0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d"
	testR2AccessKey  = "r2-access-key-id-0123456789"
	testR2SecretKey  = "r2-secret-access-key-0123456789abcdef"
	testBundleBucket = "worker-builds"
	testBundleKey    = "api/index.js"
	testBundleSource = "export default { async fetch() { return new Response(\"from-bundle\"); } };"
)

// bundleMocks serves the bundle read and records what the program registered.
type bundleMocks struct {
	bundle []byte

	mu               sync.Mutex
	getObjectArgs    resource.PropertyMap
	r2ProviderInputs resource.PropertyMap
	versionInput     resource.PropertyMap
}

func (m *bundleMocks) NewResource(args pulumi.MockResourceArgs) (string, resource.PropertyMap, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	switch args.TypeToken {
	case "pulumi:providers:aws":
		m.r2ProviderInputs = args.Inputs.Copy()
	case "cloudflare:index/workerVersion:WorkerVersion":
		m.versionInput = args.Inputs.Copy()
	}
	return args.Name + "-id", args.Inputs.Copy(), nil
}

func (m *bundleMocks) Call(args pulumi.MockCallArgs) (resource.PropertyMap, error) {
	if args.Token != "aws:s3/getObject:getObject" {
		return args.Args, nil
	}
	m.mu.Lock()
	m.getObjectArgs = args.Args.Copy()
	m.mu.Unlock()
	result := args.Args.Copy()
	result["bodyBase64"] = resource.NewStringProperty(base64.StdEncoding.EncodeToString(m.bundle))
	// The plain body stays empty, as the provider leaves it for a non-"readable" type.
	result["body"] = resource.NewStringProperty("")
	result["contentType"] = resource.NewStringProperty("application/javascript")
	return result, nil
}

func bundleIacInput() *cloudflareworkerv1alpha1.CloudflareWorkerIacInput {
	return &cloudflareworkerv1alpha1.CloudflareWorkerIacInput{
		Target: &cloudflareworkerv1alpha1.CloudflareWorker{
			Metadata: &shared.CatalogObjectMetadata{Name: "bundled-api"},
			Spec: &cloudflareworkerv1alpha1.CloudflareWorkerSpec{
				AccountId:  testAccountID,
				WorkerName: "bundled-api",
				Source: &cloudflareworkerv1alpha1.CloudflareWorkerSpec_R2Bundle{
					R2Bundle: &cloudflareworkerv1alpha1.CloudflareWorkerScriptBundle{
						Bucket: &foreignkeyv1.StringValueOrRef{
							LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: testBundleBucket},
						},
						Path: testBundleKey,
					},
				},
			},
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

// stringInput reads a string property, unwrapping a secret (the aws provider marks
// its keys secret).
func stringInput(t *testing.T, props resource.PropertyMap, key resource.PropertyKey) string {
	t.Helper()
	v, ok := props[key]
	if !ok {
		t.Fatalf("input %q was not registered", key)
	}
	if v.IsSecret() {
		v = v.SecretValue().Element
	}
	if !v.IsString() {
		t.Fatalf("input %q is not a string: %v", key, v)
	}
	return v.StringValue()
}

func TestResources_R2Bundle_DeploysTheBundleBytesWithTheConnectionsR2Pair(t *testing.T) {
	mocks := &bundleMocks{bundle: []byte(testBundleSource)}

	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		return Resources(ctx, bundleIacInput())
	}, pulumi.WithMocks("cloudflare-worker", "test", mocks))
	if err != nil {
		t.Fatalf("the program must run to completion: %v", err)
	}

	mocks.mu.Lock()
	defer mocks.mu.Unlock()

	if mocks.getObjectArgs == nil {
		t.Fatal("the program never read the bundle")
	}
	if got := stringInput(t, mocks.getObjectArgs, "downloadBody"); got != "true" {
		t.Errorf("the bundle read must request the raw bytes (downloadBody=true), got %q", got)
	}
	if got := stringInput(t, mocks.getObjectArgs, "bucket"); got != testBundleBucket {
		t.Errorf("bundle bucket = %q, want %q", got, testBundleBucket)
	}
	if got := stringInput(t, mocks.getObjectArgs, "key"); got != testBundleKey {
		t.Errorf("bundle key = %q, want %q", got, testBundleKey)
	}

	if mocks.r2ProviderInputs == nil {
		t.Fatal("the program never built the R2 storage provider")
	}
	if got := stringInput(t, mocks.r2ProviderInputs, "accessKey"); got != testR2AccessKey {
		t.Errorf("R2 provider access key = %q, want the connection's %q", got, testR2AccessKey)
	}
	if got := stringInput(t, mocks.r2ProviderInputs, "secretKey"); got != testR2SecretKey {
		t.Error("R2 provider secret key is not the connection's")
	}

	if mocks.versionInput == nil {
		t.Fatal("the program never registered the Worker version")
	}
	if got := stringInput(t, mocks.versionInput, "mainModule"); got != "index.js" {
		t.Errorf("main module = %q, want the default index.js", got)
	}
	modules := modulesByName(t, mocks.versionInput)
	main, ok := modules["index.js"]
	if !ok {
		t.Fatalf("no index.js module in %v", modules)
	}
	if got := stringInput(t, main, "contentBase64"); got != base64.StdEncoding.EncodeToString([]byte(testBundleSource)) {
		t.Errorf("main module content = %q, want the bundle's bytes base64-encoded", got)
	}
	if got := stringInput(t, main, "contentType"); got != "application/javascript+module" {
		t.Errorf("main module content type = %q, want an ES module", got)
	}
}

// An unset compatibility date deploys the spec's fixed default, never the day
// of the run: an unchanged Worker must plan no change tomorrow.
func TestResources_UnsetCompatibilityDateIsTheFixedDefault(t *testing.T) {
	mocks := &bundleMocks{bundle: []byte(testBundleSource)}

	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		return Resources(ctx, bundleIacInput())
	}, pulumi.WithMocks("cloudflare-worker", "test", mocks))
	if err != nil {
		t.Fatalf("the program must run to completion: %v", err)
	}

	mocks.mu.Lock()
	defer mocks.mu.Unlock()
	if got := stringInput(t, mocks.versionInput, "compatibilityDate"); got != "2025-01-15" {
		t.Errorf("compatibility date = %q, want the spec's default 2025-01-15", got)
	}
}

func TestResources_R2Bundle_EmptyBundleStopsTheProgramByName(t *testing.T) {
	mocks := &bundleMocks{bundle: nil}

	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		return Resources(ctx, bundleIacInput())
	}, pulumi.WithMocks("cloudflare-worker", "test", mocks))
	if err == nil {
		t.Fatal("an empty bundle must stop the program, never deploy a Worker with no code")
	}
	want := "r2://" + testBundleBucket + "/" + testBundleKey + " is empty"
	if !strings.Contains(err.Error(), want) {
		t.Errorf("error must name the empty object (%q), got: %v", want, err)
	}
}

// siteMocks records the Worker and its version, answering the Worker with a
// workers.dev address the way Cloudflare reports it.
type siteMocks struct {
	reportedURL string

	mu           sync.Mutex
	workerInput  resource.PropertyMap
	versionInput resource.PropertyMap
}

func (m *siteMocks) NewResource(args pulumi.MockResourceArgs) (string, resource.PropertyMap, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	state := args.Inputs.Copy()
	switch args.TypeToken {
	case "cloudflare:index/worker:Worker":
		m.workerInput = args.Inputs.Copy()
		state["subdomain"] = resource.NewObjectProperty(resource.PropertyMap{
			"enabled": resource.NewBoolProperty(true),
			"url":     resource.NewStringProperty(m.reportedURL),
		})
	case "cloudflare:index/workerVersion:WorkerVersion":
		m.versionInput = args.Inputs.Copy()
	}
	return args.Name + "-id", state, nil
}

func (m *siteMocks) Call(args pulumi.MockCallArgs) (resource.PropertyMap, error) {
	return args.Args, nil
}

func siteIacInput(assets *cloudflareworkerv1alpha1.CloudflareWorkerAssets, workersDev bool) *cloudflareworkerv1alpha1.CloudflareWorkerIacInput {
	return &cloudflareworkerv1alpha1.CloudflareWorkerIacInput{
		Target: &cloudflareworkerv1alpha1.CloudflareWorker{
			Metadata: &shared.CatalogObjectMetadata{Name: "web"},
			Spec: &cloudflareworkerv1alpha1.CloudflareWorkerSpec{
				AccountId:  testAccountID,
				WorkerName: "web",
				Assets:     assets,
				WorkersDev: &cloudflareworkerv1alpha1.CloudflareWorkerWorkersDev{Enabled: workersDev},
			},
		},
		ProviderConfig: &cloudflareprovider.CloudflareProviderConfig{
			AuthScheme: cloudflareprovider.CloudflareAuthScheme_api_token,
			ApiToken:   "cf-test-token-0123456789abcdef",
		},
	}
}

func assetsDirectoryInput(t *testing.T, versionInput resource.PropertyMap) string {
	t.Helper()
	assets, ok := versionInput["assets"]
	if !ok || !assets.IsObject() {
		t.Fatalf("the Worker version carries no assets: %v", versionInput)
	}
	return stringInput(t, assets.ObjectValue(), "directory")
}

// An R2 assets folder is uploaded from the folder Planton stages it into, named
// by a path relative to the program's working directory: the same string on
// every run, so only a change in the files plans an assets change. A pure
// static site has no main module.
func TestResources_R2Assets_UploadFromTheStagedFolder(t *testing.T) {
	mocks := &siteMocks{}
	assets := &cloudflareworkerv1alpha1.CloudflareWorkerAssets{
		Source: &cloudflareworkerv1alpha1.CloudflareWorkerAssets_R2{R2: &cloudflareworkerv1alpha1.CloudflareWorkerAssetsR2Source{
			Bucket: &foreignkeyv1.StringValueOrRef{LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: "site-builds"}},
			Prefix: "builds/web/3f2a9c1/",
		}},
	}

	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		return Resources(ctx, siteIacInput(assets, false))
	}, pulumi.WithMocks("cloudflare-worker", "test", mocks))
	if err != nil {
		t.Fatalf("the program must run to completion: %v", err)
	}

	mocks.mu.Lock()
	defer mocks.mu.Unlock()
	if got := assetsDirectoryInput(t, mocks.versionInput); got != "./.planton-assets" {
		t.Errorf("assets directory = %q, want the staged folder ./.planton-assets", got)
	}
	if _, ok := mocks.versionInput["mainModule"]; ok {
		t.Error("a static site with no script must have no main module")
	}
	if _, ok := mocks.versionInput["modules"]; ok {
		t.Error("a static site with no script or rules must upload no modules")
	}
}

func TestResources_DirectoryAssets_UploadFromTheDirectoryAsWritten(t *testing.T) {
	mocks := &siteMocks{}
	assets := &cloudflareworkerv1alpha1.CloudflareWorkerAssets{
		Source: &cloudflareworkerv1alpha1.CloudflareWorkerAssets_Directory{Directory: "dist"},
	}

	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		return Resources(ctx, siteIacInput(assets, false))
	}, pulumi.WithMocks("cloudflare-worker", "test", mocks))
	if err != nil {
		t.Fatalf("the program must run to completion: %v", err)
	}

	mocks.mu.Lock()
	defer mocks.mu.Unlock()
	if got := assetsDirectoryInput(t, mocks.versionInput); got != "dist" {
		t.Errorf("assets directory = %q, want dist", got)
	}
}

// workers.dev is written to the Worker's subdomain block whichever way it is
// set: on when the manifest turns it on, off otherwise.
func TestResources_WorkersDev_IsWrittenToTheWorkersSubdomain(t *testing.T) {
	assets := &cloudflareworkerv1alpha1.CloudflareWorkerAssets{
		Source: &cloudflareworkerv1alpha1.CloudflareWorkerAssets_Directory{Directory: "dist"},
	}
	for _, enabled := range []bool{true, false} {
		mocks := &siteMocks{reportedURL: "web.acme.workers.dev"}
		err := pulumi.RunErr(func(ctx *pulumi.Context) error {
			return Resources(ctx, siteIacInput(assets, enabled))
		}, pulumi.WithMocks("cloudflare-worker", "test", mocks))
		if err != nil {
			t.Fatalf("the program must run to completion: %v", err)
		}
		mocks.mu.Lock()
		sub := mocks.workerInput["subdomain"].ObjectValue()
		if v := sub["enabled"]; !v.IsBool() || v.BoolValue() != enabled {
			t.Errorf("subdomain.enabled = %v, want %v", v, enabled)
		}
		mocks.mu.Unlock()
	}
}

// A bare host Cloudflare reports gains its scheme.
func TestNormalizeWorkersDevURL_AddsTheScheme(t *testing.T) {
	for _, reported := range []string{"https://web.acme.workers.dev", "web.acme.workers.dev"} {
		if got := normalizeWorkersDevURL(reported); got != "https://web.acme.workers.dev" {
			t.Errorf("normalizeWorkersDevURL(%q) = %q, want https://web.acme.workers.dev", reported, got)
		}
	}
}

func TestNormalizeWorkersDevURL_LeavesNoAddressEmpty(t *testing.T) {
	if got := normalizeWorkersDevURL(""); got != "" {
		t.Errorf("normalizeWorkersDevURL(\"\") = %q, want \"\"", got)
	}
}
