package ociregistry

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/registry"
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
