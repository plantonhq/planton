package aa_e2e

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/plantonhq/planton/catalog/openfga/aa_e2e/verify"
	"github.com/plantonhq/planton/e2e/framework/provider"
	profilepkg "github.com/plantonhq/planton/pkg/e2e/profile"
)

// The capabilities the runner finds by type assertion.
var (
	_ provider.Harness               = (*Harness)(nil)
	_ provider.IdentityProvisioner   = (*Harness)(nil)
	_ provider.GrantPropagationJudge = (*Harness)(nil)
	_ provider.OutOfBandDeleter      = (*Harness)(nil)
)

func TestProviderProfileLoads(t *testing.T) {
	p, err := profilepkg.LoadProviderProfile(filepath.Join("..", "..", ".."), "openfga")
	if err != nil {
		t.Fatal(err)
	}
	if p.GetSpec().GetTestSubstrate().String() != "local_container" || p.GetSpec().GetCredentialApproach().String() != "self_hosted" {
		t.Errorf("the profile must declare a local container reached with a self-hosted credential, got %v", p.GetSpec())
	}
}

// Two test processes never share a container: its name carries the run id, and each process
// makes its own key.
func TestServerConfiguration(t *testing.T) {
	if containerName("ab12cd34") != "planton-e2e-openfga-ab12cd34" {
		t.Errorf("container name %q", containerName("ab12cd34"))
	}
	args := strings.Join(runArgs("planton-e2e-openfga-ab12cd34", "k3y"), " ")
	for _, want := range []string{
		"run -d --rm --name planton-e2e-openfga-ab12cd34",
		"-p 127.0.0.1::8080",
		serverImage + " run --authn-method=preshared --authn-preshared-keys=k3y",
	} {
		if !strings.Contains(args, want) {
			t.Errorf("docker %s: missing %q", args, want)
		}
	}
	a, err := newKey()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := newKey()
	if len(a) != 64 || a == b {
		t.Errorf("each process needs its own 32-byte key, got %q and %q", a, b)
	}
	if err := NewHarness("").Setup(context.Background()); err == nil || !strings.Contains(err.Error(), "run id") {
		t.Errorf("Setup without a run id must be refused before Docker starts anything, got %v", err)
	}
}

// Only a container older than any live run could be is a leftover; a younger one may serve
// another process's lanes.
func TestLeftovers_OnlyOlderThanTwelveHours(t *testing.T) {
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	inspect := strings.Join([]string{
		"/planton-e2e-openfga-old 2026-12-21T23:59:59.123456789Z",
		"/planton-e2e-openfga-live 2026-12-22T00:00:01Z",
		"/planton-e2e-openfga-fresh 2026-12-22T11:59:00Z",
		"/planton-e2e-openfga-garbled not-a-time",
		"",
	}, "\n")
	got := leftovers(inspect, now)
	if len(got) != 1 || got[0] != "planton-e2e-openfga-old" {
		t.Errorf("only the container older than %s is a leftover, got %v", leftoverAge, got)
	}
	if got := leftovers("", now); len(got) != 0 {
		t.Errorf("no containers, no leftovers, got %v", got)
	}
}

func TestAPIURLFromPort(t *testing.T) {
	if url, err := apiURLFromPort("127.0.0.1:55001\n"); err != nil || url != "http://127.0.0.1:55001" {
		t.Errorf("got %q %v", url, err)
	}
	if _, err := apiURLFromPort("0.0.0.0:55001\n"); err == nil {
		t.Error("a non-loopback binding must be refused")
	}
}

// The declared identity is the harness's own key, written as the provider configuration the
// iac-input builder reads; nothing is minted, so nothing is left to clean.
func TestDeclaredIdentityIsThePresharedKey(t *testing.T) {
	h := NewHarness("ab12cd34")
	if _, _, err := h.ProvisionIdentity(context.Background(), &provider.KindTestContext{}, identityDeclared); err == nil {
		t.Error("no identity before the server runs")
	}
	h.apiURL, h.key = "http://127.0.0.1:55001", "k3y"
	if _, _, err := h.ProvisionIdentity(context.Background(), &provider.KindTestContext{}, "declared-minus:x"); err == nil {
		t.Error("an unknown identity spec must be refused")
	}
	path, cleanup, err := h.ProvisionIdentity(context.Background(), &provider.KindTestContext{}, identityDeclared)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var config map[string]string
	if err := json.Unmarshal(raw, &config); err != nil {
		t.Fatal(err)
	}
	if config["apiUrl"] != "http://127.0.0.1:55001" || config["apiToken"] != "k3y" || len(config) != 2 {
		t.Errorf("provider config %v", config)
	}
	cleanup()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("cleanup must remove the provider config, got %v", err)
	}
	if err := h.CleanLaneIdentities(context.Background()); err != nil {
		t.Error(err)
	}
	if permission, held := h.HeldPermissionRefused(&provider.KindTestContext{}, os.ErrPermission); permission != "" || held {
		t.Errorf("OpenFGA has no propagation lag, got %q %v", permission, held)
	}
}

