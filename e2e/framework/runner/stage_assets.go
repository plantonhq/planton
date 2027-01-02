package runner

import (
	"context"
	"fmt"
	"os"

	"github.com/pkg/errors"

	"github.com/plantonhq/planton/e2e/framework/ociregistry"
	"github.com/plantonhq/planton/e2e/framework/provider"
	"github.com/plantonhq/planton/internal/manifest"
	"github.com/plantonhq/planton/pkg/iac/stagedassets"
)

// stageAssets places the files the manifest's spec names (an OciPackage, a
// Worker's R2 assets) in the engine's working directory before the engine
// reads the configuration, exactly as the CLI's engine entry points and the
// platform's runner do: the lanes call tofu and pulumi directly, so without
// this a package-sourced scenario would deploy a path that holds nothing. The
// OpenTofu lane stages into its work dir, which every later phase reuses
// (deploy, the second act, import, destroy); the Pulumi lane runs in the
// kind's own module folder, whose .planton-assets/ is gitignored.
//
// A package is pulled with the harness's own registry credentials
// (ociregistry.Keychain), never the lane identity's. The R2 pair is read from
// the environment the engine runs with.
func stageAssets(tc *provider.KindTestContext, manifestPath string, engineEnv map[string]string) error {
	target, err := manifest.LoadManifest(manifestPath)
	if err != nil {
		return errors.Wrapf(err, "failed to load %s to stage its files", manifestPath)
	}
	workDir := tc.ModuleDir
	if tc.Engine == "terraform" {
		workDir = tc.TerraformWorkDir
	}
	env := os.Environ()
	for key, value := range engineEnv {
		env = append(env, fmt.Sprintf("%s=%s", key, value))
	}
	ctx := context.Background()
	return stagedassets.Stage(ctx, stagedassets.Request{
		Target:   target,
		WorkDir:  workDir,
		R2:       stagedassets.R2FromEnv(env),
		Keychain: ociregistry.Keychain(ctx),
	})
}
