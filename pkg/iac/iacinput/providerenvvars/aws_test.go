package providerenvvars

import (
	"context"
	"testing"

	awssdk "github.com/aws/aws-sdk-go-v2/aws"
	awsprovider "github.com/plantonhq/planton/catalog/aws"
	"github.com/plantonhq/planton/pkg/iac/provider/aws/awswebidentity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
)

// stubCreds is what the fake resolver returns; the web-identity arm must emit these as env vars.
var stubCreds = awssdk.Credentials{
	AccessKeyID:     "ASIASTUBACCESSKEY",
	SecretAccessKey: "stub-secret-access-key",
	SessionToken:    "stub-session-token",
}

// awsConfigYaml renders an AwsProviderConfig the way the runner injects it (protojson, camelCase);
// loadProviderConfigProto reads it back through YAMLToJSON -> protojson, so this exercises the same
// round-trip the live IaC input takes.
func awsConfigYaml(t *testing.T, cfg *awsprovider.AwsProviderConfig) []byte {
	t.Helper()
	b, err := protojson.Marshal(cfg)
	require.NoError(t, err)
	return b
}

// failingResolver fails the test if the STS exchange is reached (region-only, static, pulumi path).
func failingResolver(t *testing.T) awswebidentity.CredentialResolver {
	t.Helper()
	return func(_ context.Context, _ string,
		_ *awsprovider.AwsWebIdentityProviderConfig) (awssdk.Credentials, error) {
		t.Fatal("credential resolver must not be called for this case")
		return awssdk.Credentials{}, nil
	}
}

func TestLoadAwsEnvVars_WebIdentity_Resolve_EmitsTempCreds(t *testing.T) {
	cfg := &awsprovider.AwsProviderConfig{
		Region: "ap-south-1", // connection region (should be overridden by the resource region)
		WebIdentity: &awsprovider.AwsWebIdentityProviderConfig{
			WebIdentityToken: "eyJhbGciOiJSUzI1NiJ9.payload.sig",
			RoleArn:          "arn:aws:iam::123456789012:role/customer-oidc",
			SessionName:      "planton-oidc",
			Duration:         "1h",
		},
	}

	var gotRegion string
	resolve := func(_ context.Context, region string,
		_ *awsprovider.AwsWebIdentityProviderConfig) (awssdk.Credentials, error) {
		gotRegion = region
		return stubCreds, nil
	}

	env, err := loadAwsEnvVars(awsConfigYaml(t, cfg), true, "us-west-2",
		Options{Engine: EngineReadsEnvironment}, resolve)
	require.NoError(t, err)

	// The resource region wins over the connection region, and is what the exchange runs in.
	assert.Equal(t, "us-west-2", env["AWS_REGION"])
	assert.Equal(t, "us-west-2", gotRegion)
	assert.Equal(t, stubCreds.AccessKeyID, env["AWS_ACCESS_KEY_ID"])
	assert.Equal(t, stubCreds.SecretAccessKey, env["AWS_SECRET_ACCESS_KEY"])
	assert.Equal(t, stubCreds.SessionToken, env["AWS_SESSION_TOKEN"])
}

func TestLoadAwsEnvVars_WebIdentity_NotResolved_RegionOnly(t *testing.T) {
	// The pulumi path (EngineBuildsProviders): the in-program builder owns the exchange,
	// so the loader must NOT call STS and must emit region only.
	cfg := &awsprovider.AwsProviderConfig{
		WebIdentity: &awsprovider.AwsWebIdentityProviderConfig{
			WebIdentityToken: "eyJhbGciOiJSUzI1NiJ9.payload.sig",
			RoleArn:          "arn:aws:iam::123456789012:role/customer-oidc",
		},
	}

	env, err := loadAwsEnvVars(awsConfigYaml(t, cfg), true, "us-east-1",
		Options{Engine: EngineBuildsProviders}, failingResolver(t))
	require.NoError(t, err)

	assert.Equal(t, "us-east-1", env["AWS_REGION"])
	_, hasKey := env["AWS_ACCESS_KEY_ID"]
	assert.False(t, hasKey)
}

