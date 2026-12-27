package module

import (
	"strings"

	azuremysqlflexibleserverv1alpha1 "github.com/plantonhq/planton/catalog/azure/azuremysqlflexibleserver/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/azure/azuretagkeys"
	"github.com/plantonhq/planton/shared/catalogkind"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Locals struct {
	AzureMysqlFlexibleServer *azuremysqlflexibleserverv1alpha1.AzureMysqlFlexibleServer
	ResourceGroupName        string
	AzureTags                map[string]string
}

// createModeStrings maps the spec's create-mode enum to ARM's values. An
// unspecified mode means a fresh (DEFAULT) server and is not sent at all,
// mirroring the Terraform module's null -- so the two engines produce the
// same ARM payload.
var createModeStrings = map[azuremysqlflexibleserverv1alpha1.AzureMysqlFlexibleServerCreateMode]string{
	azuremysqlflexibleserverv1alpha1.AzureMysqlFlexibleServerCreateMode_DEFAULT:               "Default",
	azuremysqlflexibleserverv1alpha1.AzureMysqlFlexibleServerCreateMode_POINT_IN_TIME_RESTORE: "PointInTimeRestore",
	azuremysqlflexibleserverv1alpha1.AzureMysqlFlexibleServerCreateMode_REPLICA:               "Replica",
	azuremysqlflexibleserverv1alpha1.AzureMysqlFlexibleServerCreateMode_GEO_RESTORE:           "GeoRestore",
}

// haModeStrings maps the spec's high-availability mode enum to ARM's values.
var haModeStrings = map[azuremysqlflexibleserverv1alpha1.AzureMysqlFlexibleServerHighAvailabilityMode]string{
	azuremysqlflexibleserverv1alpha1.AzureMysqlFlexibleServerHighAvailabilityMode_ZONE_REDUNDANT: "ZoneRedundant",
	azuremysqlflexibleserverv1alpha1.AzureMysqlFlexibleServerHighAvailabilityMode_SAME_ZONE:      "SameZone",
}

// publicNetworkAccessStrings maps the spec's public-network-access enum to
// ARM's values. Unspecified is not sent at all, letting Azure derive the
// value (Enabled publicly, Disabled when VNet-injected) -- mirroring the
// Terraform module's null.
var publicNetworkAccessStrings = map[azuremysqlflexibleserverv1alpha1.AzureMysqlFlexibleServerPublicNetworkAccess]string{
	azuremysqlflexibleserverv1alpha1.AzureMysqlFlexibleServerPublicNetworkAccess_ENABLED:  "Enabled",
	azuremysqlflexibleserverv1alpha1.AzureMysqlFlexibleServerPublicNetworkAccess_DISABLED: "Disabled",
}

func initializeLocals(ctx *pulumi.Context, iacInput *azuremysqlflexibleserverv1alpha1.AzureMysqlFlexibleServerIacInput) *Locals {
	locals := &Locals{}

	locals.AzureMysqlFlexibleServer = iacInput.Target
	target := iacInput.Target

	locals.ResourceGroupName = target.Spec.ResourceGroup.GetValue()

	// The user's spec tags first, then Planton's identity tags over them: the
	// identity keys always win, since Planton finds and attributes the resource
	// by them. Every other key (cost center, owner) is the user's.
	locals.AzureTags = map[string]string{}
	for key, value := range target.Spec.Tags {
		locals.AzureTags[key] = value
	}
	locals.AzureTags[azuretagkeys.ResourceName] = target.Metadata.Name
	locals.AzureTags[azuretagkeys.ResourceKind] = strings.ToLower(catalogkind.CatalogKind_AzureMysqlFlexibleServer.String())

	if target.Metadata.Id != "" {
		locals.AzureTags[azuretagkeys.ResourceId] = target.Metadata.Id
	}

	if target.Metadata.Org != "" {
		locals.AzureTags[azuretagkeys.Organization] = target.Metadata.Org
	}

	if target.Metadata.Env != "" {
		locals.AzureTags[azuretagkeys.Environment] = target.Metadata.Env
	}

	return locals
}
