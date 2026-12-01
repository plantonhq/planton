package module

import (
	awslblistenerrulev1alpha1 "github.com/plantonhq/planton/catalog/aws/awslblistenerrule/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/iacinput"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/lb"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// exportLoadBalancerAndAddress reads the listener the rule attaches to and
// that listener's load balancer, then exports the load balancer's identity
// and the address the rule answers at (routeAddress). The load balancer may
// be one this chart never created: a listener referenced by its literal ARN
// works the same as one wired by valueFrom.
//
// The lookups are keyed on the CREATED rule's listener ARN, not the spec's,
// so they run only once the rule exists -- the same ordering the Terraform
// module gets from reading its data sources off the rule resource. And they
// stand aside during a destroy: AWS deletes a listener's rules with the
// listener, so a team that removed its load balancer first must still be
// able to tear the rule's stack down, and a lookup of a listener that is
// gone would fail the destroy for a reason unrelated to what is deleted.
func exportLoadBalancerAndAddress(
	ctx *pulumi.Context,
	conditions []*awslblistenerrulev1alpha1.AwsLbListenerRuleCondition,
	rule *lb.ListenerRule,
	provider pulumi.ProviderResource,
) {
	if iacinput.IsDestroy() {
		return
	}

	listener := lb.LookupListenerOutput(ctx, lb.LookupListenerOutputArgs{
		Arn: rule.ListenerArn.ToStringPtrOutput(),
	}, pulumi.Provider(provider))

	loadBalancer := lb.LookupLoadBalancerOutput(ctx, lb.LookupLoadBalancerOutputArgs{
		Arn: listener.LoadBalancerArn().ToStringPtrOutput(),
	}, pulumi.Provider(provider))

	ctx.Export(OpLoadBalancerArn, loadBalancer.Arn())
	ctx.Export(OpLoadBalancerDnsName, loadBalancer.DnsName())
	ctx.Export(OpLoadBalancerHostedZoneId, loadBalancer.ZoneId())
	ctx.Export(OpUrl, pulumi.All(listener.Protocol(), listener.Port(), loadBalancer.DnsName()).ApplyT(
		func(values []interface{}) string {
			return routeAddress(conditions, values[0].(string), values[1].(int), values[2].(string))
		}).(pulumi.StringOutput))
}
