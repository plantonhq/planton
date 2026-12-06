package setdeploy

import (
	"context"
	"errors"

	"github.com/plantonhq/planton/internal/cli/version"
	"github.com/plantonhq/planton/pkg/catalogkindreflect"
	"github.com/plantonhq/planton/pkg/downloads/modulefetch"
	"github.com/plantonhq/planton/pkg/downloads/modulemanifest"
	"github.com/plantonhq/planton/pkg/iac/provisioner"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumibinary"
	"github.com/plantonhq/planton/pkg/iac/tofu/tofuzip"
)

// ModulePublished asks the module's release manifest whether it publishes the
// kind's module, the way the deploy will look for it. The manifest is fetched
// once per process however many nodes ask.
func (LiveProbes) ModulePublished(kindName string, prov provisioner.ProvisionerType, moduleVersion string) ProbeResult {
	// The same version resolution the module resolvers apply: an explicit
	// --module-version wins, else the CLI's own release version; a dev build
	// has no pinned artifact and resolves from a source checkout.
	targetVersion := moduleVersion
	if targetVersion == "" && version.Version != "" && version.Version != version.DefaultVersion {
		targetVersion = version.Version
	}

	engine := modulemanifest.Terraform
	if prov == provisioner.ProvisionerTypePulumi {
		engine = modulemanifest.Pulumi
	}
	if _, err := catalogkindreflect.ModuleDir(kindName, engine.ModuleDirName()); err != nil {
		// The registry does not know the kind — no module can exist for it.
		return refused("no %s module exists for kind %s in the catalog — check the kind name, or upgrade the CLI (`planton upgrade`)", prov, kindName)
	}
	if targetVersion == "" {
		return assumed("kind %s resolves in the module catalog; dev build — the module comes from a source checkout, not a published artifact", kindName)
	}

	ctx, cancel := context.WithTimeout(context.Background(), probeTimeout)
	defer cancel()
	var err error
	if engine == modulemanifest.Pulumi {
		_, err = pulumibinary.PublishedChecksum(ctx, kindName, targetVersion)
	} else {
		_, err = tofuzip.PublishedChecksum(ctx, kindName, targetVersion)
	}
	switch {
	case err == nil:
		return verified("%s module for %s published at %s", prov, kindName, targetVersion)
	case notPublished(err):
		// Not a refusal: the engine falls back to a source checkout — slower,
		// not broken. The Assumed arm carries it; the wall renders module
		// assumptions as warnings so version skew is loud.
		return assumed("module artifact for %s at %s is not published (%v) — the deploy falls back to a source checkout, which is slower", kindName, targetVersion, err)
	default:
		return assumed("kind %s resolves in the module catalog; artifact availability not verified (%v)", kindName, err)
	}
}

// notPublished reports whether err says the release publishes no module this
// CLI can use: the manifest doesn't list it, the release has no manifest for
// the engine, or the release predates modules stored by checksum.
func notPublished(err error) bool {
	var pulumi *pulumibinary.NotPublishedError
	var tofu *tofuzip.NotPublishedError
	return errors.As(err, &pulumi) || errors.As(err, &tofu) ||
		modulefetch.IsNotFound(err) || modulefetch.IsOlderFormat(err)
}
