package module

import (
	"fmt"

	awsecsexpressgatewayservicev1alpha1 "github.com/plantonhq/planton/catalog/aws/awsecsexpressgatewayservice/v1alpha1"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/ecs"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// expressGatewayService declares the aws_ecs_express_gateway_service.
func expressGatewayService(ctx *pulumi.Context, locals *Locals, kept []keptSecret, provider pulumi.ProviderResource) (*ecs.ExpressGatewayService, error) {
	spec := locals.Target.Spec
	container := spec.PrimaryContainer

	cpu := int32(defaultCpu)
	if spec.Cpu != nil {
		cpu = *spec.Cpu
	}
	memory := int32(defaultMemory)
	if spec.Memory != nil {
		memory = *spec.Memory
	}
	healthCheckPath := defaultHealthCheckPath
	if spec.HealthCheckPath != nil {
		healthCheckPath = *spec.HealthCheckPath
	}

	args := &ecs.ExpressGatewayServiceArgs{
		ServiceName:           pulumi.String(locals.ServiceName),
		InfrastructureRoleArn: pulumi.String(spec.InfrastructureRole.GetValue()),
		ExecutionRoleArn:      pulumi.String(spec.ExecutionRole.GetValue()),
		// AWS takes cpu and memory as strings.
		Cpu:              pulumi.String(fmt.Sprint(cpu)),
		Memory:           pulumi.String(fmt.Sprint(memory)),
		HealthCheckPath:  pulumi.String(healthCheckPath),
		PrimaryContainer: primaryContainer(container, kept),
		Tags:             pulumi.ToStringMap(locals.AwsTags),
	}
	if role := spec.TaskRole.GetValue(); role != "" {
		args.TaskRoleArn = pulumi.String(role)
	}
	if cluster := spec.Cluster.GetValue(); cluster != "" {
		args.Cluster = pulumi.String(cluster)
	}

	// Unset network places the tasks in the default VPC's subnets with a
	// security group AWS creates; the attribute is computed, so leaving it
	// out never shows as drift.
	if network := spec.Network; network != nil {
		args.NetworkConfigurations = ecs.ExpressGatewayServiceNetworkConfigurationArray{
			&ecs.ExpressGatewayServiceNetworkConfigurationArgs{
				Subnets:        valuesOf(network.Subnets),
				SecurityGroups: valuesOf(network.SecurityGroups),
			},
		}
	}

	// Unset scaling keeps AWS's defaults (AVERAGE_CPU at 60, 1 to 20 tasks),
	// the same values the defaults spell when the block is set partially.
	if scaling := spec.ScalingTarget; scaling != nil {
		args.ScalingTargets = ecs.ExpressGatewayServiceScalingTargetArray{
			&ecs.ExpressGatewayServiceScalingTargetArgs{
				AutoScalingMetric:      pulumi.String(stringOr(scaling.AutoScalingMetric, defaultScalingMetric)),
				AutoScalingTargetValue: pulumi.Int(int(int32Or(scaling.AutoScalingTargetValue, defaultScalingTarget))),
				MinTaskCount:           pulumi.Int(int(int32Or(scaling.MinTaskCount, defaultMinTaskCount))),
				MaxTaskCount:           pulumi.Int(int(int32Or(scaling.MaxTaskCount, defaultMaxTaskCount))),
			},
		}
	}

	return ecs.NewExpressGatewayService(ctx, locals.ServiceName, args, pulumi.Provider(provider))
}

// primaryContainer renders the one container: literal variables go to its
// environment, and every secret it reads -- the values this module keeps,
// then the team's own Secrets Manager secrets and Parameter Store
// parameters -- to its secrets, as the OpenTofu module orders them.
func primaryContainer(container *awsecsexpressgatewayservicev1alpha1.AwsEcsExpressGatewayServiceContainer, kept []keptSecret) *ecs.ExpressGatewayServicePrimaryContainerArgs {
	port := int32(defaultContainerPort)
	if container.ContainerPort != nil {
		port = *container.ContainerPort
	}
	args := &ecs.ExpressGatewayServicePrimaryContainerArgs{
		Image:         pulumi.String(container.Image),
		ContainerPort: pulumi.IntPtr(int(port)),
	}
	if len(container.Command) > 0 {
		args.Commands = pulumi.ToStringArray(container.Command)
	}

	environment := ecs.ExpressGatewayServicePrimaryContainerEnvironmentArray{}
	secrets := ecs.ExpressGatewayServicePrimaryContainerSecretArray{}
	for _, secret := range kept {
		secrets = append(secrets, &ecs.ExpressGatewayServicePrimaryContainerSecretArgs{
			Name:      pulumi.String(secret.name),
			ValueFrom: secret.valueFrom,
		})
	}
	for _, variable := range container.Environment {
		if source := variable.ValueFromSecretsManager; source != nil {
			secrets = append(secrets, &ecs.ExpressGatewayServicePrimaryContainerSecretArgs{
				Name:      pulumi.String(variable.Name),
				ValueFrom: pulumi.String(secretsManagerValueFrom(source)),
			})
		}
	}
	for _, variable := range container.Environment {
		if source := variable.ValueFromParameterStore; source != nil {
			secrets = append(secrets, &ecs.ExpressGatewayServicePrimaryContainerSecretArgs{
				Name:      pulumi.String(variable.Name),
				ValueFrom: pulumi.String(source.Parameter.GetValue()),
			})
		}
	}
	for _, variable := range container.Environment {
		if variable.SecretValue != "" || variable.ValueFromSecretsManager != nil || variable.ValueFromParameterStore != nil {
			continue
		}
		// An empty value is still a variable the container sees.
		environment = append(environment, &ecs.ExpressGatewayServicePrimaryContainerEnvironmentArgs{
			Name:  pulumi.String(variable.Name),
			Value: pulumi.String(variable.Value),
		})
	}
	if len(environment) > 0 {
		args.Environments = environment
	}
	if len(secrets) > 0 {
		args.Secrets = secrets
	}

	if credentials := container.RepositoryCredentials.GetValue(); credentials != "" {
		args.RepositoryCredentials = &ecs.ExpressGatewayServicePrimaryContainerRepositoryCredentialsArgs{
			CredentialsParameter: pulumi.String(credentials),
		}
	}

	// Unset, AWS creates "/aws/ecs/<cluster>/<service>-<suffix>" with the
	// stream prefix "ecs"; the attribute is computed, so leaving it out never
	// shows as drift.
	if logs := container.AwsLogsConfiguration; logs != nil {
		args.AwsLogsConfigurations = ecs.ExpressGatewayServicePrimaryContainerAwsLogsConfigurationArray{
			&ecs.ExpressGatewayServicePrimaryContainerAwsLogsConfigurationArgs{
				LogGroup:        pulumi.String(logs.LogGroup.GetValue()),
				LogStreamPrefix: pulumi.String(stringOr(logs.LogStreamPrefix, defaultLogStreamPrefix)),
			},
		}
	}
	return args
}

// secretsManagerValueFrom renders ECS's valueFrom grammar for a Secrets
// Manager secret, "<arn>:<json-key>:<version-stage>:<version-id>", or the
// bare ARN when none of the three is set (the whole secret string, current
// version).
func secretsManagerValueFrom(source *awsecsexpressgatewayservicev1alpha1.AwsEcsExpressGatewayServiceSecretsManagerSource) string {
	arn := source.Secret.GetValue()
	if source.JsonKey == "" && source.VersionStage == "" && source.VersionId == "" {
		return arn
	}
	return fmt.Sprintf("%s:%s:%s:%s", arn, source.JsonKey, source.VersionStage, source.VersionId)
}
