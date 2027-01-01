package stagedassets

import (
	"archive/zip"
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/registry"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/empty"
	"github.com/google/go-containerregistry/pkg/v1/mutate"
	"github.com/google/go-containerregistry/pkg/v1/random"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	"github.com/google/go-containerregistry/pkg/v1/static"
	"github.com/google/go-containerregistry/pkg/v1/types"
	"github.com/plantonhq/planton/pkg/iac/stagedassets/stagedpath"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"

	_ "github.com/plantonhq/planton/shared/ocipackage/v1"
)

// functionZip is a small zip archive holding one handler, the shape a Lambda
// or Function App package has.
func functionZip(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	f, err := w.Create("index.js")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte("exports.handler = async () => ({ statusCode: 200 });\n")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// artifact is the image oras push writes for one file: an empty config and
// one layer holding the file's bytes.
func artifact(t *testing.T, files ...[]byte) v1.Image {
	t.Helper()
	img := mutate.MediaType(empty.Image, types.OCIManifestSchema1)
	img = mutate.ConfigMediaType(img, "application/vnd.oci.empty.v1+json")
	for _, f := range files {
		var err error
		img, err = mutate.AppendLayers(img, static.NewLayer(f, "application/zip"))
		if err != nil {
			t.Fatal(err)
		}
	}
	return img
}

// push writes img to a repository on the registry at host and returns the
// repository and digest a manifest names it by.
func push(t *testing.T, host, repo string, img v1.Image) (string, string) {
	t.Helper()
	repository := host + "/" + repo
	tag, err := name.NewTag(repository + ":1.4.0")
	if err != nil {
		t.Fatal(err)
	}
	if err := remote.Write(tag, img); err != nil {
		t.Fatal(err)
	}
	digest, err := img.Digest()
	if err != nil {
		t.Fatal(err)
	}
	return repository, digest.String()
}

func newRegistry(t *testing.T, wrap func(http.Handler) http.Handler) string {
	t.Helper()
	var handler http.Handler = registry.New()
	if wrap != nil {
		handler = wrap(handler)
	}
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return strings.TrimPrefix(server.URL, "http://")
}

// packageKind builds a message type shaped like a kind that takes a package
// at spec.package, read without a Go type, so the test needs no catalog kind.
func packageKind(t *testing.T) protoreflect.MessageDescriptor {
	t.Helper()
	msg := func(name string, fields ...*descriptorpb.FieldDescriptorProto) *descriptorpb.DescriptorProto {
		return &descriptorpb.DescriptorProto{Name: proto.String(name), Field: fields}
	}
	field := func(name string, number int32, typeName string) *descriptorpb.FieldDescriptorProto {
		return &descriptorpb.FieldDescriptorProto{
			Name:     proto.String(name),
			Number:   proto.Int32(number),
			Label:    descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
			Type:     descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum(),
			TypeName: proto.String(typeName),
			JsonName: proto.String(name),
		}
	}
	file := &descriptorpb.FileDescriptorProto{
		Name:       proto.String("stagedassets/ocipackage_test.proto"),
		Package:    proto.String("stagedassets.test"),
		Syntax:     proto.String("proto3"),
		Dependency: []string{"shared/ocipackage/v1/oci_package.proto"},
		MessageType: []*descriptorpb.DescriptorProto{
			msg("Function", field("spec", 1, ".stagedassets.test.FunctionSpec")),
			msg("FunctionSpec", field("package", 1, ".dev.planton.shared.ocipackage.v1.OciPackage")),
		},
	}
	fd, err := protodesc.NewFile(file, protoregistry.GlobalFiles)
	if err != nil {
		t.Fatal(err)
	}
	return fd.Messages().ByName("Function")
}

// functionWithPackage is a target whose spec.package names repository@digest.
func functionWithPackage(t *testing.T, repository, digest string) proto.Message {
	t.Helper()
	fn := dynamicpb.NewMessage(packageKind(t))
	specField := fn.Descriptor().Fields().ByName("spec")
	spec := fn.Mutable(specField).Message()
	pkgField := spec.Descriptor().Fields().ByName("package")
	pkg := spec.Mutable(pkgField).Message()
	pkg.Set(pkg.Descriptor().Fields().ByName("repository"), protoreflect.ValueOfString(repository))
	pkg.Set(pkg.Descriptor().Fields().ByName("digest"), protoreflect.ValueOfString(digest))
	return fn
}

func stagePackageFor(t *testing.T, target proto.Message, workDir string) error {
	t.Helper()
	return stage(context.Background(), Request{Target: target, WorkDir: workDir}, nil)
}

func TestStagePackage_PlacesTheZipByItsDigest(t *testing.T) {
	zipBytes := functionZip(t)
	repository, digest := push(t, newRegistry(t, nil), "acme/quote-pricer", artifact(t, zipBytes))
	workDir := t.TempDir()

	if err := stagePackageFor(t, functionWithPackage(t, repository, digest), workDir); err != nil {
		t.Fatalf("stage: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(workDir, filepath.FromSlash(stagedpath.PackagePath(digest))))
	if err != nil {
		t.Fatalf("the package is not where PackagePath names it: %v", err)
	}
	if !bytes.Equal(got, zipBytes) {
		t.Fatal("the staged file differs from the pushed zip")
	}
}

func TestStagePackage_ClearsAnEarlierPackage(t *testing.T) {
	host := newRegistry(t, nil)
	repository, digest := push(t, host, "acme/quote-pricer", artifact(t, functionZip(t)))
	workDir := t.TempDir()
	stale := filepath.Join(workDir, stagedpath.DirName, stagedpath.PackageFileName("sha256:"+strings.Repeat("0", 64)))
	if err := os.MkdirAll(filepath.Dir(stale), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stale, []byte("PK\x03\x04old"), 0o644); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(workDir, stagedpath.DirName, "index.html")
	if err := os.WriteFile(keep, []byte("<h1>kept</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := stagePackageFor(t, functionWithPackage(t, repository, digest), workDir); err != nil {
		t.Fatalf("stage: %v", err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Error("the earlier package is still staged beside the new one")
	}
	if _, err := os.Stat(keep); err != nil {
		t.Error("a file that is not a package was removed")
	}
}

func TestStagePackage_RefusesByName(t *testing.T) {
	zipBytes := functionZip(t)
	image, err := random.Image(64, 2)
	if err != nil {
		t.Fatal(err)
	}
	host := newRegistry(t, nil)
	imageRepo, imageDigest := push(t, host, "acme/api", image)
	twoRepo, twoDigest := push(t, host, "acme/two-files", artifact(t, zipBytes, zipBytes[:len(zipBytes)-1]))
	notZipRepo, notZipDigest := push(t, host, "acme/not-a-zip", artifact(t, []byte("#!/bin/sh\necho hi\n")))
	goodRepo, _ := push(t, host, "acme/quote-pricer", artifact(t, zipBytes))

	cases := map[string]struct {
		repository, digest, want string
	}{
		"a container image":  {imageRepo, imageDigest, "is a container image, not a code package"},
		"several files":      {twoRepo, twoDigest, "holds 2 files, and a code package is exactly one"},
		"not a zip":          {notZipRepo, notZipDigest, "is not a zip archive"},
		"a digest not there": {goodRepo, "sha256:" + strings.Repeat("a", 64), "was not found in its registry"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			workDir := t.TempDir()
			err := stagePackageFor(t, functionWithPackage(t, c.repository, c.digest), workDir)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("want an error naming %q, got %v", c.want, err)
			}
			matches, _ := filepath.Glob(filepath.Join(workDir, stagedpath.DirName, "package-*.zip"))
			if len(matches) != 0 {
				t.Errorf("a refused package was staged: %v", matches)
			}
		})
	}
}

func TestStagePackage_RefusalNamesTheCredentialsItRead(t *testing.T) {
	host := newRegistry(t, nil)
	repository, digest := push(t, host, "acme/quote-pricer", artifact(t, functionZip(t)))
	locked := newRegistry(t, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
		})
	})
	repository = locked + strings.TrimPrefix(repository, host)

	err := stagePackageFor(t, functionWithPackage(t, repository, digest), t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "refused to let this machine read") || !strings.Contains(err.Error(), "docker login "+locked) {
		t.Fatalf("want a refusal naming the registry and the credentials read, got %v", err)
	}
}