func TestLoadAwsEnvVars_StaticCredentials_WithSessionToken(t *testing.T) {
	cfg := &awsprovider.AwsProviderConfig{
		AccessKeyId:     "AKIAIOSFODNN7EXAMPLE",
		SecretAccessKey: "wJalrXUtnFEMIK7MDENGbPxRfiCYEXAMPLEKEY123",
		SessionToken:    "FQoGZXIvYXdzEXAMPLE",
	}

	env, err := loadAwsEnvVars(awsConfigYaml(t, cfg), true, "us-east-2",
		Options{Engine: EngineReadsEnvironment}, failingResolver(t))
	require.NoError(t, err)

	assert.Equal(t, "us-east-2", env["AWS_REGION"])
	assert.Equal(t, "AKIAIOSFODNN7EXAMPLE", env["AWS_ACCESS_KEY_ID"])
	assert.Equal(t, "wJalrXUtnFEMIK7MDENGbPxRfiCYEXAMPLEKEY123", env["AWS_SECRET_ACCESS_KEY"])
	// AWS_SESSION_TOKEN must be emitted for temporary static (ASIA) credentials.
	assert.Equal(t, "FQoGZXIvYXdzEXAMPLE", env["AWS_SESSION_TOKEN"])
}

func TestLoadAwsEnvVars_StaticCredentials_NoSessionToken(t *testing.T) {
	cfg := &awsprovider.AwsProviderConfig{
		AccessKeyId:     "AKIAIOSFODNN7EXAMPLE",
		SecretAccessKey: "wJalrXUtnFEMIK7MDENGbPxRfiCYEXAMPLEKEY123",
	}

	env, err := loadAwsEnvVars(awsConfigYaml(t, cfg), true, "us-east-2",
		Options{}, failingResolver(t))
	require.NoError(t, err)

	assert.Equal(t, "AKIAIOSFODNN7EXAMPLE", env["AWS_ACCESS_KEY_ID"])
	_, hasToken := env["AWS_SESSION_TOKEN"]
	assert.False(t, hasToken)
}

func TestLoadAwsEnvVars_RegionOnly_NoEmptyCredKeys(t *testing.T) {
	// runner auth mode: provider_config carries region/account but no credentials. The loader
	// must emit ONLY region -- an empty AWS_ACCESS_KEY_ID would poison the SDK ambient chain.
	cfg := &awsprovider.AwsProviderConfig{AccountId: "123456789012", Region: "ca-central-1"}

	env, err := loadAwsEnvVars(awsConfigYaml(t, cfg), true, "",
		Options{Engine: EngineReadsEnvironment}, failingResolver(t))
	require.NoError(t, err)

	// resourceRegion was empty, so the connection region is the documented fallback.
	assert.Equal(t, "ca-central-1", env["AWS_REGION"])
	_, hasKey := env["AWS_ACCESS_KEY_ID"]
	assert.False(t, hasKey)
	_, hasSecret := env["AWS_SECRET_ACCESS_KEY"]
	assert.False(t, hasSecret)
}

func TestLoadAwsEnvVars_NoProviderConfig_RegionFromTarget(t *testing.T) {
	// Standalone-CLI ambient case: no provider_config, but the empty provider block still needs
	// a region, so AWS_REGION must come from the resource's spec.region.
	env, err := loadAwsEnvVars(nil, false, "us-west-1",
		Options{Engine: EngineReadsEnvironment}, failingResolver(t))
	require.NoError(t, err)

	assert.Equal(t, "us-west-1", env["AWS_REGION"])
	assert.Len(t, env, 1)
}

func TestLoadAwsEnvVars_WebIdentity_ResolverError_Propagates(t *testing.T) {
	cfg := &awsprovider.AwsProviderConfig{
		WebIdentity: &awsprovider.AwsWebIdentityProviderConfig{
			WebIdentityToken: "eyJhbGciOiJSUzI1NiJ9.payload.sig",
			RoleArn:          "arn:aws:iam::123456789012:role/customer-oidc",
		},
	}
	resolve := func(_ context.Context, _ string,
		_ *awsprovider.AwsWebIdentityProviderConfig) (awssdk.Credentials, error) {
		return awssdk.Credentials{}, assert.AnError
	}

	_, err := loadAwsEnvVars(awsConfigYaml(t, cfg), true, "us-west-2",
		Options{Engine: EngineReadsEnvironment}, resolve)
	assert.Error(t, err)
}

