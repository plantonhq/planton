// Package stagedassets places the files a catalog kind's provider reads from
// the deploy machine before the IaC engine runs.
//
// Some provider arguments take a local path and upload what is there: a
// Cloudflare Worker's static assets are read from assets.directory during plan
// and apply, a Lambda function's zip from filename. (A Flex Consumption
// Function App's package is staged here too, and published after the apply by
// pkg/iac/packagepublish, because its provider can't upload it.) A build that
// ran somewhere else (a CI job, a Service Hub pipeline) cannot hand the engine
// a file on the deploy machine, so the kind's spec names where the files live instead, and this
// package puts them in place. Two sources exist:
//
//   - An object storage folder (CloudflareWorker spec.assets.r2), downloaded
//     into the staged folder (r2assets.go).
//   - An OCI package (any field of type dev.planton.shared.ocipackage.v1.OciPackage,
//     found by reflection, at most one per kind), pulled from its registry into
//     the file stagedpath.PackagePath names (ocipackage.go). A kind adopts it
//     by declaring the field: no code here names the kind.
//
// Paths live in the leaf package stagedpath, which modules import on their
// own. A module reads a staged path only when the spec names the source, and
// guards any read of the file's contents (OpenTofu's fileexists before
// filebase64sha256), because a destroy stages nothing.
//
// Staging is called from every deploy path that runs an engine: the
// open-source engines' shared entry points (tofumodule.RunOperation for
// OpenTofu and Terraform, pulumistack.Run for Pulumi), the platform's runner
// for the commands it starts itself, and the e2e harness's lanes.
package stagedassets

import (
	"context"

	"github.com/google/go-containerregistry/pkg/authn"
	"google.golang.org/protobuf/proto"
)

// R2Credentials is the R2 key pair (and optional endpoint override) the engines
// already carry for a Cloudflare connection: provider_config.r2 for Pulumi,
// TF_VAR_r2_* for OpenTofu. An empty pair defers to the storage client's own
// credential chain, exactly as both Worker modules do for r2_bundle.
type R2Credentials struct {
	AccessKeyID     string
	SecretAccessKey string
	// Endpoint overrides the account's default R2 S3 endpoint
	// (https://<account_id>.r2.cloudflarestorage.com) when set.
	Endpoint string
}

// Request is one staging run.
type Request struct {
	// Target is the catalog object the engine deploys (the kind's API resource).
	Target proto.Message
	// WorkDir is the directory the engine runs in (the module directory).
	WorkDir string
	// Destroy marks an operation that only deletes. Nothing is downloaded or
	// pulled: a deletion never needs the files, and a build's files may have
	// expired from the bucket or the registry. A Worker's assets folder is
	// created empty, so the engine finds the path its spec names.
	Destroy bool
	// R2 is the connection's R2 key pair, read for a Worker's assets.
	R2 R2Credentials
	// Keychain answers the registry credentials an OCI package is pulled with.
	// Nil means the machine's own: its Docker configuration and credential
	// helpers (authn.DefaultKeychain), so `docker login` or a credential helper
	// is all a CLI user needs. A platform that holds the registry connection
	// passes its own, per job.
	Keychain authn.Keychain
}

// Stage places the files the target's spec names into <WorkDir>/.planton-assets.
// It does nothing for a kind that names no such files, or for a spec that reads
// its files from a local directory.
func Stage(ctx context.Context, req Request) error {
	return stage(ctx, req, openR2Store)
}

func stage(ctx context.Context, req Request, open StoreOpener) error {
	if err := stageR2Assets(ctx, req, open); err != nil {
		return err
	}
	return stagePackage(ctx, req)
}
