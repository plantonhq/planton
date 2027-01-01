package stagedassets

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/name"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	"github.com/google/go-containerregistry/pkg/v1/remote/transport"
	"github.com/google/go-containerregistry/pkg/v1/types"
	"github.com/pkg/errors"
	"github.com/plantonhq/planton/pkg/iac/stagedassets/stagedpath"
	ocipackagev1 "github.com/plantonhq/planton/shared/ocipackage/v1"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// A kind takes a code package where its provider takes a local file by
// declaring a field of type OciPackage (a Lambda function's spec.package, a
// Function App's spec.package). The package is one file pushed to a registry
// as a single-layer artifact (`oras push <repository>:<tag> function.zip`), so
// staging pulls that one layer, checks it is the zip the provider expects, and
// writes it where stagedpath.PackagePath names it. A kind declares at most one
// package (held for every kind by TestEveryKindDeclaresAtMostOnePackage).

// ociPackageName is the full name of the message a package field carries.
var ociPackageName = (&ocipackagev1.OciPackage{}).ProtoReflect().Descriptor().FullName()

// zipSignatures are the first bytes of a zip archive: a local file header, or
// the end-of-central-directory record of an empty archive.
var zipSignatures = [][]byte{[]byte("PK\x03\x04"), []byte("PK\x05\x06")}

// stagePackage pulls the OCI package the target declares, if it sets one, into
// <WorkDir>/.planton-assets/package-<hex>.zip. A destroy pulls nothing.
func stagePackage(ctx context.Context, req Request) error {
	if req.Destroy || req.Target == nil {
		return nil
	}
	pkg, field := findPackage(req.Target.ProtoReflect(), "")
	if pkg == nil {
		return nil
	}
	if pkg.GetRepository() == "" || pkg.GetDigest() == "" {
		return errors.Errorf("%s names no package: give both its repository and its digest", field)
	}
	keychain := req.Keychain
	if keychain == nil {
		keychain = authn.DefaultKeychain
	}
	return pull(ctx, pkg, field, keychain, filepath.Join(req.WorkDir, stagedpath.DirName))
}

// findPackage returns the OciPackage the message sets, walking singular
// message fields only, and the field's path for messages ("spec.package").
func findPackage(m protoreflect.Message, prefix string) (*ocipackagev1.OciPackage, string) {
	fields := m.Descriptor().Fields()
	for i := 0; i < fields.Len(); i++ {
		fd := fields.Get(i)
		if fd.Kind() != protoreflect.MessageKind || fd.IsList() || fd.IsMap() || !m.Has(fd) {
			continue
		}
		path := prefix + string(fd.Name())
		value := m.Get(fd).Message()
		if fd.Message().FullName() == ociPackageName {
			pkg, ok := value.Interface().(*ocipackagev1.OciPackage)
			if !ok {
				// A dynamic message (a kind read without its Go type) still
				// carries the two fields by name.
				pkg = &ocipackagev1.OciPackage{
					Repository: value.Get(fd.Message().Fields().ByName("repository")).String(),
					Digest:     value.Get(fd.Message().Fields().ByName("digest")).String(),
				}
			}
			return pkg, path
		}
		if pkg, at := findPackage(value, path+"."); pkg != nil {
			return pkg, at
		}
	}
	return nil, ""
}

// packageFieldPaths lists every OciPackage field a message type declares,
// through singular, repeated and map-valued message fields alike, each as its
// path ("spec.package"; a repeated or map step is written "[]"). It reads the
// type, never a value, so a test can hold every kind to one package.
func packageFieldPaths(md protoreflect.MessageDescriptor) []string {
	var paths []string
	var walk func(md protoreflect.MessageDescriptor, prefix string, seen map[protoreflect.FullName]bool)
	walk = func(md protoreflect.MessageDescriptor, prefix string, seen map[protoreflect.FullName]bool) {
		if seen[md.FullName()] {
			return
		}
		seen[md.FullName()] = true
		defer delete(seen, md.FullName())
		fields := md.Fields()
		for i := 0; i < fields.Len(); i++ {
			fd := fields.Get(i)
			target := fd.Message()
			if fd.IsMap() {
				target = fd.MapValue().Message()
			}
			if target == nil {
				continue
			}
			path := prefix + string(fd.Name())
			if fd.IsList() || fd.IsMap() {
				path += "[]"
			}
			if target.FullName() == ociPackageName {
				paths = append(paths, path)
				continue
			}
			walk(target, path+".", seen)
		}
	}
	walk(md, "", map[protoreflect.FullName]bool{})
	return paths
}

// pull fetches the package's one layer and writes it to dir, replacing any
// package an earlier run left there.
func pull(ctx context.Context, pkg *ocipackagev1.OciPackage, field string, keychain authn.Keychain, dir string) error {
	at := pkg.GetRepository() + "@" + pkg.GetDigest()
	ref, err := name.NewDigest(at)
	if err != nil {
		return errors.Wrapf(err, "%s does not name a package: %s is not a registry repository and digest", field, at)
	}
	desc, err := remote.Get(ref, remote.WithAuthFromKeychain(keychain), remote.WithContext(ctx))
	if err != nil {
		return explainRegistryRefusal(err, at, ref.RegistryStr())
	}
	if desc.MediaType.IsIndex() {
		return errors.Errorf("%s is a multi-platform container image, not a code package: "+
			"push the zip itself as a single-layer artifact (oras push <repository>:<tag> function.zip) and name its digest in %s", at, field)
	}
	image, err := desc.Image()
	if err != nil {
		return errors.Wrapf(err, "failed to read the manifest of %s", at)
	}
	manifest, err := image.Manifest()
	if err != nil {
		return errors.Wrapf(err, "failed to read the manifest of %s", at)
	}
	if isImageConfig(manifest.Config.MediaType) {
		return errors.Errorf("%s is a container image, not a code package: %s takes one zip pushed as a single-layer artifact "+
			"(oras push <repository>:<tag> function.zip), and a container image belongs in the kind's image field", at, field)
	}
	if len(manifest.Layers) != 1 {
		return errors.Errorf("%s holds %d files, and a code package is exactly one: push the zip alone "+
			"(oras push <repository>:<tag> function.zip)", at, len(manifest.Layers))
	}
	layers, err := image.Layers()
	if err != nil {
		return errors.Wrapf(err, "failed to read the layers of %s", at)
	}
	return writePackage(layers[0], manifest.Layers[0], pkg.GetDigest(), at, dir)
}

