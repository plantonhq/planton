package module

import (
	"strconv"

	awsec2instancev1alpha1 "github.com/plantonhq/planton/catalog/aws/awsec2instance/v1alpha1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// publicIpOptions keep a stopped instance out of its next deploy's plan while
// a real edit of associate_public_ip_address still replaces it.
//
// AWS reports the field as false while an instance is stopped, because a
// stopped instance holds no public IPv4, and the field replaces the instance
// when it changes. Planton's deploy refreshes before it plans, so that report
// would make the next deploy of a stopped instance destroy it and its root
// volume and launch a new one. The instance therefore ignores the field, and
// the replacement trigger carries what the spec declares instead. A
// replacement is created from the program's inputs, not the ignored ones, so
// the new instance launches with the declared value. The same tracker is
// terraform_data.associate_public_ip_address in the OpenTofu module.
//
// The trigger is never null ("unset" when the field inherits the subnet's
// setting): the engine treats a null trigger as no trigger, so moving between
// unset and an explicit value would otherwise do nothing on Pulumi while
// OpenTofu replaced. An instance deployed before the trigger existed has none
// recorded, and a trigger new to a resource replaces nothing.
func publicIpOptions(spec *awsec2instancev1alpha1.AwsEc2InstanceSpec) []pulumi.ResourceOption {
	return []pulumi.ResourceOption{
		pulumi.IgnoreChanges([]string{"associatePublicIpAddress"}),
		pulumi.ReplacementTrigger(pulumi.String(declaredPublicIp(spec))),
	}
}

// declaredPublicIp is the spec's public-IPv4 choice as the trigger holds it.
func declaredPublicIp(spec *awsec2instancev1alpha1.AwsEc2InstanceSpec) string {
	if spec.AssociatePublicIpAddress == nil {
		return "unset"
	}
	return strconv.FormatBool(spec.GetAssociatePublicIpAddress())
}
