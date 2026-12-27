package module

import (
	"strings"

	azurepublicipv1alpha1 "github.com/plantonhq/planton/catalog/azure/azurepublicip/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/azure/azuretagkeys"
	"github.com/plantonhq/planton/shared/catalogkind"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Locals struct {
	AzurePublicIp *azurepublicipv1alpha1.AzurePublicIp

	// ResourceGroupName and PublicIpPrefixId are StringValueOrRef fields;
	// the platform middleware resolves valueFrom references before IaC
	// modules run, so GetValue() always returns the resolved literal.
	ResourceGroupName string
	PublicIpPrefixId  string

	// Sku, SkuTier, IpVersion, DomainNameLabelScope, and DdosProtectionMode
	// are the ARM strings for the spec's enums, or empty when unspecified so
	// both engines let Azure apply its defaults (Standard / Regional / IPv4
	// / region-unique label / VirtualNetworkInherited).
	Sku                  string
	SkuTier              string
	IpVersion            string
	DomainNameLabelScope string
	DdosProtectionMode   string

	// AzureTags is the spec's user tags with Planton's identity tags laid over
	// them (an identity key always wins), mirroring the Terraform module's merge
	// order.
	AzureTags map[string]string
}

func initializeLocals(ctx *pulumi.Context, iacInput *azurepublicipv1alpha1.AzurePublicIpIacInput) *Locals {
	locals := &Locals{}

	locals.AzurePublicIp = iacInput.Target
	target := iacInput.Target

	locals.ResourceGroupName = target.Spec.ResourceGroup.GetValue()
	locals.PublicIpPrefixId = target.Spec.PublicIpPrefixId.GetValue()

	switch target.Spec.Sku {
	case azurepublicipv1alpha1.AzurePublicIpSku_STANDARD:
		locals.Sku = "Standard"
	case azurepublicipv1alpha1.AzurePublicIpSku_STANDARD_V2:
		locals.Sku = "StandardV2"
	}

	switch target.Spec.SkuTier {
	case azurepublicipv1alpha1.AzurePublicIpSkuTier_REGIONAL:
		locals.SkuTier = "Regional"
	case azurepublicipv1alpha1.AzurePublicIpSkuTier_GLOBAL:
		locals.SkuTier = "Global"
	}

	switch target.Spec.IpVersion {
	case azurepublicipv1alpha1.AzurePublicIpIpVersion_IPV4:
		locals.IpVersion = "IPv4"
	case azurepublicipv1alpha1.AzurePublicIpIpVersion_IPV6:
		locals.IpVersion = "IPv6"
	}

	switch target.Spec.DomainNameLabelScope {
	case azurepublicipv1alpha1.AzurePublicIpDomainNameLabelScope_TENANT_REUSE:
		locals.DomainNameLabelScope = "TenantReuse"
	case azurepublicipv1alpha1.AzurePublicIpDomainNameLabelScope_SUBSCRIPTION_REUSE:
		locals.DomainNameLabelScope = "SubscriptionReuse"
	case azurepublicipv1alpha1.AzurePublicIpDomainNameLabelScope_RESOURCE_GROUP_REUSE:
		locals.DomainNameLabelScope = "ResourceGroupReuse"
	case azurepublicipv1alpha1.AzurePublicIpDomainNameLabelScope_NO_REUSE:
		locals.DomainNameLabelScope = "NoReuse"
	}

	switch target.Spec.DdosProtectionMode {
	case azurepublicipv1alpha1.AzurePublicIpDdosProtectionMode_DISABLED:
		locals.DdosProtectionMode = "Disabled"
	case azurepublicipv1alpha1.AzurePublicIpDdosProtectionMode_ENABLED:
		locals.DdosProtectionMode = "Enabled"
	}

	// The user's spec tags first, then Planton's identity tags over them: the
	// identity keys always win, since Planton finds and attributes the resource
	// by them. Every other key (cost center, owner) is the user's.
	locals.AzureTags = map[string]string{}
	for k, v := range target.Spec.Tags {
		locals.AzureTags[k] = v
	}
	locals.AzureTags[azuretagkeys.ResourceName] = target.Metadata.Name
	locals.AzureTags[azuretagkeys.ResourceKind] = strings.ToLower(catalogkind.CatalogKind_AzurePublicIp.String())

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