// writePackage streams the layer into a temporary file beside its final name,
// checks its digest and that it is a zip, and moves it into place.
func writePackage(layer v1.Layer, want v1.Descriptor, digest, at, dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return errors.Wrapf(err, "failed to create %s", dir)
	}
	if err := clearPackages(dir); err != nil {
		return err
	}
	body, err := layer.Compressed()
	if err != nil {
		return errors.Wrapf(err, "failed to download %s", at)
	}
	defer body.Close()

	dest := filepath.Join(dir, stagedpath.PackageFileName(digest))
	partial, err := os.CreateTemp(dir, ".package-*.partial")
	if err != nil {
		return errors.Wrapf(err, "failed to create a file in %s", dir)
	}
	defer os.Remove(partial.Name())

	hash := sha256.New()
	head := &prefixRecorder{limit: 4}
	size, err := io.Copy(io.MultiWriter(partial, hash, head), body)
	if closeErr := partial.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return errors.Wrapf(err, "failed to download %s", at)
	}
	if got := "sha256:" + hex.EncodeToString(hash.Sum(nil)); got != want.Digest.String() {
		return errors.Errorf("the file %s holds does not match its manifest (%s, expected %s): push the package again", at, got, want.Digest)
	}
	if !isZip(head.bytes) {
		return errors.Errorf("%s holds a file that is not a zip archive (media type %s): a code package is the zip the provider uploads, "+
			"pushed as a single-layer artifact (oras push <repository>:<tag> function.zip)", at, want.MediaType)
	}
	if err := os.Rename(partial.Name(), dest); err != nil {
		return errors.Wrapf(err, "failed to move the package into %s", dest)
	}
	fmt.Printf("staged the package %s (%s) into %s\n", at, humanSize(size), filepath.Join(stagedpath.DirName, filepath.Base(dest)))
	return nil
}

// clearPackages removes the packages an earlier run staged, so the folder only
// ever holds the package this run deploys.
func clearPackages(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return errors.Wrapf(err, "failed to read %s", dir)
	}
	for _, entry := range entries {
		if !entry.IsDir() && stagedpath.IsPackageFile(entry.Name()) {
			if err := os.Remove(filepath.Join(dir, entry.Name())); err != nil {
				return errors.Wrapf(err, "failed to remove the earlier package %s", entry.Name())
			}
		}
	}
	return nil
}

// explainRegistryRefusal turns a registry's refusal into what it means for the
// person deploying: not found, or not allowed with the credentials staging read.
func explainRegistryRefusal(err error, at, registry string) error {
	var terr *transport.Error
	if errors.As(err, &terr) {
		for _, d := range terr.Errors {
			switch d.Code {
			case transport.ManifestUnknownErrorCode, transport.NameUnknownErrorCode:
				return errors.Errorf("%s was not found in its registry: check the repository and the digest the push printed", at)
			case transport.UnauthorizedErrorCode, transport.DeniedErrorCode:
				return deniedError(at, registry)
			}
		}
		switch terr.StatusCode {
		case 401, 403:
			return deniedError(at, registry)
		case 404:
			return errors.Errorf("%s was not found in its registry: check the repository and the digest the push printed", at)
		}
	}
	return errors.Wrapf(err, "failed to read %s from its registry", at)
}

func deniedError(at, registry string) error {
	return errors.Errorf("%s refused to let this machine read %s: staging reads this machine's registry credentials "+
		"(docker login %s, or a credential helper) or, on the platform, the registry connection the service names", registry, at, registry)
}

// isImageConfig reports whether a manifest's config is a container image's,
// which a code package's never is (oras writes an empty or artifact config).
func isImageConfig(mt types.MediaType) bool {
	return mt == types.OCIConfigJSON || mt == types.DockerConfigJSON
}

func isZip(head []byte) bool {
	for _, signature := range zipSignatures {
		if bytes.HasPrefix(head, signature) {
			return true
		}
	}
	return false
}

// prefixRecorder keeps the first limit bytes written to it.
type prefixRecorder struct {
	limit int
	bytes []byte
}

func (p *prefixRecorder) Write(b []byte) (int, error) {
	if room := p.limit - len(p.bytes); room > 0 {
		if room > len(b) {
			room = len(b)
		}
		p.bytes = append(p.bytes, b[:room]...)
	}
	return len(b), nil
}

func humanSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	value, suffix := float64(n), []string{"KB", "MB", "GB"}
	i := -1
	for value >= unit && i < len(suffix)-1 {
		value /= unit
		i++
	}
	return strings.TrimSuffix(fmt.Sprintf("%.1f", value), ".0") + " " + suffix[i]
}
