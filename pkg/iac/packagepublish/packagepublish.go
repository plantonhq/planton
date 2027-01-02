// Package packagepublish delivers a catalog kind's code package to its cloud
// right after the apply, for a kind whose provider can't upload it itself.
//
// Staging (pkg/iac/stagedassets) puts a kind's OCI package on the deploy
// machine before the engine runs. Most providers then upload the file
// themselves (a Lambda function's filename). A Flex Consumption Function App is
// the exception: azurerm's zip_deploy_file posts to Azure's older zip deploy
// endpoint, which Flex refuses ("checking deployment service status: ... 404
// Not Found"), and Pulumi's provider is built from the same code. Flex takes a
// package through Azure's current deployment API, OneDeploy, which Microsoft's
// own tools use: so the kind's module creates the app, and this step publishes
// the staged zip to it once the apply has succeeded.
//
// Publishing is idempotent. Each publish names the package's digest as the
// deployment's deployer, and a publish finds the app's active deployment first:
// when it already runs this digest, nothing is sent, so a re-apply, a drift
// check or an apply that changed only a setting leaves the running code alone.
//
// Publish is called by every deploy path that stages: the open-source engines'
// shared entry points (tofumodule.RunOperation, pulumistack.Run), the
// platform's runner for the applies it starts itself, and the e2e harness's
// lanes. A destroy, a plan or a preview never publishes.
package packagepublish

import (
	"context"
	"fmt"
	"io"
	"os"

	"google.golang.org/protobuf/proto"

	azurefunctionappflexconsumptionv1alpha1 "github.com/plantonhq/planton/catalog/azure/azurefunctionappflexconsumption/v1alpha1"
)

// Request is one publish, right after a successful apply.
type Request struct {
	// Target is the catalog object the engine just applied, its references
	// resolved.
	Target proto.Message
	// WorkDir is the directory the engine ran in, where staging placed the
	// package (stagedpath.PackagePath).
	WorkDir string
	// Azure is how an Azure kind's publish signs in: the same identity the
	// apply used.
	Azure AzureSignIn
	// Log receives one line per step; nil writes to standard output.
	Log io.Writer
}

// Publish delivers the target's package when its kind needs a publish after
// the apply, and does nothing for every other kind or a target that names no
// package.
func Publish(ctx context.Context, req Request) error {
	if req.Log == nil {
		req.Log = os.Stdout
	}
	switch target := req.Target.(type) {
	case *azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumption:
		return publishFlexApp(ctx, req, target, newAzureClients)
	default:
		return nil
	}
}

func logf(w io.Writer, format string, args ...any) {
	fmt.Fprintf(w, "[package] "+format+"\n", args...)
}
