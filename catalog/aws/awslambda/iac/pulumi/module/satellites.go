package module

import (
	"fmt"

	"github.com/pkg/errors"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/lambda"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// satellites provisions the function-scoped settings AWS models as
// standalone resources but that are honestly part of the function's own
// configuration -- each is keyed by the function (replace-on-change),
// owned by exactly one function, and referenced by nothing else:
// aliases (with per-alias provisioned concurrency), the function URL,
// resource-policy invoke permissions, the asynchronous-invocation
// config, recursion detection, and runtime-update management.
//
// Event source mappings are deliberately NOT here: a mapping has
// independent AWS identity and wires OTHER resources (queues, streams)
// into the function, so it is its own first-class kind.
func satellites(ctx *pulumi.Context, locals *Locals, provider *aws.Provider,
	createdFunction *lambda.Function) (*createdSatellites, error) {
	spec := locals.AwsLambda.Spec

	// Named pointers to published versions -- the stable invocation
	// targets clients reference. Materialized per-name so list edits
	// update in place; repointing an alias ships or rolls back without
	// touching callers.
	created := &createdSatellites{aliasArns: pulumi.StringMap{}, aliasInvokeArns: pulumi.StringMap{}}
	createdAliases := map[string]*lambda.Alias{}
	for _, alias := range spec.Aliases {
		aliasArgs := &lambda.AliasArgs{
			Name:         pulumi.String(alias.Name),
			FunctionName: createdFunction.Name,
		}
		// current follows the version this apply publishes (the
		// function's latest published version); otherwise the alias
		// holds the version it names.
		if alias.GetCurrent() {
			aliasArgs.FunctionVersion = createdFunction.Version
		} else {
			aliasArgs.FunctionVersion = pulumi.String(alias.GetFunctionVersion())
		}
		if alias.Description != "" {
			aliasArgs.Description = pulumi.String(alias.Description)
		}
		// Canary routing: at most one additional version and its
		// traffic fraction (AWS's own constraint).
		if len(alias.RoutingAdditionalVersionWeights) > 0 {
			aliasArgs.RoutingConfig = &lambda.AliasRoutingConfigArgs{
				AdditionalVersionWeights: routingWeights(alias.GetCurrent(), alias.RoutingAdditionalVersionWeights, createdFunction),
			}
		}
		createdAlias, err := lambda.NewAlias(ctx, fmt.Sprintf("alias-%s", alias.Name),
			aliasArgs, pulumi.Provider(provider))
		if err != nil {
			return nil, errors.Wrapf(err, "failed to create alias %s", alias.Name)
		}
		created.aliasArns[alias.Name] = createdAlias.Arn
		created.aliasInvokeArns[alias.Name] = createdAlias.InvokeArn
		createdAliases[alias.Name] = createdAlias

		// Pre-warmed execution environments keyed by the alias
		// qualifier -- eliminates cold starts on the alias at the cost
		// of paying for idle warmth.
		if alias.ProvisionedConcurrentExecutions != nil {
			if _, err := lambda.NewProvisionedConcurrencyConfig(ctx,
				fmt.Sprintf("provisioned-concurrency-%s", alias.Name),
				&lambda.ProvisionedConcurrencyConfigArgs{
					FunctionName:                    createdFunction.Name,
					Qualifier:                       createdAlias.Name,
					ProvisionedConcurrentExecutions: pulumi.Int(int(*alias.ProvisionedConcurrentExecutions)),
				}, pulumi.Provider(provider)); err != nil {
				return nil, errors.Wrapf(err, "failed to configure provisioned concurrency for alias %s", alias.Name)
			}
		}
	}

	// The built-in HTTPS endpoint. One per function, optionally
	// qualified by an alias (the URL then serves whatever the alias
	// routes, canary weights included); with authorization_type NONE,
	// AWS additionally requires a public invoke permission, which the
	// provider manages on this resource.
	if spec.FunctionUrl != nil {
		urlArgs := &lambda.FunctionUrlArgs{
			FunctionName:      createdFunction.Name,
			AuthorizationType: pulumi.String(spec.FunctionUrl.AuthorizationType),
		}
		if spec.FunctionUrl.InvokeMode != "" {
			urlArgs.InvokeMode = pulumi.String(spec.FunctionUrl.InvokeMode)
		}
		// Attach to an alias (CEL guarantees it names a declared
		// alias); referencing the created alias's Name output makes
		// the alias exist before the URL targets it.
		if q := spec.FunctionUrl.Qualifier; q != "" {
			urlArgs.Qualifier = createdAliases[q].Name
		}
		if cors := spec.FunctionUrl.Cors; cors != nil {
			corsArgs := &lambda.FunctionUrlCorsArgs{
				AllowCredentials: pulumi.Bool(cors.AllowCredentials),
			}
			if len(cors.AllowOrigins) > 0 {
				corsArgs.AllowOrigins = pulumi.ToStringArray(cors.AllowOrigins)
			}
			if len(cors.AllowMethods) > 0 {
				corsArgs.AllowMethods = pulumi.ToStringArray(cors.AllowMethods)
			}
			if len(cors.AllowHeaders) > 0 {
				corsArgs.AllowHeaders = pulumi.ToStringArray(cors.AllowHeaders)
			}
			if len(cors.ExposeHeaders) > 0 {
				corsArgs.ExposeHeaders = pulumi.ToStringArray(cors.ExposeHeaders)
			}
			if cors.MaxAgeSeconds != 0 {
				corsArgs.MaxAge = pulumi.Int(int(cors.MaxAgeSeconds))
			}
			urlArgs.Cors = corsArgs
		}
		var err error
		created.functionUrl, err = lambda.NewFunctionUrl(ctx, "function-url", urlArgs, pulumi.Provider(provider))
		if err != nil {
			return nil, errors.Wrap(err, "failed to create function URL")
		}
	}

	// Resource-policy statements authorizing external principals and
	// AWS services to invoke. Statements are create/delete-only in AWS
	// -- any field change replaces the statement (harmless: a statement
	// carries no state). Materialized per statement_id so list edits
	// update in place.
	for _, permission := range spec.InvokePermissions {
		// Empty keeps the sensible default: plain function invocation.
		action := permission.Action
		if action == "" {
			action = "lambda:InvokeFunction"
		}
		permissionArgs := &lambda.PermissionArgs{
			StatementId: pulumi.String(permission.StatementId),
			Function:    createdFunction.Name,
			Principal:   pulumi.String(permission.Principal),
			Action:      pulumi.String(action),
		}
		// source_arn/source_account scope service-principal grants to
		// one resource/account -- the confused-deputy guard.
		if permission.SourceArn != "" {
			permissionArgs.SourceArn = pulumi.String(permission.SourceArn)
		}
		if permission.SourceAccount != "" {
			permissionArgs.SourceAccount = pulumi.String(permission.SourceAccount)
		}
		if permission.PrincipalOrgId != "" {
			permissionArgs.PrincipalOrgId = pulumi.String(permission.PrincipalOrgId)
		}
		if permission.FunctionUrlAuthType != "" {
			permissionArgs.FunctionUrlAuthType = pulumi.String(permission.FunctionUrlAuthType)
		}
		// Scope the grant to one qualified ARN (version or alias); the
		// caller may then invoke only that qualifier.
		if permission.Qualifier != "" {
			permissionArgs.Qualifier = qualifier(permission.Qualifier, createdAliases)
		}
		// Alexa Skills: the token callers must present (the skill id).
		if permission.EventSourceToken != "" {
			permissionArgs.EventSourceToken = pulumi.String(permission.EventSourceToken)
		}
		// Restrict this statement to invocations arriving through the
		// function URL.
		if permission.InvokedViaFunctionUrl {
			permissionArgs.InvokedViaFunctionUrl = pulumi.Bool(true)
		}
		if _, err := lambda.NewPermission(ctx, fmt.Sprintf("permission-%s", permission.StatementId),
			permissionArgs, pulumi.Provider(provider)); err != nil {
			return nil, errors.Wrapf(err, "failed to create invoke permission %s", permission.StatementId)
		}
	}

	// Asynchronous-invocation shaping: retries, event age, and
	// on-success / on-failure destinations. One config, applied at
	// function scope or to one qualifier (version or alias).
	if async := spec.AsyncInvokeConfig; async != nil {
		asyncArgs := &lambda.FunctionEventInvokeConfigArgs{
			FunctionName: createdFunction.Name,
		}
		if async.Qualifier != "" {
			asyncArgs.Qualifier = qualifier(async.Qualifier, createdAliases)
		}
		if async.MaximumRetryAttempts != nil {
			asyncArgs.MaximumRetryAttempts = pulumi.Int(int(*async.MaximumRetryAttempts))
		}
		if async.MaximumEventAgeSeconds != 0 {
			asyncArgs.MaximumEventAgeInSeconds = pulumi.Int(int(async.MaximumEventAgeSeconds))
		}
		onSuccess := async.OnSuccessDestinationArn.GetValue()
		onFailure := async.OnFailureDestinationArn.GetValue()
		if onSuccess != "" || onFailure != "" {
			destinationArgs := &lambda.FunctionEventInvokeConfigDestinationConfigArgs{}
			if onSuccess != "" {
				destinationArgs.OnSuccess = &lambda.FunctionEventInvokeConfigDestinationConfigOnSuccessArgs{
					Destination: pulumi.String(onSuccess),
				}
			}
			if onFailure != "" {
				destinationArgs.OnFailure = &lambda.FunctionEventInvokeConfigDestinationConfigOnFailureArgs{
					Destination: pulumi.String(onFailure),
				}
			}
			asyncArgs.DestinationConfig = destinationArgs
		}
		if _, err := lambda.NewFunctionEventInvokeConfig(ctx, "async-invoke-config",
			asyncArgs, pulumi.Provider(provider)); err != nil {
			return nil, errors.Wrap(err, "failed to configure asynchronous invocation")
		}
	}

	// Recursive-loop detection. Only materialized when opting OUT of
	// the AWS default (Terminate) -- deleting the resource restores the
	// default, so rendering the default would be a no-op resource.
	if spec.RecursiveLoop == "Allow" {
		if _, err := lambda.NewFunctionRecursionConfig(ctx, "recursion-config",
			&lambda.FunctionRecursionConfigArgs{
				FunctionName:  createdFunction.Name,
				RecursiveLoop: pulumi.String(spec.RecursiveLoop),
			}, pulumi.Provider(provider)); err != nil {
			return nil, errors.Wrap(err, "failed to configure recursion detection")
		}
	}

	// Runtime-update management. Only materialized when configured --
	// deleting the resource reverts to Auto (the AWS default).
	// Optionally scoped to one qualifier (version or alias).
	if rm := spec.RuntimeManagement; rm != nil {
		rmArgs := &lambda.RuntimeManagementConfigArgs{
			FunctionName:    createdFunction.Name,
			UpdateRuntimeOn: pulumi.String(rm.UpdateRuntimeOn),
		}
		if rm.Qualifier != "" {
			rmArgs.Qualifier = qualifier(rm.Qualifier, createdAliases)
		}
		if rm.RuntimeVersionArn != "" {
			rmArgs.RuntimeVersionArn = pulumi.String(rm.RuntimeVersionArn)
		}
		if _, err := lambda.NewRuntimeManagementConfig(ctx, "runtime-management-config",
			rmArgs, pulumi.Provider(provider)); err != nil {
			return nil, errors.Wrap(err, "failed to configure runtime management")
		}
	}

	// Per-qualifier execution-environment scaling bounds (Lambda
	// Managed Instances functions). Materialized per qualifier so list
	// edits update in place; at least one bound per entry is
	// CEL-enforced (an empty config is a reset, which cannot persist as
	// a resource). Input forms follow the SDK doc examples (&XArgs{}).
	for _, sc := range spec.ScalingConfigs {
		boundsArgs := &lambda.FunctionScalingConfigFunctionScalingConfigArgs{}
		if sc.MinExecutionEnvironments != nil {
			boundsArgs.MinExecutionEnvironments = pulumi.Int(int(*sc.MinExecutionEnvironments))
		}
		if sc.MaxExecutionEnvironments != nil {
			boundsArgs.MaxExecutionEnvironments = pulumi.Int(int(*sc.MaxExecutionEnvironments))
		}
		if _, err := lambda.NewFunctionScalingConfig(ctx,
			fmt.Sprintf("scaling-config-%s", sc.Qualifier),
			&lambda.FunctionScalingConfigArgs{
				FunctionName:          createdFunction.Name,
				Qualifier:             pulumi.String(sc.Qualifier),
				FunctionScalingConfig: boundsArgs,
			}, pulumi.Provider(provider)); err != nil {
			return nil, errors.Wrapf(err, "failed to create scaling config for qualifier %s", sc.Qualifier)
		}
	}

	return created, nil
}

// createdSatellites is what the outputs read from the satellites.
type createdSatellites struct {
	aliasArns       pulumi.StringMap
	aliasInvokeArns pulumi.StringMap
	functionUrl     *lambda.FunctionUrl
}

// qualifier scopes a satellite to a version or an alias. A qualifier naming
// one of the spec's aliases reads that alias's Name output, so the satellite
// waits for the alias to exist (AWS refuses a grant or config on an alias it
// has not created yet); a version number stays a plain string.
func qualifier(q string, aliases map[string]*lambda.Alias) pulumi.StringPtrInput {
	if alias, ok := aliases[q]; ok {
		return alias.Name
	}
	return pulumi.String(q)
}

// routingWeights is an alias's additional-version weights. On an alias that
// follows the version this apply publishes, a weight naming that same version
// (an apply that published nothing new, with the canary's earlier version the
// latest) is dropped: AWS refuses an alias weighted against its own version,
// and with one version all traffic is on it anyway.
func routingWeights(current bool, weights map[string]float64, createdFunction *lambda.Function) pulumi.Float64MapInput {
	if !current {
		return pulumi.ToFloat64Map(weights)
	}
	return createdFunction.Version.ApplyT(func(published string) map[string]float64 {
		kept := map[string]float64{}
		for version, weight := range weights {
			if version != published {
				kept[version] = weight
			}
		}
		return kept
	}).(pulumi.Float64MapOutput)
}
