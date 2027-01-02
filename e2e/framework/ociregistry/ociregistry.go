// Package ociregistry gives e2e lanes the two registry operations a kind that
// takes an OciPackage needs: a keychain that reads the test account's ECR
// with the harness's own AWS credentials, and a push of a folder as a
// single-layer zip artifact (what `oras push <repository>:<tag> function.zip`
// writes). A scenario's setup script pushes its package into a fixture-owned
// ECR repository with cmd/ocipush, and the lane stages it with Keychain, the
// same pull a CLI user's `docker login` or the platform's registry connection
// answers.
//
// Both use the harness's own credentials, never a prove run's declared lane
// identity: that identity holds only the kind's permissions, which must not
// gain ECR reads the platform's deploy identity never needs.
package ociregistry

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ecr"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/name"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	"github.com/google/go-containerregistry/pkg/v1/static"
	"github.com/google/go-containerregistry/pkg/v1/types"
	"github.com/pkg/errors"
)

// ecrHost matches a private ECR registry host and captures its Region.
var ecrHost = regexp.MustCompile(`^[0-9]{12}\.dkr\.ecr\.([a-z0-9-]+)\.amazonaws\.com$`)

// Keychain answers a private ECR registry with an authorization token the
// harness's own AWS credentials obtain, and every other registry with the
// machine's Docker configuration.
func Keychain(ctx context.Context) authn.Keychain {
	return authn.NewMultiKeychain(ecrKeychain{ctx: ctx}, authn.DefaultKeychain)
}

type ecrKeychain struct{ ctx context.Context }

func (k ecrKeychain) Resolve(resource authn.Resource) (authn.Authenticator, error) {
	match := ecrHost.FindStringSubmatch(resource.RegistryStr())
	if match == nil {
		return authn.Anonymous, nil
	}
	username, password, err := ecrToken(k.ctx, match[1])
	if err != nil {
		return nil, err
	}
	return authn.FromConfig(authn.AuthConfig{Username: username, Password: password}), nil
}

// ecrToken exchanges the harness's AWS credentials for an ECR authorization
// token in region, decoded into its user and password.
func ecrToken(ctx context.Context, region string) (string, string, error) {
	cfg, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(region))
	if err != nil {
		return "", "", errors.Wrap(err, "failed to load the harness's AWS credentials")
	}
	out, err := ecr.NewFromConfig(cfg).GetAuthorizationToken(ctx, &ecr.GetAuthorizationTokenInput{})
	if err != nil {
		return "", "", errors.Wrapf(err, "failed to get an ECR authorization token in %s", region)
	}
	if len(out.AuthorizationData) == 0 {
		return "", "", errors.Errorf("ECR returned no authorization token in %s", region)
	}
	decoded, err := base64.StdEncoding.DecodeString(aws.ToString(out.AuthorizationData[0].AuthorizationToken))
	if err != nil {
		return "", "", errors.Wrap(err, "failed to decode the ECR authorization token")
	}
	user, password, ok := strings.Cut(string(decoded), ":")
	if !ok {
		return "", "", errors.New("the ECR authorization token is not user:password")
	}
	return user, password, nil
}

// ECRRepository is the URI of a repository in the harness account's private
// ECR registry in region.
func ECRRepository(ctx context.Context, region, repositoryName string) (string, error) {
	cfg, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(region))
	if err != nil {
		return "", errors.Wrap(err, "failed to load the harness's AWS credentials")
	}
	identity, err := sts.NewFromConfig(cfg).GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		return "", errors.Wrap(err, "failed to read the harness's AWS account")
	}
	return aws.ToString(identity.Account) + ".dkr.ecr." + region + ".amazonaws.com/" + repositoryName, nil
}

// emptyConfig is the OCI empty descriptor's content: the two bytes "{}" a
// registry expects behind the application/vnd.oci.empty.v1+json config media
// type (Amazon ECR refuses a manifest whose empty config holds anything else).
var emptyConfig = []byte("{}")

