package ociregistry

import (
	"archive/zip"
	"bytes"
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/registry"

	awslambdav1alpha1 "github.com/plantonhq/planton/catalog/aws/awslambda/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/stagedassets"
	"github.com/plantonhq/planton/pkg/iac/stagedassets/stagedpath"
	ocipackagev1 "github.com/plantonhq/planton/shared/ocipackage/v1"
)

func TestPushDir_TheSameFilesPushTheSameDigest(t *testing.T) {
	server := httptest.NewServer(registry.New())
	defer server.Close()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.js"), []byte("exports.handler = async () => ({ statusCode: 200 });\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	repository := strings.TrimPrefix(server.URL, "http://") + "/planton-oss-e2e/lambda"

	first, err := PushDir(context.Background(), repository, "a", dir, authn.DefaultKeychain)
	if err != nil {
		t.Fatalf("PushDir: %v", err)
	}
	second, err := PushDir(context.Background(), repository, "b", dir, authn.DefaultKeychain)
	if err != nil {
		t.Fatalf("PushDir: %v", err)
	}
	if first != second || !strings.HasPrefix(first, "sha256:") {
		t.Fatalf("want one sha256 digest for the same files, got %s and %s", first, second)
	}
}

func TestKeychain_LeavesOtherRegistriesToDockerConfig(t *testing.T) {
	resource, err := ecrKeychain{ctx: context.Background()}.Resolve(fakeResource("ghcr.io"))
	if err != nil || resource != authn.Anonymous {
		t.Fatalf("a registry that is not ECR must fall through to the Docker config, got %v, %v", resource, err)
	}
}

type fakeResource string

func (r fakeResource) String() string      { return string(r) }
func (r fakeResource) RegistryStr() string { return string(r) }

// TestPushDir_StagesWhatItPushed holds the push to the shape staging reads: a
// kind that names the pushed package by digest stages the zip the push made.
func TestPushDir_StagesWhatItPushed(t *testing.T) {
	server := httptest.NewServer(registry.New())
	defer server.Close()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.js"), []byte("exports.handler = async () => ({ statusCode: 200 });\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	repository := strings.TrimPrefix(server.URL, "http://") + "/planton-oss-e2e/lambda"
	digest, err := PushDir(context.Background(), repository, "e2e", dir, authn.DefaultKeychain)
	if err != nil {
		t.Fatalf("PushDir: %v", err)
	}

	workDir := t.TempDir()
	function := &awslambdav1alpha1.AwsLambda{Spec: &awslambdav1alpha1.AwsLambdaSpec{
		Package: &ocipackagev1.OciPackage{Repository: repository, Digest: digest},
	}}
	if err := stagedassets.Stage(context.Background(), stagedassets.Request{Target: function, WorkDir: workDir}); err != nil {
		t.Fatalf("Stage: %v", err)
	}
	staged, err := os.ReadFile(filepath.Join(workDir, filepath.FromSlash(stagedpath.PackagePath(digest))))
	if err != nil {
		t.Fatalf("the pushed package was not staged: %v", err)
	}
	reader, err := zip.NewReader(bytes.NewReader(staged), int64(len(staged)))
	if err != nil || len(reader.File) != 1 || reader.File[0].Name != "index.js" {
		t.Fatalf("the staged package is not the pushed folder's zip (err %v)", err)
	}
}
