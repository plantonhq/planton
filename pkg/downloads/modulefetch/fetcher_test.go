package modulefetch

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/plantonhq/planton/pkg/downloads/modulemanifest"
)

// host is a downloads host serving manifests and blobs from maps, counting
// manifest requests.
type host struct {
	manifests     map[string][]byte // "<release>/<engine>" -> body
	blobs         map[string][]byte // sha256 -> body
	manifestCalls atomic.Int32
}

func (h *host) fetcher(t *testing.T) *Fetcher {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if body, ok := h.blobs[strings.TrimPrefix(r.URL.Path, "/blob/")]; ok && strings.HasPrefix(r.URL.Path, "/blob/") {
			w.Write(body)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/manifest/") {
			h.manifestCalls.Add(1)
			if body, ok := h.manifests[strings.TrimPrefix(r.URL.Path, "/manifest/")]; ok {
				w.Write(body)
				return
			}
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)
	f := New("modulefetch-test")
	f.ManifestURL = func(release string, engine modulemanifest.Engine) string {
		return srv.URL + "/manifest/" + release + "/" + string(engine)
	}
	f.BlobURL = func(sum string) string { return srv.URL + "/blob/" + sum }
	return f
}

func checksum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func gzipped(t *testing.T, b []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	w.Write(b)
	w.Close()
	return buf.Bytes()
}

func manifestBody(t *testing.T, format int, release string, engine modulemanifest.Engine, dir, artifact, sum string) []byte {
	t.Helper()
	artifacts := map[string]string{artifact: sum}
	data, err := modulemanifest.Encode(&modulemanifest.Manifest{FormatVersion: format, ReleaseTag: release, Engine: engine,
		Modules: map[string]modulemanifest.Module{dir: {Digest: modulemanifest.Digest(artifacts), Artifacts: artifacts}}})
	if err != nil {
		t.Fatal(err)
	}
	return data
}

const pulumiDir = "catalog/aws/awsvpc/iac/pulumi"

func TestManifestIsFetchedOnceAndA404IsNeverRemembered(t *testing.T) {
	h := &host{manifests: map[string][]byte{}}
	f := h.fetcher(t)
	ctx := context.Background()

	if _, err := f.Manifest(ctx, "v1.0.0", modulemanifest.Pulumi); !IsNotFound(err) {
		t.Fatalf("an unpublished manifest: error = %v, want a *NotFoundError", err)
	}
	h.manifests["v1.0.0/pulumi"] = manifestBody(t, modulemanifest.FormatVersion, "v1.0.0", modulemanifest.Pulumi, pulumiDir, "linux_amd64.gz", strings.Repeat("a", 64))
	for i := 0; i < 3; i++ {
		if _, err := f.Manifest(ctx, "v1.0.0", modulemanifest.Pulumi); err != nil {
			t.Fatalf("a published manifest was refused: %v", err)
		}
	}
	if got := h.manifestCalls.Load(); got != 2 {
		t.Fatalf("manifest requests = %d, want 2 (the 404, then one fetch remembered)", got)
	}
}

func TestManifestTellsAnOlderReleaseFromABrokenManifest(t *testing.T) {
	sum := strings.Repeat("a", 64)
	h := &host{manifests: map[string][]byte{
		"v0.6.52/pulumi": manifestBody(t, 2, "v0.6.52", modulemanifest.Pulumi, pulumiDir, "linux_amd64.gz", sum),
		"v1.0.0/pulumi":  manifestBody(t, modulemanifest.FormatVersion, "v0.9.0", modulemanifest.Pulumi, pulumiDir, "linux_amd64.gz", sum),
	}}
	f := h.fetcher(t)

	_, err := f.Manifest(context.Background(), "v0.6.52", modulemanifest.Pulumi)
	if !IsOlderFormat(err) {
		t.Fatalf("a format-2 manifest: error = %v, want an older *modulemanifest.FormatError", err)
	}
	_, err = f.Manifest(context.Background(), "v1.0.0", modulemanifest.Pulumi)
	var invalid *InvalidManifestError
	if !errors.As(err, &invalid) || !strings.Contains(err.Error(), "describes release v0.9.0") {
		t.Fatalf("a manifest of another release: error = %v, want an *InvalidManifestError naming it", err)
	}
}

func TestDownloadGzipWritesOnlyVerifiedBytes(t *testing.T) {
	binary := []byte("#!/bin/sh\necho module\n")
	blob := gzipped(t, binary)
	sum := checksum(blob)
	h := &host{blobs: map[string][]byte{sum: blob}}
	f := h.fetcher(t)
	dest := filepath.Join(t.TempDir(), "cache", "pulumi-awsvpc_linux_amd64")

	if err := f.DownloadGzip(context.Background(), sum, dest); err != nil {
		t.Fatalf("DownloadGzip() = %v", err)
	}
	got, err := os.ReadFile(dest)
	if err != nil || !bytes.Equal(got, binary) {
		t.Fatalf("the binary written is %q (%v), want the decompressed artifact", got, err)
	}
	if info, _ := os.Stat(dest); info.Mode()&0111 == 0 {
		t.Fatal("the binary written is not executable")
	}

	other := filepath.Join(filepath.Dir(dest), "other")
	h.blobs[strings.Repeat("b", 64)] = blob // stored under a checksum its bytes don't have
	err = f.DownloadGzip(context.Background(), strings.Repeat("b", 64), other)
	if !IsChecksumMismatch(err) {
		t.Fatalf("bytes that don't match: error = %v, want a *ChecksumMismatchError", err)
	}
	if _, statErr := os.Stat(other); !os.IsNotExist(statErr) {
		t.Fatal("bytes that don't match were written")
	}
	if leftovers, _ := filepath.Glob(filepath.Join(filepath.Dir(dest), "*.tmp")); len(leftovers) != 0 {
		t.Fatalf("temporary files were left behind: %v", leftovers)
	}

	if err := f.DownloadGzip(context.Background(), strings.Repeat("c", 64), other); !IsNotFound(err) {
		t.Fatalf("a missing blob: error = %v, want a *NotFoundError", err)
	}
}

func TestDownloadZipExtractsOnlyVerifiedBytes(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("main.tf")
	w.Write([]byte("# module\n"))
	zw.Close()
	blob := buf.Bytes()
	sum := checksum(blob)
	h := &host{blobs: map[string][]byte{sum: blob}}
	f := h.fetcher(t)
	dest := filepath.Join(t.TempDir(), "awsvpc")
	os.MkdirAll(dest, 0755)
	os.WriteFile(filepath.Join(dest, "stale.tf"), []byte("unverified"), 0644)

	if err := f.DownloadZip(context.Background(), sum, dest); err != nil {
		t.Fatalf("DownloadZip() = %v", err)
	}
	if _, err := os.Stat(filepath.Join(dest, "main.tf")); err != nil {
		t.Fatalf("the module's file was not extracted: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dest, "stale.tf")); !os.IsNotExist(err) {
		t.Fatal("a file nobody vouched for stayed in the verified module")
	}
}

func TestADownloadThatIsNotA404KeepsItsOwnError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	t.Cleanup(srv.Close)
	f := New("modulefetch-test")
	f.BlobURL = func(sum string) string { return srv.URL + "/" + sum }

	err := f.DownloadGzip(context.Background(), strings.Repeat("a", 64), filepath.Join(t.TempDir(), "bin"))

	if err == nil || IsNotFound(err) || !strings.Contains(err.Error(), "HTTP 403") {
		t.Fatalf("DownloadGzip() error = %v, want the 403 named and never read as not published", err)
	}
}
