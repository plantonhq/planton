package providerenvvars

import (
	"context"
	"encoding/json"

	"github.com/pkg/errors"
	awsprovider "github.com/plantonhq/planton/catalog/aws"
	"github.com/plantonhq/planton/pkg/iac/provider/aws/awswebidentity"
)

// loadAwsEnvVars builds the AWS provider environment variables from the resolved provider config.
// The AWS tofu/terraform modules ship an empty `provider "aws" {}` block, so BOTH region and
// credentials are injected here as env vars:
//
//   - AWS_REGION is always set from the resource's region (the connection region in
//     provider_config is only a fallback) -- region is a resource property, mirroring how the
//     pulumi builders take the resource's spec.Region rather than the connection's.
//   - web identity, EngineReadsEnvironment -> exchange the JWT via STS and emit the resulting
//     temporary AWS_ACCESS_KEY_ID / AWS_SECRET_ACCESS_KEY / AWS_SESSION_TOKEN (the tofu path).
//   - web identity, EngineBuildsProviders -> region only; the pulumi in-program builder owns
//     the exchange, so emitting (shadowed) creds here would be wasteful.
//   - web identity, no engine named -> refused (see Engine).
//   - static keys -> emit them, including AWS_SESSION_TOKEN for temporary (ASIA) credentials.
//   - neither -> region only; the provider resolves credentials from the ambient chain.
//
// Whatever the credential mode, the connection's permissions boundary (permissions_boundary_arn,
// set when its Access Granting names roles) is emitted as TF_VAR_permissions_boundary_arn: it is no
// provider argument, so it reaches the OpenTofu modules that create IAM roles (AwsIamRole,
// AwsPlantonRunner) as the variable they declare in iac/tf/permissions_boundary.tf, and those
// modules set it on every role they make. Terraform/OpenTofu ignores a TF_VAR_* a module does not
// declare, so emitting it for every AWS kind is safe. It is emitted only when set: an absent
// boundary leaves the variable at its empty default, and no role gets one. The other boundaries a
// role may carry as its own (accepted_permissions_boundary_arns, set when the connection turns on
// Cluster add-on permissions) reach AwsIamRole the same way, as
// TF_VAR_accepted_permissions_boundary_arns, a JSON list OpenTofu reads as list(string), and only
// when the list is non-empty.
//
// Credential env vars are never emitted with empty values: an empty AWS_ACCESS_KEY_ID would
// poison the SDK's ambient credential chain (the runner / region-only mode).
func loadAwsEnvVars(providerConfigYaml []byte, hasProviderConfig bool, resourceRegion string,
	opts Options, resolve awswebidentity.CredentialResolver) (map[string]string, error) {

	envVars := map[string]string{}
	region := resourceRegion

	var config *awsprovider.AwsProviderConfig
	if hasProviderConfig {
		config = new(awsprovider.AwsProviderConfig)
		if err := loadProviderConfigProto(providerConfigYaml, config); err != nil {
			return nil, errors.Wrap(err, "failed to load AWS provider config")
		}
		if region == "" {
			region = config.GetRegion()
		}
		putIfSet(envVars, "TF_VAR_permissions_boundary_arn", config.GetPermissionsBoundaryArn())
		if accepted := config.GetAcceptedPermissionsBoundaryArns(); len(accepted) > 0 {
			encoded, err := json.Marshal(accepted)
			if err != nil {
				return nil, errors.Wrap(err, "failed to encode accepted_permissions_boundary_arns")
			}
			envVars["TF_VAR_accepted_permissions_boundary_arns"] = string(encoded)
		}
	}

	if region != "" {
		envVars["AWS_REGION"] = region
	}

	// No provider_config -> ambient credential chain; region only.
	if config == nil {
		return envVars, nil
	}

	switch {
	case config.GetWebIdentity() != nil:
		switch opts.Engine {
		case EngineBuildsProviders:
			// Pulumi path: the in-program builder performs the exchange; nothing to inject here.
			return envVars, nil
		case EngineReadsEnvironment:
		default:
			return nil, errEngineUnset("AWS")
		}
		if err := awswebidentity.Validate(config.GetWebIdentity()); err != nil {
			return nil, err
		}
		ctx, cancel := context.WithTimeout(context.Background(), keylessExchangeTimeout)
		defer cancel()
		creds, err := resolve(ctx, region, config.GetWebIdentity())
		if err != nil {
			return nil, errors.Wrap(err, "resolving AWS web-identity credentials via STS")
		}
		envVars["AWS_ACCESS_KEY_ID"] = creds.AccessKeyID
		envVars["AWS_SECRET_ACCESS_KEY"] = creds.SecretAccessKey
		if creds.SessionToken != "" {
			envVars["AWS_SESSION_TOKEN"] = creds.SessionToken
		}

	case config.GetAccessKeyId() != "":
		envVars["AWS_ACCESS_KEY_ID"] = config.GetAccessKeyId()
		envVars["AWS_SECRET_ACCESS_KEY"] = config.GetSecretAccessKey()
		if config.GetSessionToken() != "" {
			envVars["AWS_SESSION_TOKEN"] = config.GetSessionToken()
		}

	default:
		// Region-only: ambient credential chain.
	}

	return envVars, nil
}
