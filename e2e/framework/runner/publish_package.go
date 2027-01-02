package runner

import (
	"context"

	"github.com/pkg/errors"

	"github.com/plantonhq/planton/e2e/framework/provider"
	"github.com/plantonhq/planton/internal/manifest"
	"github.com/plantonhq/planton/pkg/iac/packagepublish"
)

// publishPackage publishes the bound manifest's package right after a
// successful deploy, for a kind whose provider can't upload it (a Flex
// Consumption Function App), exactly as the CLI's engine entry points and the
// platform's runner do: the lanes call tofu and pulumi directly, so without
// this a package scenario would deploy an app with no code. It signs in as the
// engine did, from the environment the engine ran with over the process's own.
func publishPackage(tc *provider.KindTestContext, engineEnv []string) error {
	target, err := manifest.LoadManifest(tc.BoundManifestPath)
	if err != nil {
		return errors.Wrapf(err, "failed to load %s to publish its package", tc.BoundManifestPath)
	}
	workDir := tc.ModuleDir
	if tc.Engine == "terraform" {
		workDir = tc.TerraformWorkDir
	}
	return packagepublish.Publish(context.Background(), packagepublish.Request{
		Target:  target,
		WorkDir: workDir,
		Azure:   packagepublish.AzureSignInFromEnv(engineEnv),
	})
}
