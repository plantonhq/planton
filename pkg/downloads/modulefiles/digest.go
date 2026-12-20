package modulefiles

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/plantonhq/planton/pkg/detzip"
	"github.com/plantonhq/planton/pkg/downloads/modulemanifest"
)

// TerraformArchive is the module.zip a runner executes for an
// OpenTofu/Terraform module. Entries are stored, not deflated, so the bytes
// do not move with the Go release that writes them.
func TerraformArchive(src Source, dir string) ([]byte, error) {
	entries, err := Executed(src, dir)
	if err != nil {
		return nil, err
	}
	return detzip.Bytes(entries, detzip.Store)
}

// TerraformDigest is the digest a release's terraform module manifest records
// for the module at dir: modulemanifest.Digest over its one artifact,
// module.zip.
func TerraformDigest(src Source, dir string) (string, error) {
	archive, err := TerraformArchive(src, dir)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(archive)
	return modulemanifest.Digest(map[string]string{
		modulemanifest.TerraformArtifact: hex.EncodeToString(sum[:]),
	}), nil
}
