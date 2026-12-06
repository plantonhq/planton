package pulumibinary

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/pkg/errors"
	"github.com/plantonhq/planton/internal/cli/cliprint"
	"github.com/plantonhq/planton/internal/cli/version"
	"github.com/plantonhq/planton/internal/cli/workspace"
	"github.com/plantonhq/planton/pkg/catalogkindreflect"
	"github.com/plantonhq/planton/pkg/downloads"
	"github.com/plantonhq/planton/pkg/downloads/modulefetch"
	"github.com/plantonhq/planton/pkg/downloads/modulemanifest"
	"github.com/plantonhq/planton/pkg/fileutil"
)

const (
	// PulumiDirName is the base directory name for all Pulumi-related files
	// All Pulumi files are stored under ~/.planton/pulumi/
	PulumiDirName = "pulumi"

	// BinariesSubDir is the subdirectory for cached binaries
	// Full path: ~/.planton/pulumi/binaries/{version}/
	BinariesSubDir = "binaries"

	// WorkspacesSubDir is the subdirectory for Pulumi workspaces
	// Full path: ~/.planton/pulumi/workspaces/{stack-fqdn}/
	WorkspacesSubDir = "workspaces"

	// BinaryPrefix is the prefix for locally cached Pulumi module binaries.
	BinaryPrefix = "pulumi-"
)

// GetPlatformSuffix returns the platform suffix for binary names based on the current OS and architecture.
// Examples: "linux_amd64", "linux_arm64", "darwin_arm64", "darwin_amd64", "windows_amd64"
func GetPlatformSuffix() string {
	return fmt.Sprintf("%s_%s", runtime.GOOS, runtime.GOARCH)
}

// GetPulumiBaseDir returns the base directory for all Pulumi-related files
// (~/.planton/pulumi/)
func GetPulumiBaseDir() (string, error) {
	workspaceDir, err := workspace.GetWorkspaceDir()
	if err != nil {
		return "", errors.Wrap(err, "failed to get workspace directory")
	}
	return filepath.Join(workspaceDir, PulumiDirName), nil
}

// GetBinaryCacheDir returns the path to the binary cache directory
// (~/.planton/pulumi/binaries/{version}/)
func GetBinaryCacheDir(releaseVersion string) (string, error) {
	pulumiBaseDir, err := GetPulumiBaseDir()
	if err != nil {
		return "", err
	}

	// Normalize version for directory name
	versionDir := releaseVersion
	if versionDir == "" || versionDir == version.DefaultVersion {
		versionDir = "dev"
	}

	return filepath.Join(pulumiBaseDir, BinariesSubDir, versionDir), nil
}

// GetBinaryPath returns the expected path for a cached binary
func GetBinaryPath(kindName, releaseVersion string) (string, error) {
	cacheDir, err := GetBinaryCacheDir(releaseVersion)
	if err != nil {
		return "", err
	}

	binaryName := BuildBinaryName(kindName)
	return filepath.Join(cacheDir, binaryName), nil
}

// BuildBinaryName constructs the platform-specific binary filename for a kind.
// The binary name includes the platform suffix based on the current OS and architecture.
// Examples:
//   - Linux:   "AwsEcsService" -> "pulumi-awsecsservice_linux_amd64"
//   - macOS:   "AwsEcsService" -> "pulumi-awsecsservice_darwin_arm64"
//   - Windows: "AwsEcsService" -> "pulumi-awsecsservice_windows_amd64.exe"
func BuildBinaryName(kindName string) string {
	baseName := BinaryPrefix + strings.ToLower(kindName)
	suffix := GetPlatformSuffix()

	if runtime.GOOS == "windows" {
		return fmt.Sprintf("%s_%s.exe", baseName, suffix)
	}
	return fmt.Sprintf("%s_%s", baseName, suffix)
}

// fetcher reads release manifests and stored module artifacts for this
// process; it remembers every manifest it proved.
var fetcher = modulefetch.New("planton-cli")

// NotPublishedError is a release whose Pulumi manifest lists no binary of a
// kind for this platform: the release does not ship it.
type NotPublishedError struct {
	Kind, Release, Artifact string
}

func (e *NotPublishedError) Error() string {
	return fmt.Sprintf("release %s publishes no %s Pulumi module for %s", e.Release, e.Kind, e.Artifact)
}

