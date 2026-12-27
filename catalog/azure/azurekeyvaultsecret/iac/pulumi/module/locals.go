package module

import (
	"strings"

	azurekeyvaultsecretv1alpha1 "github.com/plantonhq/planton/catalog/azure/azurekeyvaultsecret/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/azure/azuretagkeys"
	"github.com/plantonhq/planton/shared/catalogkind"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Locals struct {
	AzureKeyVaultSecret *azurekeyvaultsecretv1alpha1.AzureKeyVaultSecret

	// KeyVaultId and Value are StringValueOrRef fields; the platform
	// middleware resolves valueFrom references (including managed
	// secrets) before IaC modules run, so GetValue() always returns
	// the resolved literal.
	KeyVaultId string
	Value      string

	// AzureTags is the spec's user tags with Planton's identity tags laid over
	// them (an identity key always wins), mirroring the Terraform module's merge
	// order. Key Vault caps a secret at 15 tags -- the spec's own cap leaves room
	// for the derived entries.
	AzureTags map[string]string
}

func initializeLocals(ctx *pulumi.Context, iacInput *azurekeyvaultsecretv1alpha1.AzureKeyVaultSecretIacInput) *Locals {
	locals := &Locals{}

	locals.AzureKeyVaultSecret = iacInput.Target
	target := iacInput.Target

	locals.KeyVaultId = target.Spec.KeyVaultId.GetValue()
	locals.Value = target.Spec.Value.GetValue()

	// The user's spec tags first, then Planton's identity tags over them: the
	// identity keys always win, since Planton finds and attributes the resource
	// by them. Every other key (cost center, owner) is the user's.
	locals.AzureTags = map[string]string{}
	for k, v := range target.Spec.Tags {
		locals.AzureTags[k] = v
	}
	locals.AzureTags[azuretagkeys.ResourceName] = target.Metadata.Name
	locals.AzureTags[azuretagkeys.ResourceKind] = strings.ToLower(catalogkind.CatalogKind_AzureKeyVaultSecret.String())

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
