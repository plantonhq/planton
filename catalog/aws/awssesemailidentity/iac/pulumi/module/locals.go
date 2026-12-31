package module

import (
	awssesemailidentityv1alpha1 "github.com/plantonhq/planton/catalog/aws/awssesemailidentity/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/aws/awstagkeys"
	"github.com/plantonhq/planton/shared/catalogkind"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// Locals holds pre-computed values derived from the IaC input.
type Locals struct {
	AwsSesEmailIdentity *awssesemailidentityv1alpha1.AwsSesEmailIdentity
	AwsTags             map[string]string
	// Dkim is emitted only when the manifest configures signing.
	Dkim *awssesemailidentityv1alpha1.AwsSesEmailIdentityDkimSigning
	// Byodkim is selected by the key/selector pair.
	Byodkim bool
	// Policies maps policy name -> spec entry for per-name satellites.
	Policies map[string]*awssesemailidentityv1alpha1.AwsSesEmailIdentityPolicy
	// IsDomain is true for a domain identity; only a domain has DNS records.
	IsDomain bool
	// Route53ZoneId is the zone the identity's records are written into, or
	// empty when the records are only listed in the outputs.
	Route53ZoneId string
	// WritesRecords is true when the module writes the records itself.
	WritesRecords bool
}

func initializeLocals(_ *pulumi.Context, iacInput *awssesemailidentityv1alpha1.AwsSesEmailIdentityIacInput) *Locals {
	locals := &Locals{}
	locals.AwsSesEmailIdentity = iacInput.Target

	locals.AwsTags = map[string]string{
		awstagkeys.Name:         locals.AwsSesEmailIdentity.Metadata.Name,
		awstagkeys.Organization: locals.AwsSesEmailIdentity.Metadata.Org,
		awstagkeys.Environment:  locals.AwsSesEmailIdentity.Metadata.Env,
		awstagkeys.ResourceKind: catalogkind.CatalogKind_AwsSesEmailIdentity.String(),
		awstagkeys.ResourceId:   locals.AwsSesEmailIdentity.Metadata.Id,
	}

	spec := locals.AwsSesEmailIdentity.Spec
	locals.Dkim = spec.DkimSigning
	locals.Byodkim = locals.Dkim != nil && locals.Dkim.GetDomainSigningPrivateKey() != ""

	locals.IsDomain = isDomainIdentity(spec.EmailIdentity)
	locals.Route53ZoneId = spec.GetRoute53HostedZoneId().GetValue()
	locals.WritesRecords = locals.Route53ZoneId != "" && locals.IsDomain

	locals.Policies = make(map[string]*awssesemailidentityv1alpha1.AwsSesEmailIdentityPolicy)
	for _, policy := range spec.GetPolicies() {
		locals.Policies[policy.Name] = policy
	}

	return locals
}