func TestStagePackage_PullsNothing(t *testing.T) {
	// A registry that fails every request: reaching it fails the test.
	host := newRegistry(t, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Errorf("the registry was reached: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusInternalServerError)
		})
	})
	digest := "sha256:" + strings.Repeat("b", 64)
	unset := dynamicpb.NewMessage(packageKind(t))

	cases := map[string]Request{
		"a destroy":              {Target: functionWithPackage(t, host+"/acme/quote-pricer", digest), WorkDir: t.TempDir(), Destroy: true},
		"a spec with no package": {Target: unset, WorkDir: t.TempDir()},
	}
	for name, req := range cases {
		t.Run(name, func(t *testing.T) {
			if err := stage(context.Background(), req, nil); err != nil {
				t.Fatalf("stage: %v", err)
			}
			if _, err := os.Stat(filepath.Join(req.WorkDir, stagedpath.DirName)); !os.IsNotExist(err) {
				t.Errorf("%s created the staging folder", name)
			}
		})
	}
}

func TestPackageFieldPaths_ReadsTheType(t *testing.T) {
	got := packageFieldPaths(packageKind(t))
	if len(got) != 1 || got[0] != "spec.package" {
		t.Fatalf("packageFieldPaths = %v, want [spec.package]", got)
	}
}
