package tofuzip

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/plantonhq/planton/internal/cli/version"
	"github.com/plantonhq/planton/pkg/downloads/modulefetch"
	"github.com/plantonhq/planton/pkg/downloads/modulemanifest"
)

// serveRelease points the package's fetcher at a local host publishing one
// release whose OpenTofu manifest lists AwsVpc's module zip.
func serveRelease(t *testing.T, release string) {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("main.tf")
	w.Write([]byte("# awsvpc\n"))
	zw.Close()
	digest := sha256.Sum256(buf.Bytes())
	sum := hex.EncodeToString(digest[:])
	artifacts := map[string]string{modulemanifest.TerraformArtifact: sum}
	manifest, err := modulemanifest.Encode(&modulemanifest.Manifest{
		FormatVersion: modulemanifest.FormatVersion, ReleaseTag: release, Engine: modulemanifest.Terraform,
		Modules: map[string]modulemanifest.Module{
			"catalog/aws/awsvpc/iac/tf": {Digest: modulemanifest.Digest(artifacts), Artifacts: artifacts},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/manifest/" + release:
			rw.Write(manifest)
		case "/blob/" + sum:
			rw.Write(buf.Bytes())
		default:
			http.NotFound(rw, r)
		}
	}))
	t.Cleanup(srv.Close)

	saved := fetcher
	fetcher = modulefetch.New("tofuzip-test")
	fetcher.ManifestURL = func(r string, _ modulemanifest.Engine) string { return srv.URL + "/manifest/" + r }
	fetcher.BlobURL = func(s string) string { return srv.URL + "/blob/" + s }
	t.Cleanup(func() { fetcher = saved })
}

func TestEnsureModuleExtractsTheZipTheManifestNames(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	serveRelease(t, "v1.2.3")

	path, err := EnsureModule("AwsVpc", "v1.2.3")
	if err != nil {
		t.Fatalf("EnsureModule() = %v", err)
	}
	if _, err := os.Stat(filepath.Join(path, "main.tf")); err != nil {
		t.Fatalf("the module's main.tf was not extracted: %v", err)
	}
}

func TestPublishedChecksumSaysWhatTheReleaseDoesNotShip(t *testing.T) {
	serveRelease(t, "v1.2.3")
	ctx := context.Background()

	var notPublished *NotPublishedError
	if _, err := PublishedChecksum(ctx, "AwsS3Bucket", "v1.2.3"); !errors.As(err, &notPublished) {
		t.Fatalf("a kind the manifest doesn't list: error = %v, want a *NotPublishedError", err)
	}
	if _, err := PublishedChecksum(ctx, "AwsVpc", "v9.9.9"); !modulefetch.IsNotFound(err) {
		t.Fatalf("a release with no OpenTofu manifest: error = %v, want a *modulefetch.NotFoundError", err)
	}
	if _, err := PublishedChecksum(ctx, "NoSuchKind", "v1.2.3"); err == nil || !strings.Contains(err.Error(), "NoSuchKind") {
		t.Fatalf("an unknown kind: error = %v, want one naming it, before any manifest is read", err)
	}
}

// Dev builds have no released artifacts, so the zip fast path must stay off
// and resolution must fall through to staging.
func TestCanUseZipModeIsOffForDevBuilds(t *testing.T) {
	saved := version.Version
	defer func() { version.Version = saved }()

	version.Version = ""
	if CanUseZipMode() {
		t.Error("CanUseZipMode() must be false for an unset version")
	}
	version.Version = version.DefaultVersion
	if CanUseZipMode() {
		t.Error("CanUseZipMode() must be false for the dev default version")
	}
	version.Version = "v0.3.50"
	if !CanUseZipMode() {
		t.Error("CanUseZipMode() must be true for a released version")
	}
}
