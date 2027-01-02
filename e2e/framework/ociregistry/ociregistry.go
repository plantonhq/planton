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
	"github.com/google/go-containerregistry/pkg/v1/empty"
	"github.com/google/go-containerregistry/pkg/v1/mutate"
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

// PushDir zips dir (its files at their relative paths, with fixed timestamps,
// so the same files make the same zip) and pushes it to repository:tag as a
// single-layer artifact, returning the manifest digest a kind's OciPackage
// names.
func PushDir(ctx context.Context, repository, tag, dir string, keychain authn.Keychain) (string, error) {
	archive, err := zipDir(dir)
	if err != nil {
		return "", err
	}
	image := mutate.MediaType(empty.Image, types.OCIManifestSchema1)
	image = mutate.ConfigMediaType(image, "application/vnd.oci.empty.v1+json")
	image, err = mutate.AppendLayers(image, static.NewLayer(archive, "application/zip"))
	if err != nil {
		return "", errors.Wrap(err, "failed to build the package artifact")
	}
	ref, err := name.NewTag(repository + ":" + tag)
	if err != nil {
		return "", errors.Wrapf(err, "%s:%s is not a registry reference", repository, tag)
	}
	if err := remote.Write(ref, image, remote.WithAuthFromKeychain(keychain), remote.WithContext(ctx)); err != nil {
		return "", errors.Wrapf(err, "failed to push the package to %s", ref)
	}
	digest, err := image.Digest()
	if err != nil {
		return "", errors.Wrap(err, "failed to read the pushed package's digest")
	}
	return digest.String(), nil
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