func TestLoadAwsEnvVars_PermissionsBoundary_ReachesTheModulesAsTfVar(t *testing.T) {
	// A connection whose Access Granting names roles carries the boundary every role it creates
	// must carry. It is no provider argument, so the OpenTofu modules that create roles read it as
	// TF_VAR_permissions_boundary_arn -- whatever the credential mode, the pulumi path included.
	const boundary = "arn:aws:iam::123456789012:policy/planton-connection-boundary"
	for _, tc := range []struct {
		name   string
		cfg    *awsprovider.AwsProviderConfig
		engine Engine
	}{
		{"static keys", &awsprovider.AwsProviderConfig{
			AccessKeyId:            "AKIAIOSFODNN7EXAMPLE",
			SecretAccessKey:        "wJalrXUtnFEMIK7MDENGbPxRfiCYEXAMPLEKEY123",
			PermissionsBoundaryArn: boundary,
		}, EngineReadsEnvironment},
		{"region only", &awsprovider.AwsProviderConfig{
			Region:                 "us-east-1",
			PermissionsBoundaryArn: boundary,
		}, EngineReadsEnvironment},
		{"web identity, pulumi", &awsprovider.AwsProviderConfig{
			WebIdentity: &awsprovider.AwsWebIdentityProviderConfig{
				WebIdentityToken: "eyJhbGciOiJSUzI1NiJ9.payload.sig",
				RoleArn:          "arn:aws:iam::123456789012:role/customer-oidc",
			},
			PermissionsBoundaryArn: boundary,
		}, EngineBuildsProviders},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env, err := loadAwsEnvVars(awsConfigYaml(t, tc.cfg), true, "us-west-2",
				Options{Engine: tc.engine}, failingResolver(t))
			require.NoError(t, err)
			assert.Equal(t, boundary, env["TF_VAR_permissions_boundary_arn"])
		})
	}
}

func TestLoadAwsEnvVars_NoPermissionsBoundary_NoTfVar(t *testing.T) {
	// Without a boundary the variable stays at the modules' empty default: an empty
	// TF_VAR_permissions_boundary_arn is never emitted.
	cfg := &awsprovider.AwsProviderConfig{Region: "us-east-1"}

	env, err := loadAwsEnvVars(awsConfigYaml(t, cfg), true, "",
		Options{Engine: EngineReadsEnvironment}, failingResolver(t))
	require.NoError(t, err)

	_, has := env["TF_VAR_permissions_boundary_arn"]
	assert.False(t, has)
}

func TestLoadAwsEnvVars_AcceptedPermissionsBoundaries_ReachTheModulesAsATfVarList(t *testing.T) {
	// A connection that turns on Cluster add-on permissions names the other boundaries a role may
	// carry as its own. OpenTofu reads a list(string) TF_VAR_* as a JSON list.
	cfg := &awsprovider.AwsProviderConfig{
		Region:                          "us-east-1",
		PermissionsBoundaryArn:          "arn:aws:iam::123456789012:policy/planton-connection-boundary",
		AcceptedPermissionsBoundaryArns: []string{"arn:aws:iam::123456789012:policy/planton-acme-prod-cluster-addons-boundary"},
	}

	env, err := loadAwsEnvVars(awsConfigYaml(t, cfg), true, "",
		Options{Engine: EngineReadsEnvironment}, failingResolver(t))
	require.NoError(t, err)

	assert.Equal(t, `["arn:aws:iam::123456789012:policy/planton-acme-prod-cluster-addons-boundary"]`, env["TF_VAR_accepted_permissions_boundary_arns"])
}

func TestLoadAwsEnvVars_NoAcceptedPermissionsBoundaries_NoTfVar(t *testing.T) {
	cfg := &awsprovider.AwsProviderConfig{Region: "us-east-1"}

	env, err := loadAwsEnvVars(awsConfigYaml(t, cfg), true, "",
		Options{Engine: EngineReadsEnvironment}, failingResolver(t))
	require.NoError(t, err)

	_, has := env["TF_VAR_accepted_permissions_boundary_arns"]
	assert.False(t, has)
}
