package module

import (
	"github.com/pkg/errors"
	awsecsexpressgatewayservicev1alpha1 "github.com/plantonhq/planton/catalog/aws/awsecsexpressgatewayservice/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/aws/pulumiawsprovider"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// Resources creates the Express service and, for secret_value variables, the
// Secrets Manager secrets the module keeps. AWS provisions and owns
// everything else around the container (the shared HTTPS load balancer, its
// certificate, security groups, autoscaling, the log group and the
// deployment alarm); the roles, the cluster and the network are referenced,
// never created here.
func Resources(ctx *pulumi.Context, iacInput *awsecsexpressgatewayservicev1alpha1.AwsEcsExpressGatewayServiceIacInput) error {
	locals := initializeLocals(iacInput)

	// Build the AWS provider from the IaC input via the shared builder, which
	// resolves the right credential mechanism (static keys, keyless web identity,
	// or ambient chain).
	provider, err := pulumiawsprovider.Get(ctx, iacInput.ProviderConfig, locals.Target.Spec.Region)
	if err != nil {
		return errors.Wrap(err, "failed to create AWS provider")
	}

	kept, err := keepSecretValues(ctx, locals, provider)
	if err != nil {
		return errors.Wrap(err, "failed to keep the secret_value variables")
	}

	service, err := expressGatewayService(ctx, locals, kept, provider)
	if err != nil {
		return errors.Wrap(err, "failed to create the ECS Express gateway service")
	}

	exportOutputs(ctx, service)
	return nil
}
