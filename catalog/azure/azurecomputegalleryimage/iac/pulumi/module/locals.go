package module

import (
	"strings"

	azurecomputegalleryimagev1alpha1 "github.com/plantonhq/planton/catalog/azure/azurecomputegalleryimage/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/azure/azuretagkeys"
	"github.com/plantonhq/planton/shared/catalogkind"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Locals struct {
	AzureComputeGalleryImage *azurecomputegalleryimagev1alpha1.AzureComputeGalleryImage

	// AzureTags is the spec's user tags with Planton's identity tags laid over
	// them (an identity key always wins), mirroring the Terraform module's merge
	// order.
	AzureTags map[string]string

	// MetadataTags is Planton's identity tags WITHOUT the image's spec tags --
	// each version lays this base over its OWN spec tags instead of inheriting the
	// image's.
	MetadataTags map[string]string
}

func initializeLocals(ctx *pulumi.Context, iacInput *azurecomputegalleryimagev1alpha1.AzureComputeGalleryImageIacInput) *Locals {
	locals := &Locals{}

	locals.AzureComputeGalleryImage = iacInput.Target
	target := iacInput.Target

	locals.MetadataTags = map[string]string{
		azuretagkeys.ResourceName: target.Metadata.Name,
		azuretagkeys.ResourceKind: strings.ToLower(catalogkind.CatalogKind_AzureComputeGalleryImage.String()),
	}

	if target.Metadata.Id != "" {
		locals.MetadataTags[azuretagkeys.ResourceId] = target.Metadata.Id
	}

	if target.Metadata.Org != "" {
		locals.MetadataTags[azuretagkeys.Organization] = target.Metadata.Org
	}

	if target.Metadata.Env != "" {
		locals.MetadataTags[azuretagkeys.Environment] = target.Metadata.Env
	}

	// The user's spec tags first, then Planton's identity tags over them: the
	// identity keys always win, since Planton finds and attributes the resource
	// by them. Every other key (cost center, owner) is the user's.
	locals.AzureTags = map[string]string{}
	for k, v := range target.Spec.Tags {
		locals.AzureTags[k] = v
	}
	for k, v := range locals.MetadataTags {
		locals.AzureTags[k] = v
	}

	return locals
}
