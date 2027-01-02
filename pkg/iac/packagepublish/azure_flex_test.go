package packagepublish

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	azurefunctionappflexconsumptionv1alpha1 "github.com/plantonhq/planton/catalog/azure/azurefunctionappflexconsumption/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/stagedassets/stagedpath"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
	ocipackagev1 "github.com/plantonhq/planton/shared/ocipackage/v1"
)

const testDigest = "sha256:ae99e631951186a605b6eb1572b360b33df11e5658379b66a12a646e01fd8237"

// fakeAzure records what a publish asked of Azure and answers from a script.
type fakeAzure struct {
	active    string
	records   []deploymentRecord
	logLines  []string
	published []string
	reads     int
}

func (f *fakeAzure) ActiveDeployer(context.Context, string) (string, error) { return f.active, nil }
func (f *fakeAzure) ScmHost(context.Context, string) (string, error) {
	return "app.scm.azurewebsites.net", nil
}
func (f *fakeAzure) Publish(_ context.Context, host string, zip io.Reader, _ int64, deployer string) (string, error) {
	body, _ := io.ReadAll(zip)
	f.published = append(f.published, host+" "+deployer+" "+string(body))
	return "https://" + host + "/api/deployments/1", nil
}
func (f *fakeAzure) Deployment(context.Context, string) (deploymentRecord, error) {
	record := f.records[min(f.reads, len(f.records)-1)]
	f.reads++
	return record, nil
}
func (f *fakeAzure) DeploymentLog(context.Context, string) ([]string, error) { return f.logLines, nil }

func flexTarget(digest string) *azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumption {
	spec := &azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionSpec{
		ResourceGroup:   &foreignkeyv1.StringValueOrRef{LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: "rg"}},
		FunctionAppName: "claims-fnol",
	}
	if digest != "" {
		spec.Package = &ocipackagev1.OciPackage{Repository: "registry.example.com/claims-fnol", Digest: digest}
	}
	return &azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumption{Spec: spec}
}

func stagedRequest(t *testing.T, digest string) Request {
	t.Helper()
	dir := t.TempDir()
	if digest != "" {
		path := filepath.Join(dir, stagedpath.PackagePath(digest))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("PK-zip"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return Request{Target: flexTarget(digest), WorkDir: dir, Azure: AzureSignIn{SubscriptionID: "sub"}, Log: &bytes.Buffer{}}
}

func run(t *testing.T, req Request, azure *fakeAzure) error {
	t.Helper()
	old := flexPollEvery
	flexPollEvery = 0
	defer func() { flexPollEvery = old }()
	return publishFlexApp(context.Background(), req, req.Target.(*azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumption),
		func(AzureSignIn) (azureClients, error) { return azure, nil })
}

func TestPublish_aTargetWithNoPackagePublishesNothing(t *testing.T) {
	azure := &fakeAzure{}
	if err := run(t, stagedRequest(t, ""), azure); err != nil {
		t.Fatal(err)
	}
	if len(azure.published) != 0 {
		t.Fatalf("published %v for a target with no package", azure.published)
	}
}

func TestPublish_theRunningPackageIsNotSentAgain(t *testing.T) {
	azure := &fakeAzure{active: deployerPrefix + testDigest}
	if err := run(t, stagedRequest(t, testDigest), azure); err != nil {
		t.Fatal(err)
	}
	if len(azure.published) != 0 {
		t.Fatalf("published %v while the app already runs the package", azure.published)
	}
}

func TestPublish_aNewPackageIsPublishedAndFollowedToSuccess(t *testing.T) {
	azure := &fakeAzure{active: deployerPrefix + "sha256:older", records: []deploymentRecord{
		{Status: 1}, {Status: deployStatusSuccess, Complete: true},
	}}
	if err := run(t, stagedRequest(t, testDigest), azure); err != nil {
		t.Fatal(err)
	}
	want := "app.scm.azurewebsites.net " + deployerPrefix + testDigest + " PK-zip"
	if len(azure.published) != 1 || azure.published[0] != want {
		t.Fatalf("published %v, want [%s]", azure.published, want)
	}
	if azure.reads != 2 {
		t.Fatalf("read the deployment %d times, want 2 (running, then done)", azure.reads)
	}
}

func TestPublish_aRefusedDeploymentFailsInAzuresWords(t *testing.T) {
	azure := &fakeAzure{
		records:  []deploymentRecord{{Status: deployStatusFailed, Complete: true, LogURL: "log"}},
		logLines: []string{"Starting deployment", "host.json is not valid JSON"},
	}
	err := run(t, stagedRequest(t, testDigest), azure)
	if err == nil || !strings.Contains(err.Error(), "host.json is not valid JSON") || !strings.Contains(err.Error(), "claims-fnol") {
		t.Fatalf("err %v, want Azure's own log line and the app's name", err)
	}
}

func TestPublish_aSignInWithNoSubscriptionIsRefused(t *testing.T) {
	req := stagedRequest(t, testDigest)
	req.Azure.SubscriptionID = ""
	if err := run(t, req, &fakeAzure{}); err == nil || !strings.Contains(err.Error(), "subscription") {
		t.Fatalf("err %v, want a refusal naming the subscription", err)
	}
}

func TestAzureSignInFromEnv_readsTheEngineVariables(t *testing.T) {
	signIn := AzureSignInFromEnv([]string{"ARM_TENANT_ID=t", "ARM_SUBSCRIPTION_ID=s", "ARM_CLIENT_ID=c", "ARM_USE_OIDC=true", "ARM_OIDC_TOKEN=jwt"})
	if signIn.TenantID != "t" || signIn.SubscriptionID != "s" || signIn.ClientID != "c" || signIn.WebIdentityToken != "jwt" {
		t.Fatalf("read %+v", signIn)
	}
}

// The real clients build from every sign-in shape without reaching Azure, so a
// malformed SDK option fails here rather than after a lane's apply.
func TestNewAzureClients_buildsForEachSignIn(t *testing.T) {
	for name, signIn := range map[string]AzureSignIn{
		"secret":       {TenantID: "t", ClientID: "c", ClientSecret: "s"},
		"web identity": {TenantID: "t", ClientID: "c", WebIdentityToken: "jwt"},
	} {
		if _, err := newAzureClients(signIn); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// Azure answers a site's deployments list with its JSON followed by an HTML
// error page in the same body.
func TestFirstJSONValue_ignoresTheHTMLAzureAppends(t *testing.T) {
	var body struct {
		Value []struct {
			Properties deploymentRecord `json:"properties"`
		} `json:"value"`
	}
	raw := `{"value":[{"properties":{"status":4,"active":true,"deployer":"planton package sha256:abc"}}]}<!DOCTYPE html><html>Runtime Error</html>`
	if err := firstJSONValue([]byte(raw), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Value) != 1 || body.Value[0].Properties.Deployer != "planton package sha256:abc" {
		t.Fatalf("read %+v", body)
	}
}