func TestDeclaredStoreID(t *testing.T) {
	dir := t.TempDir()
	write := func(name, spec string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte("apiVersion: openfga.planton.dev/v1alpha1\nkind: OpenFgaAuthorizationModel\nmetadata:\n  name: m\nspec:\n"+spec), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	for spec, want := range map[string]string{
		"  storeId:\n    value: 01CAMEL\n":  "01CAMEL",
		"  store_id:\n    value: 01SNAKE\n": "01SNAKE",
		"  name: only-a-store\n":            "",
	} {
		if got, err := declaredStoreID(write("m.yaml", spec)); err != nil || got != want {
			t.Errorf("%q: got %q %v, want %q", spec, got, err, want)
		}
	}
	unresolved := write("ref.yaml", "  storeId:\n    valueFrom:\n      name: s\n")
	if _, err := declaredStoreID(unresolved); err == nil || !strings.Contains(err.Error(), "still a reference") {
		t.Errorf("an unresolved reference must be named, got %v", err)
	}
}

// fakeServer is a tiny in-memory OpenFGA: stores, models and tuples, behind the bearer key.
type fakeServer struct {
	mu      sync.Mutex
	objects map[string]bool // "/stores/<id>" and "/stores/<id>/authorization-models/<id>"
	tuples  map[string][]verify.TupleKey
}

func (f *fakeServer) handler(t *testing.T) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if r.Header.Get("Authorization") != "Bearer k3y" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"code":"unauthenticated","message":"unauthenticated"}`))
			return
		}
		switch {
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/read"):
			store := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/stores/"), "/read")
			var body struct {
				TupleKey verify.TupleKey `json:"tuple_key"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			tuples := []map[string]interface{}{}
			for _, k := range f.tuples[store] {
				if k == body.TupleKey {
					tuples = append(tuples, map[string]interface{}{"key": k})
				}
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"tuples": tuples, "continuation_token": ""})
		case r.Method == http.MethodGet && f.objects[r.URL.Path]:
			_, _ = w.Write([]byte(`{"id":"x"}`))
		case r.Method == http.MethodDelete && f.objects[r.URL.Path]:
			delete(f.objects, r.URL.Path)
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"store_id_not_found","message":"store not found"}`))
		}
	})
}

func serve(t *testing.T, f *fakeServer) *Harness {
	server := httptest.NewServer(f.handler(t))
	t.Cleanup(server.Close)
	h := NewHarness("ab12cd34")
	h.client = NewClient(server.URL, "k3y")
	return h
}

func manifestContext(t *testing.T, name, body string) context.Context {
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return context.WithValue(context.Background(), provider.ManifestPathKey{}, p)
}

func TestClient(t *testing.T) {
	f := &fakeServer{objects: map[string]bool{"/stores/01STORE": true}}
	h := serve(t, f)
	if _, exists, err := h.client.Get("stores/01STORE"); err != nil || !exists {
		t.Errorf("an existing store reads back, got %v %v", exists, err)
	}
	if _, exists, err := h.client.Get("stores/01GONE"); err != nil || exists {
		t.Errorf("a 404 is an honest absence, got %v %v", exists, err)
	}
	wrongKey := NewClient(h.client.baseURL, "nope")
	if err := wrongKey.VerifyConnectivity(); err == nil || !strings.Contains(err.Error(), "unauthenticated") {
		t.Errorf("a refused key carries OpenFGA's code, got %v", err)
	}
}

// The harness proves each kind's object after deploy and its destroy truth after, finding a
// model's and a tuple's store in the applied manifest.
func TestHarness_VerifiesEachKind(t *testing.T) {
	f := &fakeServer{
		objects: map[string]bool{"/stores/01STORE": true, "/stores/01STORE/authorization-models/01MODEL": true},
		tuples:  map[string][]verify.TupleKey{"01STORE": {{User: "user:anne", Relation: "viewer", Object: "document:budget"}}},
	}
	h := serve(t, f)
	withStore := "spec:\n  storeId:\n    value: 01STORE\n"

	storeCtx := manifestContext(t, "store.yaml", "spec:\n  name: s\n")
	if err := h.VerifyDeployed(storeCtx, "openfgastore", map[string]interface{}{"id": "01STORE"}); err != nil {
		t.Fatal(err)
	}
	modelCtx := manifestContext(t, "model.yaml", withStore)
	if err := h.VerifyDeployed(modelCtx, "openfgaauthorizationmodel", map[string]interface{}{"id": "01MODEL"}); err != nil {
		t.Fatal(err)
	}
	tupleCtx := manifestContext(t, "tuple.yaml", withStore)
	tuple := map[string]interface{}{"user": "user:anne", "relation": "viewer", "object": "document:budget"}
	if err := h.VerifyDeployed(tupleCtx, "openfgarelationshiptuple", tuple); err != nil {
		t.Fatal(err)
	}

	if err := h.VerifyDestroyed(tupleCtx, "openfgarelationshiptuple"); err == nil {
		t.Error("a tuple that survives destroy must fail")
	}
	f.tuples["01STORE"] = nil
	if err := h.VerifyDestroyed(tupleCtx, "openfgarelationshiptuple"); err != nil {
		t.Errorf("a deleted tuple passes, got %v", err)
	}
	if err := h.VerifyDestroyed(modelCtx, "openfgaauthorizationmodel"); err != nil {
		t.Errorf("a model still readable after destroy passes, got %v", err)
	}
	if err := h.DeleteOutOfBand(storeCtx, &provider.KindTestContext{Kind: "openfgastore"}); err != nil {
		t.Fatal(err)
	}
	if err := h.VerifyDestroyed(storeCtx, "openfgastore"); err != nil {
		t.Errorf("a deleted store passes, got %v", err)
	}
	if err := h.DeleteOutOfBand(modelCtx, &provider.KindTestContext{Kind: "openfgaauthorizationmodel"}); err == nil {
		t.Error("a model cannot be deleted out of band")
	}
	if err := h.VerifyDestroyed(manifestContext(t, "never.yaml", withStore), "openfgastore"); err == nil {
		t.Error("a destroy check with nothing deployed must fail")
	}
}

// An upgrade declared in-place must keep the object; declared replaced, it must yield a new one
// and leave the old one the way the kind's destroy does.
func TestHarness_JudgesTheUpgrade(t *testing.T) {
	f := &fakeServer{objects: map[string]bool{"/stores/01OLD": true, "/stores/01NEW": true}}
	h := serve(t, f)
	acts := func(expectation string) (context.Context, context.Context) {
		annotation := ""
		if expectation != "" {
			annotation = "  annotations:\n    " + provider.ExpectUpgradeAnnotation + ": " + expectation + "\n"
		}
		first := manifestContext(t, "first.yaml", "metadata:\n  name: s\nspec:\n  name: a\n")
		second := manifestContext(t, "second.yaml", "metadata:\n  name: s\n"+annotation+"spec:\n  name: b\n")
		second = context.WithValue(second, provider.FirstActManifestPathKey{}, first.Value(provider.ManifestPathKey{}))
		return first, second
	}

	first, second := acts(provider.UpgradeReplaced)
	if err := h.VerifyDeployed(first, "openfgastore", map[string]interface{}{"id": "01OLD"}); err != nil {
		t.Fatal(err)
	}
	if err := h.VerifyDeployed(second, "openfgastore", map[string]interface{}{"id": "01NEW"}); err == nil || !strings.Contains(err.Error(), "the object the upgrade replaced") {
		t.Errorf("a replacement that left the old store must fail on it, got %v", err)
	}
	delete(f.objects, "/stores/01OLD")
	if err := h.VerifyDeployed(second, "openfgastore", map[string]interface{}{"id": "01NEW"}); err != nil {
		t.Errorf("a replacement that deleted the old store passes, got %v", err)
	}

	f.objects["/stores/01OLD"] = true
	first, second = acts(provider.UpgradeInPlace)
	if err := h.VerifyDeployed(first, "openfgastore", map[string]interface{}{"id": "01OLD"}); err != nil {
		t.Fatal(err)
	}
	if err := h.VerifyDeployed(second, "openfgastore", map[string]interface{}{"id": "01NEW"}); err == nil || !strings.Contains(err.Error(), "the change replaced it") {
		t.Errorf("an upgrade declared in-place that replaced the store must fail, got %v", err)
	}

	first, second = acts("")
	if err := h.VerifyDeployed(first, "openfgastore", map[string]interface{}{"id": "01OLD"}); err != nil {
		t.Fatal(err)
	}
	if err := h.VerifyDeployed(second, "openfgastore", map[string]interface{}{"id": "01OLD"}); err == nil || !strings.Contains(err.Error(), provider.ExpectUpgradeAnnotation) {
		t.Errorf("a second act that declares nothing must be refused, got %v", err)
	}
}
