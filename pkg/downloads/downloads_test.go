package downloads

import (
	"testing"

	"github.com/plantonhq/planton/pkg/downloads/modulemanifest"
)

// These tests pin the R2 key shapes to what the release workflows upload
// (publish_blob.sh's module blobs, the Pulumi lane's source zips, release.yaml's
// per-engine module manifests). The expected
// strings are deliberate literals: if either side changes its shape, exactly
// one of the two must fail — that failure is the contract doing its job.
// Update the workflows and these literals together, never one alone.

func TestBuildModuleBlobURL(t *testing.T) {
	// One address per checksum, outside any release, with no extension: the
	// same bytes shipped by two releases are fetched from the same place.
	sum := "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
	want := "https://downloads.planton.ai/modules/blobs/sha256/" + sum
	if got := BuildModuleBlobURL(sum); got != want {
		t.Errorf("BuildModuleBlobURL() = %q, want %q", got, want)
	}
	if got := Host + "/" + ModuleBlobPrefix + sum; got != want {
		t.Errorf("Host + ModuleBlobPrefix = %q, want the blob URL %q", got, want)
	}
}

func TestBuildPulumiSourceDownloadURL(t *testing.T) {
	tests := []struct {
		name    string
		kindDir string
		release string
		want    string
	}{
		{
			name:    "canonical kind",
			kindDir: "AwsEcsService",
			release: "v0.3.50",
			want:    "https://downloads.planton.ai/releases/v0.3.50/modules/pulumi/awsecsservice/source.zip",
		},
		{
			// Source is platform-independent -- pin that the key carries no
			// platform segment.
			name:    "key carries no platform segment",
			kindDir: "AwsS3Bucket",
			release: "v0.4.0",
			want:    "https://downloads.planton.ai/releases/v0.4.0/modules/pulumi/awss3bucket/source.zip",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := BuildPulumiSourceDownloadURL(tt.kindDir, tt.release); got != tt.want {
				t.Errorf("BuildPulumiSourceDownloadURL() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestBuildDefinitionsDownloadURL(t *testing.T) {
	want := "https://downloads.planton.ai/releases/v0.4.0/definitions/definitions-manifest.json"
	if got := BuildDefinitionsDownloadURL("v0.4.0", "definitions-manifest.json"); got != want {
		t.Errorf("BuildDefinitionsDownloadURL() = %q, want %q", got, want)
	}
}

func TestBuildDefinitionsExplodedFileURL(t *testing.T) {
	want := "https://downloads.planton.ai/releases/v0.4.0/definitions/exploded/planton/references/chart-format.md"
	if got := BuildDefinitionsExplodedFileURL("v0.4.0", "planton", "references/chart-format.md"); got != want {
		t.Errorf("BuildDefinitionsExplodedFileURL() = %q, want %q", got, want)
	}
}

func TestBuildModuleManifestURL(t *testing.T) {
	// Each engine's manifest is the release's one record of its modules.
	for engine, want := range map[modulemanifest.Engine]string{
		modulemanifest.Terraform: "https://downloads.planton.ai/releases/v0.6.20/modules/terraform/manifest.json",
		modulemanifest.Pulumi:    "https://downloads.planton.ai/releases/v0.6.20/modules/pulumi/manifest.json",
	} {
		if got := BuildModuleManifestURL("v0.6.20", engine); got != want {
			t.Errorf("BuildModuleManifestURL(%s) = %q, want %q", engine, got, want)
		}
	}
}