// PushDir zips dir (its files at their relative paths, with fixed timestamps,
// so the same files make the same zip) and pushes it to repository:tag as the
// single-layer artifact `oras push <repository>:<tag> function.zip` writes --
// an OCI image manifest with an artifact type, the empty config and one layer
// titled function.zip -- returning the manifest digest a kind's OciPackage
// names.
func PushDir(ctx context.Context, repository, tag, dir string, keychain authn.Keychain) (string, error) {
	archive, err := zipDir(dir)
	if err != nil {
		return "", err
	}
	ref, err := name.NewTag(repository + ":" + tag)
	if err != nil {
		return "", errors.Wrapf(err, "%s:%s is not a registry reference", repository, tag)
	}
	options := []remote.Option{remote.WithAuthFromKeychain(keychain), remote.WithContext(ctx)}

	layer := static.NewLayer(archive, "application/zip")
	config := static.NewLayer(emptyConfig, emptyConfigMediaType)
	for _, blob := range []v1.Layer{layer, config} {
		if err := remote.WriteLayer(ref.Context(), blob, options...); err != nil {
			return "", errors.Wrapf(err, "failed to push the package's blobs to %s", ref.Context())
		}
	}
	manifest, err := artifactManifest(layer, config)
	if err != nil {
		return "", err
	}
	if err := remote.Put(ref, manifest, options...); err != nil {
		return "", errors.Wrapf(err, "failed to push the package to %s", ref)
	}
	digest, _, err := v1.SHA256(bytes.NewReader(manifest.raw))
	if err != nil {
		return "", errors.Wrap(err, "failed to read the pushed package's digest")
	}
	return digest.String(), nil
}

const (
	emptyConfigMediaType = types.MediaType("application/vnd.oci.empty.v1+json")
	// unknownArtifactType is the artifact type oras writes when none is given.
	unknownArtifactType = "application/vnd.unknown.artifact.v1"
)

// rawManifest is a manifest pushed as its exact bytes.
type rawManifest struct {
	raw       []byte
	mediaType types.MediaType
}

func (m rawManifest) RawManifest() ([]byte, error)        { return m.raw, nil }
func (m rawManifest) MediaType() (types.MediaType, error) { return m.mediaType, nil }

// artifactManifest is the OCI image manifest of a one-file artifact.
func artifactManifest(layer, config v1.Layer) (rawManifest, error) {
	describe := func(l v1.Layer) (map[string]interface{}, error) {
		digest, err := l.Digest()
		if err != nil {
			return nil, err
		}
		size, err := l.Size()
		if err != nil {
			return nil, err
		}
		mediaType, err := l.MediaType()
		if err != nil {
			return nil, err
		}
		return map[string]interface{}{"mediaType": string(mediaType), "digest": digest.String(), "size": size}, nil
	}
	configDescriptor, err := describe(config)
	if err != nil {
		return rawManifest{}, errors.Wrap(err, "failed to describe the package's config")
	}
	layerDescriptor, err := describe(layer)
	if err != nil {
		return rawManifest{}, errors.Wrap(err, "failed to describe the package")
	}
	layerDescriptor["annotations"] = map[string]string{"org.opencontainers.image.title": "function.zip"}
	raw, err := json.Marshal(map[string]interface{}{
		"schemaVersion": 2,
		"mediaType":     string(types.OCIManifestSchema1),
		"artifactType":  unknownArtifactType,
		"config":        configDescriptor,
		"layers":        []interface{}{layerDescriptor},
	})
	if err != nil {
		return rawManifest{}, errors.Wrap(err, "failed to write the package's manifest")
	}
	return rawManifest{raw: raw, mediaType: types.OCIManifestSchema1}, nil
}

func zipDir(dir string) ([]byte, error) {
	var paths []string
	if err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		paths = append(paths, path)
		return nil
	}); err != nil {
		return nil, errors.Wrapf(err, "failed to read %s", dir)
	}
	if len(paths) == 0 {
		return nil, errors.Errorf("%s holds no files to package", dir)
	}
	sort.Strings(paths)
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, path := range paths {
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return nil, err
		}
		contents, err := os.ReadFile(path)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to read %s", path)
		}
		header := &zip.FileHeader{Name: filepath.ToSlash(rel), Method: zip.Deflate, Modified: time.Unix(0, 0).UTC()}
		header.SetMode(0o644)
		f, err := w.CreateHeader(header)
		if err != nil {
			return nil, err
		}
		if _, err := f.Write(contents); err != nil {
			return nil, err
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
