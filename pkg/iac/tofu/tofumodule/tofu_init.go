package tofumodule

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"

	"github.com/pkg/errors"
	"github.com/plantonhq/planton/pkg/failure"
	"github.com/plantonhq/planton/pkg/iac/provisioner"
	"github.com/plantonhq/planton/pkg/iac/tofu/generators"
	"github.com/plantonhq/planton/pkg/iac/tofu/tfbackend"
	"github.com/plantonhq/planton/pkg/iac/tofu/tofuprocess"
	"github.com/plantonhq/planton/shared/iac/terraform"
	"google.golang.org/protobuf/proto"
)

// Init initializes an HCL module (tofu or terraform) with optional JSON streaming.
// The binaryName parameter specifies which CLI binary to use ("tofu" or "terraform").
//
// ctx controls the lifetime of the child process and mode says whether a person's
// terminal is attached to it (see tofuprocess): cancelling a detached init
// interrupts tofu and then kills its process group, so it is never orphaned.
//
// backendBody lines, when given, are rendered inside the backend.tf declaration (see
// tfbackend.WriteBackendFile) -- the remote backend's `workspaces { name = ... }` block
// travels this way because HCL blocks cannot ride -backend-config flags.
func Init(
	ctx context.Context,
	mode tofuprocess.Mode,
	binaryName string,
	modulePath string,
	manifestObject proto.Message,
	backendType terraform.TerraformBackendType,
	backendConfigInput []string,
	providerConfigEnvVars []string,
	isReconfigure bool,
	isJsonOutput bool,
	jsonLogEventsChan chan string,
	backendBody ...string,
) (err error) {
	// Every OpenTofu and Terraform run starts here -- the CLI's tofu and
	// terraform commands, apply/plan's dispatch, and the platform runner -- so
	// this is where a kind that does not run on the chosen binary is refused
	// before anything is written or executed.
	engine, err := provisioner.FromString(binaryName)
	if err != nil {
		return errors.Wrapf(err, "unknown HCL engine binary %q", binaryName)
	}
	if err := provisioner.RequireForManifest(manifestObject, engine); err != nil {
		return err
	}

	if err := tfbackend.WriteBackendFile(modulePath, backendType, backendBody...); err != nil {
		return errors.Wrapf(err, "failed to write backend file")
	}

	tfVarsFile := filepath.Join(modulePath, ".terraform", "terraform.tfvars")
	if err := generators.WriteVarFile(manifestObject, tfVarsFile); err != nil {
		return errors.Wrapf(err, "failed to write %s file", tfVarsFile)
	}

	// Build the init command
	cmdArgs := []string{
		terraform.TerraformOperationType_init.String(),
		"--var-file", tfVarsFile,
	}
	if isReconfigure {
		cmdArgs = append(cmdArgs, "-reconfigure")
	}
	cmdArgs = append(cmdArgs, lockFileArgs(engine, modulePath)...)
	if isJsonOutput {
		cmdArgs = append(cmdArgs, "-json")
	}
	for _, backendConfig := range backendConfigInput {
		cmdArgs = append(cmdArgs, "--backend-config", backendConfig)
	}

	cmd := tofuprocess.Command(ctx, mode, binaryName, cmdArgs...)
	cmd.Dir = modulePath
	// https://stackoverflow.com/a/41133244
	cmd.Env = os.Environ()
	cmd.Env = append(cmd.Env, providerConfigEnvVars...)

	cmd.Stdin = os.Stdin
	var diagnostics bytes.Buffer
	cmd.Stderr = io.MultiWriter(os.Stderr, &diagnostics)
	// An attached engine gets the terminal's Ctrl-C itself; the CLI outlives it
	// and waits for tofu to stop.
	defer tofuprocess.HoldSignals(mode)()

	// If a channel is provided, stream stdout line-by-line (see
	// streamCommandJSONOutput for the read-before-Wait ordering that avoids a
	// "file already closed" race). An init that fails before its JSON stream
	// starts (a module it cannot parse, a provider it cannot fetch) says why
	// only on stderr, so a failed init carries that text.
	if jsonLogEventsChan != nil {
		err := streamCommandJSONOutput(binaryName, cmd, jsonLogEventsChan)
		return failure.Annotate(withStderr(err, diagnostics.String()), diagnostics.String())
	}

	// Otherwise stream stdout directly to the console.
	cmd.Stdout = os.Stdout
	if err := cmd.Run(); err != nil {
		return errors.Wrapf(err, "failed to execute %s command %s", binaryName, cmd.String())
	}

	return nil
}

// lockFileArgs makes init honour a module's committed provider lock exactly.
// A catalog module ships a .terraform.lock.hcl naming one release, and the
// package checksums, of every provider it requires; read-only, init installs
// precisely those and refuses to rewrite the file -- so a module that did not
// change cannot quietly start running a newer provider. A module without a
// lock (a custom or generated module, an ejected copy) resolves its providers
// as before. The lock names OpenTofu's registry, so the terraform binary,
// which resolves the same sources against its own registry, records its own.
func lockFileArgs(engine provisioner.ProvisionerType, modulePath string) []string {
	if engine != provisioner.ProvisionerTypeTofu {
		return nil
	}
	if _, err := os.Stat(filepath.Join(modulePath, ".terraform.lock.hcl")); err != nil {
		return nil
	}
	return []string{"-lockfile=readonly"}
}
