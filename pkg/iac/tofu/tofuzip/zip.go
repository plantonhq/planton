package tofuzip

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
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
	// TerraformDirName is the base directory name for all Terraform-related files
	// All Terraform files are stored under ~/.planton/terraform/
	TerraformDirName = "terraform"

	// ModulesSubDir is the subdirectory for cached modules
	// Full path: ~/.planton/terraform/modules/{version}/
	ModulesSubDir = "modules"
)

// GetTerraformBaseDir returns the base directory for all Terraform-related files
// (~/.planton/terraform/)
func GetTerraformBaseDir() (string, error) {
	workspaceDir, err := workspace.GetWorkspaceDir()
	if err != nil {
		return "", errors.Wrap(err, "failed to get workspace directory")
	}
	return filepath.Join(workspaceDir, TerraformDirName), nil
}

// GetModuleCacheDir returns the path to the module cache directory
// (~/.planton/terraform/modules/{version}/)
func GetModuleCacheDir(releaseVersion string) (string, error) {
	terraformBaseDir, err := GetTerraformBaseDir()
	if err != nil {
		return "", err
	}

	// Normalize version for directory name
	versionDir := releaseVersion
	if versionDir == "" || versionDir == version.DefaultVersion {
		versionDir = "dev"
	}

	return filepath.Join(terraformBaseDir, ModulesSubDir, versionDir), nil
}

// GetModulePath returns the expected path for a cached module folder
// (~/.planton/terraform/modules/{version}/{kind}/)
func GetModulePath(kindName, releaseVersion string) (string, error) {
	cacheDir, err := GetModuleCacheDir(releaseVersion)
	if err != nil {
		return "", err
	}

	// Module folder name is lowercase kind name
	moduleFolderName := strings.ToLower(kindName)
	return filepath.Join(cacheDir, moduleFolderName), nil
}

// fetcher reads release manifests and stored module artifacts for this
// process; it remembers every manifest it proved.
var fetcher = modulefetch.New("planton-cli")

// NotPublishedError is a release whose OpenTofu manifest lists no module for
// a kind: the release does not ship it.
type NotPublishedError struct {
	Kind, Release string
}

func (e *NotPublishedError) Error() string {
	return fmt.Sprintf("release %s publishes no %s OpenTofu module", e.Release, e.Kind)
}

// PublishedChecksum is the sha256 the release's OpenTofu manifest lists for
// kindName's module zip, which is also where the zip is stored. A release
// that does not ship it is a *NotPublishedError; a release with no OpenTofu
// manifest is a *modulefetch.NotFoundError; one from before module artifacts
// were stored by checksum is an older *modulemanifest.FormatError
// (modulefetch.IsOlderFormat).
func PublishedChecksum(ctx context.Context, kindName, releaseVersion string) (string, error) {
	// Resolve the kind first: an unknown kind fails plainly here, not as a
	// module the release seems not to ship.
	dir, err := catalogkindreflect.ModuleDir(kindName, modulemanifest.Terraform.ModuleDirName())
	if err != nil {
		return "", errors.Wrapf(err, "cannot find the %s terraform module", kindName)
	}
	manifest, err := fetcher.Manifest(ctx, releaseVersion, modulemanifest.Terraform)
	if err != nil {
		return "", err
	}
	sum, listed := manifest.Modules[dir].Artifacts[modulemanifest.TerraformArtifact]
	if !listed {
		return "", &NotPublishedError{Kind: kindName, Release: releaseVersion}
	}
	return sum, nil
}

// IsModuleCached checks if a module is already cached and has .tf files
func IsModuleCached(kindName, releaseVersion string) (bool, error) {
	modulePath, err := GetModulePath(kindName, releaseVersion)
	if err != nil {
		return false, err
	}

	// Check if directory exists
	if !fileutil.IsDirExists(modulePath) {
		return false, nil
	}

	// Verify it has .tf files
	entries, err := os.ReadDir(modulePath)
	if err != nil {
		return false, errors.Wrapf(err, "failed to read module directory at %s", modulePath)
	}

	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".tf") {
			return true, nil
		}
	}

	return false, nil
}

// EnsureModule ensures the module for a kind is downloaded and cached, and
// returns the path to its folder. releaseVersion is the catalog release whose
// manifest names the module (the CLI's own release, or --module-version). A
// cached module was verified when it was downloaded, so reusing it needs no
// network.
func EnsureModule(kindName, releaseVersion string) (string, error) {
	cached, err := IsModuleCached(kindName, releaseVersion)
	if err != nil {
		return "", errors.Wrap(err, "failed to check module cache")
	}

	modulePath, err := GetModulePath(kindName, releaseVersion)
	if err != nil {
		return "", err
	}

	if cached {
		cliprint.PrintSuccess(fmt.Sprintf("Using cached module: %s", filepath.Base(modulePath)))
		return modulePath, nil
	}

	cliprint.PrintStep(fmt.Sprintf("Downloading Terraform module for %s...", kindName))
	if err := DownloadAndExtractZip(kindName, releaseVersion); err != nil {
		return "", errors.Wrapf(err, "failed to download module for %s", kindName)
	}

	cliprint.PrintSuccess(fmt.Sprintf("Module downloaded: %s", filepath.Base(modulePath)))
	return modulePath, nil
}

// DownloadAndExtractZip downloads a kind's module zip into the cache: the
// bytes the release's OpenTofu manifest lists, from where they are stored,
// extracted only when they hash to the published checksum. Bytes that don't
// match are a *modulefetch.ChecksumMismatchError, and nothing is extracted.
func DownloadAndExtractZip(kindName, releaseVersion string) error {
	ctx := context.Background()
	sum, err := PublishedChecksum(ctx, kindName, releaseVersion)
	if err != nil {
		return err
	}
	modulePath, err := GetModulePath(kindName, releaseVersion)
	if err != nil {
		return err
	}
	cliprint.PrintInfo(fmt.Sprintf("Downloading from: %s", downloads.BuildModuleBlobURL(sum)))
	return fetcher.DownloadZip(ctx, sum, modulePath)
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

// CanUseZipMode checks if we can use zip download mode.
// Returns false for dev builds (where zips don't exist in releases).
func CanUseZipMode() bool {
	return !IsDevVersion()
}
