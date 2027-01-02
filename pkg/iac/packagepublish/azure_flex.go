package packagepublish

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/pkg/errors"

	azurefunctionappflexconsumptionv1alpha1 "github.com/plantonhq/planton/catalog/azure/azurefunctionappflexconsumption/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/stagedassets/stagedpath"
)

// Azure's deployment status values (Kudu's DeployStatus), as a deployment
// record reports them.
const (
	deployStatusFailed         = 3
	deployStatusSuccess        = 4
	deployStatusConflict       = 5
	deployStatusPartialSuccess = 6
)

// flexPublishWait is how long a publish is followed before it is called stuck:
// Flex unpacks the package, syncs its triggers and marks it active in seconds
// to a few minutes.
const flexPublishWait = 15 * time.Minute

// flexPollEvery is how often a running publish is read.
var flexPollEvery = 5 * time.Second

// deployerPrefix opens the deployer every publish names; the package's digest
// follows, so the app's deployment record says which package runs.
const deployerPrefix = "planton package "

// publishFlexApp publishes a Flex Consumption app's staged package through
// OneDeploy, unless the app's active deployment already runs it.
func publishFlexApp(ctx context.Context, req Request,
	target *azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumption,
	clientsFor func(AzureSignIn) (azureClients, error)) error {

	spec := target.GetSpec()
	digest := spec.GetPackage().GetDigest()
	if digest == "" {
		return nil
	}
	if req.Azure.SubscriptionID == "" {
		return errors.New("publishing the function app's package needs the subscription the app lives in, and the sign-in names none")
	}
	siteID := fmt.Sprintf("/subscriptions/%s/resourceGroups/%s/providers/Microsoft.Web/sites/%s",
		req.Azure.SubscriptionID, spec.GetResourceGroup().GetValue(), spec.GetFunctionAppName())
	zipPath := filepath.Join(req.WorkDir, stagedpath.PackagePath(digest))
	deployer := deployerPrefix + digest

	clients, err := clientsFor(req.Azure)
	if err != nil {
		return errors.Wrap(err, "failed to sign in to Azure to publish the function app's package")
	}
	active, err := clients.ActiveDeployer(ctx, siteID)
	if err != nil {
		return errors.Wrapf(err, "failed to read function app %s's deployments", spec.GetFunctionAppName())
	}
	if active == deployer {
		logf(req.Log, "function app %s already runs package %s; nothing to publish", spec.GetFunctionAppName(), digest)
		return nil
	}
	scm, err := clients.ScmHost(ctx, siteID)
	if err != nil {
		return errors.Wrapf(err, "failed to read function app %s's deployment address", spec.GetFunctionAppName())
	}
	zip, err := os.Open(zipPath)
	if err != nil {
		return errors.Wrapf(err, "the package %s was not staged at %s", digest, zipPath)
	}
	defer zip.Close()
	info, err := zip.Stat()
	if err != nil {
		return errors.Wrapf(err, "failed to read the staged package %s", zipPath)
	}

	logf(req.Log, "publishing package %s (%.1f MB) to function app %s", digest, float64(info.Size())/1e6, spec.GetFunctionAppName())
	statusURL, err := clients.Publish(ctx, scm, zip, info.Size(), deployer)
	if err != nil {
		return errors.Wrapf(err, "Azure refused the package for function app %s", spec.GetFunctionAppName())
	}
	return followFlexPublish(ctx, req, clients, statusURL, spec.GetFunctionAppName(), digest)
}

// followFlexPublish reads the deployment until Azure ends it, and fails in
// Azure's own words when Azure refused it.
func followFlexPublish(ctx context.Context, req Request, clients azureClients, statusURL, app, digest string) error {
	deadline := time.Now().Add(flexPublishWait)
	for {
		record, err := clients.Deployment(ctx, statusURL)
		if err == nil && record.Complete {
			switch record.Status {
			case deployStatusSuccess:
				logf(req.Log, "function app %s runs package %s", app, digest)
				return nil
			case deployStatusFailed, deployStatusConflict, deployStatusPartialSuccess:
				lines, logErr := clients.DeploymentLog(ctx, record.LogURL)
				reason := strings.Join(lines, "; ")
				if logErr != nil || reason == "" {
					reason = record.StatusText
				}
				return errors.Errorf("Azure did not deploy package %s to function app %s: %s", digest, app, reasonOr(reason, "its deployment failed with no message"))
			}
		}
		if time.Now().After(deadline) {
			if err != nil {
				return errors.Wrapf(err, "the publish of package %s to function app %s could not be read for %s", digest, app, flexPublishWait)
			}
			return errors.Errorf("Azure has not finished deploying package %s to function app %s after %s (status %d)", digest, app, flexPublishWait, record.Status)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(flexPollEvery):
		}
	}
}

func reasonOr(reason, fallback string) string {
	if strings.TrimSpace(reason) == "" {
		return fallback
	}
	return reason
}
