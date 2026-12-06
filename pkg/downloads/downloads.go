package downloads

import (
	"fmt"
	"strings"

	"github.com/plantonhq/planton/pkg/downloads/modulemanifest"
)

const (
	// Host serves every Planton artifact download, from Cloudflare R2. CLI
	// binaries are the exception: they stay on GitHub Releases via GoReleaser.
	Host = "https://downloads.planton.ai"

	// BaseURL is the root of the per-release artifacts: a release's module
	// manifests and module sources, its content zips and its definitions.
	BaseURL = Host + "/releases"

	// ModuleBlobPrefix is the key prefix module artifacts are stored under,
	// each once, at the sha256 of its bytes. It sits outside releases/
	// because a stored artifact belongs to every release whose manifest
	// names it, not to one.
	ModuleBlobPrefix = "modules/blobs/sha256/"
)

// This package is pure URL grammar: every function composes the R2 key shapes
// that the release workflows upload (release.terraform-modules.yaml,
// release.pulumi-modules.yaml, and the per-engine module manifests release.yaml
// publishes as each of those finishes). The two sides MUST stay in lockstep: a
// shape change on one side without the other turns every fetch into a 404.
// The unit tests in this package pin the shapes, and the release lanes probe
// what they upload, so drift surfaces in CI rather than in the field.
//
// A module artifact has no per-release address. A release's module manifest
// (BuildModuleManifestURL) lists the sha256 of every artifact it ships, and
// the artifact is fetched from BuildModuleBlobURL of that sha256 -- the same
// address for every release that ships the same bytes (package modulefetch
// does both steps and checks the bytes). Module sources are the one
// per-release module file: they are what a person ejects, nothing executes
// them, and they are keyed per kind, since a kind has exactly one live module
// set however many API versions it serves.

// BuildModuleBlobURL constructs the R2 download URL of a stored module
// artifact, from the sha256 its release's manifest lists for it. The address
// carries no file extension: the checksum is the artifact's whole identity,
// and the manifest's artifact name says what the bytes are.
//
// URL format: https://downloads.planton.ai/modules/blobs/sha256/{sha256}
//
// Examples:
//
//	BuildModuleBlobURL("9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08")
//	  -> https://downloads.planton.ai/modules/blobs/sha256/9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08
func BuildModuleBlobURL(sha256 string) string {
	return fmt.Sprintf("%s/%s%s", Host, ModuleBlobPrefix, sha256)
}

// BuildPulumiSourceDownloadURL constructs the R2 download URL for a Pulumi
// kind's source zip: the module's Go source tree, as opposed to the compiled
// per-platform binaries its release's manifest lists. Source is
// platform-independent, so the key carries no platform segment.
//
// URL format: https://downloads.planton.ai/releases/{version}/modules/pulumi/{kind}/source.zip
//
// Examples:
//
//	BuildPulumiSourceDownloadURL("AwsEcsService", "v0.3.50")
//	  -> https://downloads.planton.ai/releases/v0.3.50/modules/pulumi/awsecsservice/source.zip
func BuildPulumiSourceDownloadURL(kindDir, releaseVersion string) string {
	return fmt.Sprintf("%s/%s/modules/pulumi/%s/source.zip", BaseURL, releaseVersion, strings.ToLower(kindDir))
}

// BuildModuleManifestURL constructs the R2 download URL for a release's
// module manifest for one engine: that engine's every platform module, with
// its published artifact checksums and digest (see package modulemanifest).
// The release publishes it once that engine's lane has stored every module,
// so its presence means the engine's modules are complete -- whatever the
// other engine's lane is still doing.
//
// URL format: https://downloads.planton.ai/releases/{version}/modules/{engine}/manifest.json
//
// Examples:
//
//	BuildModuleManifestURL("v0.6.20", modulemanifest.Terraform)
//	  -> https://downloads.planton.ai/releases/v0.6.20/modules/terraform/manifest.json
func BuildModuleManifestURL(releaseVersion string, engine modulemanifest.Engine) string {
	return fmt.Sprintf("%s/%s/modules/%s/%s", BaseURL, releaseVersion, engine, modulemanifest.FileName)
}

// BuildDefinitionsDownloadURL constructs the R2 download URL for a file in
// a definitions release (the skill/agent content packaged by
// pkg/skills/defspack: per-skill zips, agent instruction files, and the
// definitions-manifest.json that indexes them with checksums).
//
// URL format: https://downloads.planton.ai/releases/{version}/definitions/{file}
//
// Examples:
//
//	BuildDefinitionsDownloadURL("v0.4.0", "definitions-manifest.json")
//	  -> https://downloads.planton.ai/releases/v0.4.0/definitions/definitions-manifest.json
//	BuildDefinitionsDownloadURL("v0.4.0", "skill-planton.zip")
//	  -> https://downloads.planton.ai/releases/v0.4.0/definitions/skill-planton.zip
func BuildDefinitionsDownloadURL(releaseVersion, file string) string {
	return fmt.Sprintf("%s/%s/definitions/%s", BaseURL, releaseVersion, file)
}

// BuildDefinitionsExplodedFileURL constructs the R2 download URL for one
// file of a skill's exploded layout -- the same bytes as the skill
// archive's entry, published individually so reading surfaces fetch one
// file per click instead of the whole archive. The release's
// definitions-browse.json lists every path this shape serves.
//
// URL format: https://downloads.planton.ai/releases/{version}/definitions/exploded/{skillSlug}/{path}
//
// Examples:
//
//	BuildDefinitionsExplodedFileURL("v0.4.0", "planton", "references/chart-format.md")
//	  -> https://downloads.planton.ai/releases/v0.4.0/definitions/exploded/planton/references/chart-format.md
func BuildDefinitionsExplodedFileURL(releaseVersion, skillSlug, path string) string {
	return fmt.Sprintf("%s/%s/definitions/exploded/%s/%s", BaseURL, releaseVersion, skillSlug, path)
}
