package module

import (
	"encoding/base64"
	"strings"
	"sync"
	"testing"

	cloudflareprovider "github.com/plantonhq/planton/catalog/cloudflare"
	cloudflareworkerv1alpha1 "github.com/plantonhq/planton/catalog/cloudflare/cloudflareworker/v1alpha1"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/workersscriptsubdomain"
	"github.com/plantonhq/planton/shared"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
	"github.com/pulumi/pulumi/sdk/v3/go/common/resource"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// The program's R2 bundle path, run against mocks. It pins what the tofu module's
// offline guard pins for the other engine: the storage provider signs with the
// connection's R2 pair, the object is read as raw bytes whatever its Content-Type
// (an application/javascript bundle would otherwise read back empty), those bytes
// become the script content, and an empty bundle stops the program by name.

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

	mu                sync.Mutex
	getObjectArgs     resource.PropertyMap
	r2ProviderInputs  resource.PropertyMap
	workerScriptInput resource.PropertyMap
}

func (m *bundleMocks) NewResource(args pulumi.MockResourceArgs) (string, resource.PropertyMap, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	switch args.TypeToken {
	case "pulumi:providers:aws":
		m.r2ProviderInputs = args.Inputs.Copy()
	case "cloudflare:index/workersScript:WorkersScript":
		m.workerScriptInput = args.Inputs.Copy()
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

	if mocks.workerScriptInput == nil {
		t.Fatal("the program never registered the Worker script")
	}
	if got := stringInput(t, mocks.workerScriptInput, "content"); got != testBundleSource {
		t.Errorf("script content = %q, want the bundle's bytes %q", got, testBundleSource)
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
	if got := stringInput(t, mocks.workerScriptInput, "compatibilityDate"); got != "2025-01-15" {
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

// siteMocks records the Worker script's registration and answers the Worker
// record read with a workers.dev address.
type siteMocks struct {
	reportedURL string

	mu                sync.Mutex
	workerScriptInput resource.PropertyMap
	getWorkerArgs     resource.PropertyMap
}

func (m *siteMocks) NewResource(args pulumi.MockResourceArgs) (string, resource.PropertyMap, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if args.TypeToken == "cloudflare:index/workersScript:WorkersScript" {
		m.workerScriptInput = args.Inputs.Copy()
	}
	return args.Name + "-id", args.Inputs.Copy(), nil
}

func (m *siteMocks) Call(args pulumi.MockCallArgs) (resource.PropertyMap, error) {
	if args.Token != "cloudflare:index/getWorker:getWorker" {
		return args.Args, nil
	}
	m.mu.Lock()
	m.getWorkerArgs = args.Args.Copy()
	m.mu.Unlock()
	result := args.Args.Copy()
	result["subdomain"] = resource.NewObjectProperty(resource.PropertyMap{
		"enabled": resource.NewBoolProperty(true),
		"url":     resource.NewStringProperty(m.reportedURL),
	})
	return result, nil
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

func assetsDirectoryInput(t *testing.T, scriptInput resource.PropertyMap) string {
	t.Helper()
	assets, ok := scriptInput["assets"]
	if !ok || !assets.IsObject() {
		t.Fatalf("the Worker script carries no assets: %v", scriptInput)
	}
	return stringInput(t, assets.ObjectValue(), "directory")
}

// An R2 assets folder is uploaded from the folder Planton stages it into, named
// by a path relative to the program's working directory: the same string on
// every run, so only a change in the files plans an assets change.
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
	if got := assetsDirectoryInput(t, mocks.workerScriptInput); got != "./.planton-assets" {
		t.Errorf("assets directory = %q, want the staged folder ./.planton-assets", got)
	}
	if mocks.getWorkerArgs != nil {
		t.Error("the Worker record was read with workers.dev off")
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
	if got := assetsDirectoryInput(t, mocks.workerScriptInput); got != "dist" {
		t.Errorf("assets directory = %q, want dist", got)
	}
}

// With workers.dev on, the address is read from the Worker's own record, for
// the Worker's account and script name, and always carries its scheme.
func TestWorkersDevURL_ReadsTheWorkersRecord(t *testing.T) {
	for _, reported := range []string{"https://web.acme.workers.dev", "web.acme.workers.dev"} {
		t.Run(reported, func(t *testing.T) {
			mocks := &siteMocks{reportedURL: reported}
			var got string
			err := pulumi.RunErr(func(ctx *pulumi.Context) error {
				provider, err := cloudflaresdk.NewProvider(ctx, "cloudflare", &cloudflaresdk.ProviderArgs{})
				if err != nil {
					return err
				}
				subdomain, err := workersscriptsubdomain.NewWorkersScriptSubdomain(ctx, "workers-dev", &workersscriptsubdomain.WorkersScriptSubdomainArgs{
					AccountId:  pulumi.String(testAccountID),
					ScriptName: pulumi.String("web"),
					Enabled:    pulumi.Bool(true),
				})
				if err != nil {
					return err
				}
				workersDevURL(ctx, testAccountID, pulumi.String("web").ToStringOutput(), subdomain, provider).
					ApplyT(func(url string) string { got = url; return url })
				return nil
			}, pulumi.WithMocks("cloudflare-worker", "test", mocks))
			if err != nil {
				t.Fatalf("the program must run to completion: %v", err)
			}
			if got != "https://web.acme.workers.dev" {
				t.Errorf("workers_dev_url = %q, want https://web.acme.workers.dev", got)
			}
			mocks.mu.Lock()
			defer mocks.mu.Unlock()
			if stringInput(t, mocks.getWorkerArgs, "accountId") != testAccountID || stringInput(t, mocks.getWorkerArgs, "workerId") != "web" {
				t.Errorf("the Worker record was read with %v", mocks.getWorkerArgs)
			}
		})
	}
}

func TestNormalizeWorkersDevURL_LeavesNoAddressEmpty(t *testing.T) {
	if got := normalizeWorkersDevURL(""); got != "" {
		t.Errorf("normalizeWorkersDevURL(\"\") = %q, want \"\"", got)
	}
}
