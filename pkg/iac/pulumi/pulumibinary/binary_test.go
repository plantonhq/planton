package pulumibinary

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/plantonhq/planton/pkg/downloads/modulefetch"
	"github.com/plantonhq/planton/pkg/downloads/modulemanifest"
)

// serveRelease points the package's fetcher at a local host publishing one
// release whose Pulumi manifest lists this platform's AwsVpc binary.
func serveRelease(t *testing.T, release string, binary []byte) (sum string) {
	t.Helper()
	var gz bytes.Buffer
	w := gzip.NewWriter(&gz)
	w.Write(binary)
	w.Close()
	digest := sha256.Sum256(gz.Bytes())
	sum = hex.EncodeToString(digest[:])
	artifacts := map[string]string{modulemanifest.PulumiArtifact(GetPlatformSuffix()): sum}
	manifest, err := modulemanifest.Encode(&modulemanifest.Manifest{
		FormatVersion: modulemanifest.FormatVersion, ReleaseTag: release, Engine: modulemanifest.Pulumi,
		Modules: map[string]modulemanifest.Module{
			"catalog/aws/awsvpc/iac/pulumi": {Digest: modulemanifest.Digest(artifacts), Artifacts: artifacts},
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
			rw.Write(gz.Bytes())
		default:
			http.NotFound(rw, r)
		}
	}))
	t.Cleanup(srv.Close)

	saved := fetcher
	fetcher = modulefetch.New("pulumibinary-test")
	fetcher.ManifestURL = func(r string, _ modulemanifest.Engine) string { return srv.URL + "/manifest/" + r }
	fetcher.BlobURL = func(s string) string { return srv.URL + "/blob/" + s }
	t.Cleanup(func() { fetcher = saved })
	return sum
}

func TestDownloadBinaryWritesTheBytesTheManifestNames(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	binary := []byte("#!/bin/sh\necho awsvpc\n")
	serveRelease(t, "v1.2.3", binary)

	path, err := EnsureBinary("AwsVpc", "v1.2.3")
	if err != nil {
		t.Fatalf("EnsureBinary() = %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, binary) {
		t.Fatalf("the cached binary is %q (%v), want the published one", got, err)
	}
}

func TestPublishedChecksumSaysWhatTheReleaseDoesNotShip(t *testing.T) {
	serveRelease(t, "v1.2.3", []byte("binary"))
	ctx := context.Background()

	_, err := PublishedChecksum(ctx, "AwsS3Bucket", "v1.2.3")
	var notPublished *NotPublishedError
	if !errors.As(err, &notPublished) {
		t.Fatalf("a kind the manifest doesn't list: error = %v, want a *NotPublishedError", err)
	}
	if _, err := PublishedChecksum(ctx, "AwsVpc", "v9.9.9"); !modulefetch.IsNotFound(err) {
		t.Fatalf("a release with no Pulumi manifest: error = %v, want a *modulefetch.NotFoundError", err)
	}
	_, err = PublishedChecksum(ctx, "NoSuchKind", "v1.2.3")
	if err == nil || !strings.Contains(err.Error(), "NoSuchKind") {
		t.Fatalf("an unknown kind: error = %v, want one naming it, before any manifest is read", err)
	}
}