// PublishedChecksum is the sha256 the release's Pulumi manifest lists for
// this platform's binary of kindName, which is also where the binary is
// stored. A release that does not ship it is a *NotPublishedError; a release
// with no Pulumi manifest is a *modulefetch.NotFoundError; one from before
// module artifacts were stored by checksum is an older
// *modulemanifest.FormatError (modulefetch.IsOlderFormat).
func PublishedChecksum(ctx context.Context, kindName, releaseVersion string) (string, error) {
	// Resolve the kind first: an unknown kind fails plainly here, not as a
	// module the release seems not to ship.
	dir, err := catalogkindreflect.ModuleDir(kindName, modulemanifest.Pulumi.ModuleDirName())
	if err != nil {
		return "", errors.Wrapf(err, "cannot find the %s pulumi module", kindName)
	}
	manifest, err := fetcher.Manifest(ctx, releaseVersion, modulemanifest.Pulumi)
	if err != nil {
		return "", err
	}
	artifact := modulemanifest.PulumiArtifact(GetPlatformSuffix())
	sum, listed := manifest.Modules[dir].Artifacts[artifact]
	if !listed {
		return "", &NotPublishedError{Kind: kindName, Release: releaseVersion, Artifact: artifact}
	}
	return sum, nil
}

// IsBinaryCached checks if a binary is already cached
func IsBinaryCached(kindName, releaseVersion string) (bool, error) {
	binaryPath, err := GetBinaryPath(kindName, releaseVersion)
	if err != nil {
		return false, err
	}

	exists, err := fileutil.IsExists(binaryPath)
	if err != nil {
		return false, errors.Wrapf(err, "failed to check if binary exists at %s", binaryPath)
	}

	if !exists {
		return false, nil
	}

	// Verify it's executable
	info, err := os.Stat(binaryPath)
	if err != nil {
		return false, errors.Wrapf(err, "failed to stat binary at %s", binaryPath)
	}

	// Check if file has execute permission
	return info.Mode()&0111 != 0, nil
}

// EnsureBinary ensures the binary for a kind is downloaded and cached, and
// returns its path. releaseVersion is the catalog release whose manifest
// names the binary (the CLI's own release, or --module-version). A cached
// binary was verified when it was downloaded, so reusing it needs no network.
func EnsureBinary(kindName, releaseVersion string) (string, error) {
	cached, err := IsBinaryCached(kindName, releaseVersion)
	if err != nil {
		return "", errors.Wrap(err, "failed to check binary cache")
	}

	binaryPath, err := GetBinaryPath(kindName, releaseVersion)
	if err != nil {
		return "", err
	}

	if cached {
		cliprint.PrintSuccess(fmt.Sprintf("Using cached module: %s", kindName))
		return binaryPath, nil
	}

	cliprint.PrintStep(fmt.Sprintf("Downloading Pulumi module: %s...", kindName))
	if err := DownloadBinary(kindName, releaseVersion); err != nil {
		return "", errors.Wrapf(err, "failed to download binary for %s", kindName)
	}

	cliprint.PrintSuccess(fmt.Sprintf("Module downloaded: %s", kindName))
	return binaryPath, nil
}

// DownloadBinary downloads this platform's binary of a kind into the cache:
// the bytes the release's Pulumi manifest lists, from where they are stored,
// kept only when they hash to the published checksum. Bytes that don't match
// are a *modulefetch.ChecksumMismatchError, and nothing is written.
func DownloadBinary(kindName, releaseVersion string) error {
	ctx := context.Background()
	sum, err := PublishedChecksum(ctx, kindName, releaseVersion)
	if err != nil {
		return err
	}
	binaryPath, err := GetBinaryPath(kindName, releaseVersion)
	if err != nil {
		return err
	}
	cliprint.PrintInfo(fmt.Sprintf("Downloading from: %s", downloads.BuildModuleBlobURL(sum)))
	return fetcher.DownloadGzip(ctx, sum, binaryPath)
}

// GetCurrentCLIVersion returns the current CLI version, falling back to "dev" if not set
func GetCurrentCLIVersion() string {
	if version.Version == "" || version.Version == version.DefaultVersion {
		return "dev"
	}
	return version.Version
}

// IsDevVersion checks if the current CLI is a development version
func IsDevVersion() bool {
	return version.Version == "" || version.Version == version.DefaultVersion
}
