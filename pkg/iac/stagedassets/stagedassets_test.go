package stagedassets

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	cloudflarer2bucketv1alpha1 "github.com/plantonhq/planton/catalog/cloudflare/cloudflarer2bucket/v1alpha1"
	cloudflareworkerv1alpha1 "github.com/plantonhq/planton/catalog/cloudflare/cloudflareworker/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/stagedassets/stagedpath"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
)

const (
	testAccountID = "0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d"
	testBucket    = "site-builds"
)

// fakeStore is an in-memory bucket that records how it was reached.
type fakeStore struct {
	objects map[string]string

	mu         sync.Mutex
	listedWith []string
}

func (f *fakeStore) ListKeys(_ context.Context, bucket, prefix string) ([]string, error) {
	f.mu.Lock()
	f.listedWith = append(f.listedWith, bucket+"|"+prefix)
	f.mu.Unlock()
	var keys []string
	for k := range f.objects {
		if strings.HasPrefix(k, prefix) {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return keys, nil
}

func (f *fakeStore) Open(_ context.Context, _, key string) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewBufferString(f.objects[key])), nil
}

// opener returns a StoreOpener serving store and recording each call.
func opener(store ObjectStore, calls *[]R2Credentials, accounts *[]string) StoreOpener {
	return func(_ context.Context, accountID string, creds R2Credentials) (ObjectStore, error) {
		*calls = append(*calls, creds)
		*accounts = append(*accounts, accountID)
		return store, nil
	}
}

func ref(v string) *foreignkeyv1.StringValueOrRef {
	return &foreignkeyv1.StringValueOrRef{LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: v}}
}

func r2Worker(prefix string) *cloudflareworkerv1alpha1.CloudflareWorker {
	return &cloudflareworkerv1alpha1.CloudflareWorker{
		ApiVersion: "cloudflare.planton.dev/v1alpha1",
		Kind:       "CloudflareWorker",
		Spec: &cloudflareworkerv1alpha1.CloudflareWorkerSpec{
			AccountId:  testAccountID,
			WorkerName: "web",
			Assets: &cloudflareworkerv1alpha1.CloudflareWorkerAssets{
				Source: &cloudflareworkerv1alpha1.CloudflareWorkerAssets_R2{
					R2: &cloudflareworkerv1alpha1.CloudflareWorkerAssetsR2Source{Bucket: ref(testBucket), Prefix: prefix},
				},
			},
		},
	}
}

func siteStore() *fakeStore {
	return &fakeStore{objects: map[string]string{
		"builds/web/3f2a9c1/":                 "", // a folder marker some upload tools write
		"builds/web/3f2a9c1/index.html":       "<h1>home</h1>",
		"builds/web/3f2a9c1/assets/app.js":    "console.log('app')",
		"builds/web/3f2a9c1/assets/img/a.svg": "<svg/>",
		"builds/web/3f2a9c1-old/index.html":   "<h1>old</h1>", // a sibling folder: never staged
		"builds/other/index.html":             "<h1>other</h1>",
	}}
}

// stagedFiles maps each file under dir to its content, by slash-separated relative path.
func stagedFiles(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		b, _ := os.ReadFile(p)
		files[filepath.ToSlash(rel)] = string(b)
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", dir, err)
	}
	return files
}

func TestStage_PlacesTheFolderAtRelativePaths(t *testing.T) {
	workDir := t.TempDir()
	var calls []R2Credentials
	var accounts []string
	store := siteStore()
	creds := R2Credentials{AccessKeyID: "ak", SecretAccessKey: "sk"}

	// No trailing slash: the prefix is still read as a folder.
	err := stage(context.Background(), Request{Target: r2Worker("builds/web/3f2a9c1"), WorkDir: workDir, R2: creds},
		opener(store, &calls, &accounts))
	if err != nil {
		t.Fatalf("stage: %v", err)
	}

	want := map[string]string{
		"index.html":       "<h1>home</h1>",
		"assets/app.js":    "console.log('app')",
		"assets/img/a.svg": "<svg/>",
	}
	got := stagedFiles(t, filepath.Join(workDir, stagedpath.DirName))
	if len(got) != len(want) {
		t.Fatalf("staged %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("staged %s = %q, want %q", k, got[k], v)
		}
	}
	if len(calls) != 1 || calls[0] != creds || accounts[0] != testAccountID {
		t.Errorf("store opened with %v for %v, want the connection's pair for the Worker's account", calls, accounts)
	}
	if store.listedWith[0] != testBucket+"|builds/web/3f2a9c1/" {
		t.Errorf("listed %v, want the bucket and the folder prefix", store.listedWith)
	}
}

