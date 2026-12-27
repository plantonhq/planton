package module

import (
	"strings"

	azureexpressroutecircuitv1alpha1 "github.com/plantonhq/planton/catalog/azure/azureexpressroutecircuit/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/azure/azuretagkeys"
	"github.com/plantonhq/planton/shared/catalogkind"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Locals struct {
	AzureExpressRouteCircuit *azureexpressroutecircuitv1alpha1.AzureExpressRouteCircuit

	// ResourceGroupName is a StringValueOrRef field; the platform middleware
	// resolves valueFrom references before IaC modules run, so GetValue()
	// always returns the resolved literal name.
	ResourceGroupName string

	// AzureTags is the spec's user tags with Planton's identity tags laid over
	// them (an identity key always wins), mirroring the Terraform module's merge
	// order.
	AzureTags map[string]string
}

func initializeLocals(ctx *pulumi.Context, iacInput *azureexpressroutecircuitv1alpha1.AzureExpressRouteCircuitIacInput) *Locals {
	locals := &Locals{}

	locals.AzureExpressRouteCircuit = iacInput.Target
	target := iacInput.Target

	locals.ResourceGroupName = target.Spec.ResourceGroup.GetValue()

	// The user's spec tags first, then Planton's identity tags over them: the
	// identity keys always win, since Planton finds and attributes the resource
	// by them. Every other key (cost center, owner) is the user's.
	locals.AzureTags = map[string]string{}
	for k, v := range target.Spec.Tags {
		locals.AzureTags[k] = v
	}
	locals.AzureTags[azuretagkeys.ResourceName] = target.Metadata.Name
	locals.AzureTags[azuretagkeys.ResourceKind] = strings.ToLower(catalogkind.CatalogKind_AzureExpressRouteCircuit.String())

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

// skuTierWireValue maps the spec's tier enum onto ARM's SKU tier
// vocabulary ("Basic", "Local", "Standard", "Premium").
func skuTierWireValue(tier azureexpressroutecircuitv1alpha1.AzureExpressRouteCircuitSkuTier) string {
	switch tier {
	case azureexpressroutecircuitv1alpha1.AzureExpressRouteCircuitSkuTier_BASIC:
		return "Basic"
	case azureexpressroutecircuitv1alpha1.AzureExpressRouteCircuitSkuTier_LOCAL:
		return "Local"
	case azureexpressroutecircuitv1alpha1.AzureExpressRouteCircuitSkuTier_STANDARD:
		return "Standard"
	case azureexpressroutecircuitv1alpha1.AzureExpressRouteCircuitSkuTier_PREMIUM:
		return "Premium"
	}
	// Unreachable: the spec's sku_tier_required contract rejects
	// unspecified before the module runs.
	return ""
}

// skuFamilyWireValue maps the spec's family enum onto ARM's SKU family
// vocabulary ("MeteredData", "UnlimitedData").
func skuFamilyWireValue(family azureexpressroutecircuitv1alpha1.AzureExpressRouteCircuitSkuFamily) string {
	switch family {
	case azureexpressroutecircuitv1alpha1.AzureExpressRouteCircuitSkuFamily_METERED_DATA:
		return "MeteredData"
	case azureexpressroutecircuitv1alpha1.AzureExpressRouteCircuitSkuFamily_UNLIMITED_DATA:
		return "UnlimitedData"
	}
	// Unreachable: the spec's sku_family_required contract rejects
	// unspecified before the module runs.
	return ""
}