func TestStage_ClearsTheFolderFirst(t *testing.T) {
	workDir := t.TempDir()
	stale := filepath.Join(workDir, stagedpath.DirName, "removed-page.html")
	if err := os.MkdirAll(filepath.Dir(stale), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stale, []byte("from the previous build"), 0o644); err != nil {
		t.Fatal(err)
	}
	var calls []R2Credentials
	var accounts []string

	if err := stage(context.Background(), Request{Target: r2Worker("builds/web/3f2a9c1/"), WorkDir: workDir},
		opener(siteStore(), &calls, &accounts)); err != nil {
		t.Fatalf("stage: %v", err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Errorf("a file of the previous build survived staging (stat err %v)", err)
	}
}

func TestStage_RefusesAnEmptyPrefixByName(t *testing.T) {
	workDir := t.TempDir()
	var calls []R2Credentials
	var accounts []string

	err := stage(context.Background(), Request{Target: r2Worker("builds/web/expired"), WorkDir: workDir},
		opener(siteStore(), &calls, &accounts))
	if err == nil {
		t.Fatal("staging an empty prefix succeeded")
	}
	msg := err.Error()
	if !strings.Contains(msg, "r2://site-builds/builds/web/expired/") || !strings.Contains(msg, "holds no objects") {
		t.Errorf("the refusal does not name the bucket and prefix: %s", msg)
	}
	if _, statErr := os.Stat(filepath.Join(workDir, stagedpath.DirName)); !os.IsNotExist(statErr) {
		t.Errorf("a refused staging created the folder (stat err %v)", statErr)
	}
}

func TestStage_RefusesAKeyThatLeavesTheFolder(t *testing.T) {
	store := &fakeStore{objects: map[string]string{"site/../../etc/passwd": "x"}}
	var calls []R2Credentials
	var accounts []string

	err := stage(context.Background(), Request{Target: r2Worker("site"), WorkDir: t.TempDir()},
		opener(store, &calls, &accounts))
	if err == nil || !strings.Contains(err.Error(), "leaves the folder") {
		t.Fatalf("want a refusal for a key that leaves the folder, got %v", err)
	}
}

func TestStage_DoesNothing(t *testing.T) {
	directoryWorker := r2Worker("unused")
	directoryWorker.Spec.Assets.Source = &cloudflareworkerv1alpha1.CloudflareWorkerAssets_Directory{Directory: "dist"}
	noAssets := r2Worker("unused")
	noAssets.Spec.Assets = nil

	cases := map[string]Request{
		"for a kind other than Worker": {Target: &cloudflarer2bucketv1alpha1.CloudflareR2Bucket{Kind: "CloudflareR2Bucket"}},
		"for a directory source":       {Target: directoryWorker},
		"for a Worker with no assets":  {Target: noAssets},
	}
	for name, req := range cases {
		t.Run(name, func(t *testing.T) {
			req.WorkDir = t.TempDir()
			var calls []R2Credentials
			var accounts []string
			if err := stage(context.Background(), req, opener(siteStore(), &calls, &accounts)); err != nil {
				t.Fatalf("stage: %v", err)
			}
			if len(calls) != 0 {
				t.Errorf("object storage was reached")
			}
			if _, err := os.Stat(filepath.Join(req.WorkDir, stagedpath.DirName)); !os.IsNotExist(err) {
				t.Errorf("the staging folder was created (stat err %v)", err)
			}
		})
	}
}

// A destroy never needs the files, and a build's files may have expired, so
// the folder is created empty: the engine finds the path the spec names
// without object storage ever being reached.
func TestStage_DestroyCreatesTheFolderEmpty(t *testing.T) {
	workDir := t.TempDir()
	stale := filepath.Join(workDir, stagedpath.DirName, "old.html")
	if err := os.MkdirAll(filepath.Dir(stale), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stale, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	var calls []R2Credentials
	var accounts []string
	req := Request{Target: r2Worker("builds/web/3f2a9c1"), WorkDir: workDir, Destroy: true}
	if err := stage(context.Background(), req, opener(siteStore(), &calls, &accounts)); err != nil {
		t.Fatalf("stage: %v", err)
	}
	if len(calls) != 0 {
		t.Errorf("object storage was reached on a destroy")
	}
	entries, err := os.ReadDir(filepath.Join(workDir, stagedpath.DirName))
	if err != nil || len(entries) != 0 {
		t.Errorf("want an empty staging folder, got %v (err %v)", entries, err)
	}
}

func TestStage_RefusesAnUnresolvedBucketReference(t *testing.T) {
	worker := r2Worker("site")
	worker.Spec.Assets.GetR2().Bucket = &foreignkeyv1.StringValueOrRef{
		LiteralOrRef: &foreignkeyv1.StringValueOrRef_ValueFrom{ValueFrom: &foreignkeyv1.ValueFromRef{Name: "site-builds"}},
	}
	var calls []R2Credentials
	var accounts []string
	err := stage(context.Background(), Request{Target: worker, WorkDir: t.TempDir()}, opener(siteStore(), &calls, &accounts))
	if err == nil || !strings.Contains(err.Error(), "spec.assets.r2.bucket has no value") {
		t.Fatalf("want a refusal naming the unresolved bucket, got %v", err)
	}
}

func TestR2FromEnv_LastValueWins(t *testing.T) {
	got := R2FromEnv([]string{
		"PATH=/usr/bin",
		"TF_VAR_r2_access_key_id=ambient",
		"TF_VAR_r2_access_key_id=connection",
		"TF_VAR_r2_secret_access_key=secret=with=equals",
		"TF_VAR_r2_endpoint=https://r2.example.test",
	})
	want := R2Credentials{AccessKeyID: "connection", SecretAccessKey: "secret=with=equals", Endpoint: "https://r2.example.test"}
	if got != want {
		t.Errorf("R2FromEnv = %+v, want %+v", got, want)
	}
}

func TestStageIacInput_ReadsTargetAndProviderConfig(t *testing.T) {
	iacInput := []byte(`target:
  apiVersion: cloudflare.planton.dev/v1alpha1
  kind: CloudflareWorker
  metadata:
    name: web
  spec:
    accountId: ` + testAccountID + `
    workerName: web
    assets:
      r2:
        bucket:
          value: site-builds
        prefix: builds/web/3f2a9c1/
provider_config:
  authScheme: api_token
  apiToken: cf-token
  r2:
    accessKeyId: ak
    secretAccessKey: sk
    endpoint: https://r2.example.test
`)
	workDir := t.TempDir()
	var calls []R2Credentials
	var accounts []string

	if err := stageIacInput(context.Background(), iacInput, workDir, false, opener(siteStore(), &calls, &accounts)); err != nil {
		t.Fatalf("stageIacInput: %v", err)
	}
	want := R2Credentials{AccessKeyID: "ak", SecretAccessKey: "sk", Endpoint: "https://r2.example.test"}
	if len(calls) != 1 || calls[0] != want {
		t.Errorf("store opened with %v, want %+v", calls, want)
	}
	if got := stagedFiles(t, filepath.Join(workDir, stagedpath.DirName)); got["index.html"] != "<h1>home</h1>" {
		t.Errorf("staged %v", got)
	}
}

// A destroy through the IaC-input door gets the folder empty and never
// reaches object storage, exactly as through Stage.
func TestStageIacInput_DestroyCreatesTheFolderEmpty(t *testing.T) {
	iacInput := []byte(`target:
  apiVersion: cloudflare.planton.dev/v1alpha1
  kind: CloudflareWorker
  metadata:
    name: web
  spec:
    accountId: ` + testAccountID + `
    workerName: web
    assets:
      r2:
        bucket:
          value: site-builds
        prefix: builds/web/3f2a9c1/
`)
	workDir := t.TempDir()
	var calls []R2Credentials
	var accounts []string
	if err := stageIacInput(context.Background(), iacInput, workDir, true, opener(siteStore(), &calls, &accounts)); err != nil {
		t.Fatalf("stageIacInput: %v", err)
	}
	if len(calls) != 0 {
		t.Errorf("object storage was reached on a destroy")
	}
	entries, err := os.ReadDir(filepath.Join(workDir, stagedpath.DirName))
	if err != nil || len(entries) != 0 {
		t.Errorf("want an empty staging folder, got %v (err %v)", entries, err)
	}
}

func TestStageIacInput_SkipsOtherKindsWithoutDecodingThem(t *testing.T) {
	// A spec this package's Worker type could never decode: only the kind is read.
	iacInput := []byte("target:\n  kind: CloudflareR2Bucket\n  spec:\n    notAWorkerField: [1, 2]\n")
	var calls []R2Credentials
	var accounts []string
	if err := stageIacInput(context.Background(), iacInput, t.TempDir(), false, opener(siteStore(), &calls, &accounts)); err != nil {
		t.Fatalf("stageIacInput: %v", err)
	}
	if len(calls) != 0 {
		t.Error("object storage was reached for a kind with nothing to stage")
	}
}
