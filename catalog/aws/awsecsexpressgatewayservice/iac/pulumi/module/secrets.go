package module

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/pkg/errors"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/secretsmanager"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// secretNameChars is what Secrets Manager accepts in a secret name.
var secretNameChars = regexp.MustCompile(`^[A-Za-z0-9/_+=.@-]+$`)

// keptSecret is one secret_value variable after its value is stored: the
// variable's name and the valueFrom the container reads, the secret's ARN
// pinned to the stored version.
type keptSecret struct {
	name      string
	valueFrom pulumi.StringOutput
}

// keepSecretValues keeps every secret_value variable in its own Secrets
// Manager secret named "<service>/<variable>", readable only by the execution
// role through the secret's resource policy (so the author's role needs no
// edit), and returns each variable's pinned valueFrom, in the order the
// variables were written.
//
// Two choices a reader would otherwise rediscover (the OpenTofu module's
// secrets.tf makes the same ones):
//   - The recovery window is zero. The copy is derived -- whoever supplied
//     the value holds it -- and a 30-day scheduled deletion would reserve the
//     name, so recreating a service with the same name would fail.
//   - valueFrom pins the version id ("<arn>:::<version-id>"). A changed value
//     stores a new version, the service's configuration changes, and AWS
//     rolls a new deployment: rotation is a deploy the platform sees.
func keepSecretValues(ctx *pulumi.Context, locals *Locals, provider pulumi.ProviderResource) ([]keptSecret, error) {
	spec := locals.Target.Spec
	policy, err := readableOnlyBy(spec.ExecutionRole.GetValue())
	if err != nil {
		return nil, err
	}
	var kept []keptSecret
	for _, variable := range spec.PrimaryContainer.GetEnvironment() {
		if variable.SecretValue == "" {
			continue
		}
		secretName := fmt.Sprintf("%s/%s", locals.ServiceName, variable.Name)
		if !secretNameChars.MatchString(secretName) || len(secretName) > 512 {
			return nil, errors.Errorf(
				"secret_value variable %s cannot be stored: Secrets Manager secret %s may hold only letters, digits and /_+=.@- and at most 512 characters -- rename the variable",
				variable.Name, secretName)
		}
		resourceName := "env-" + strings.ReplaceAll(secretName, "/", "-")
		secret, err := secretsmanager.NewSecret(ctx, resourceName, &secretsmanager.SecretArgs{
			Name:                 pulumi.String(secretName),
			Description:          pulumi.String(fmt.Sprintf("Value of %s for ECS Express service %s", variable.Name, locals.ServiceName)),
			RecoveryWindowInDays: pulumi.Int(0),
			Policy:               pulumi.String(policy),
			Tags:                 pulumi.ToStringMap(locals.AwsTags),
		}, pulumi.Provider(provider))
		if err != nil {
			return nil, errors.Wrapf(err, "failed to create Secrets Manager secret %s", secretName)
		}
		version, err := secretsmanager.NewSecretVersion(ctx, resourceName, &secretsmanager.SecretVersionArgs{
			SecretId:     secret.ID(),
			SecretString: pulumi.ToSecret(pulumi.String(variable.SecretValue)).(pulumi.StringOutput),
		}, pulumi.Provider(provider), pulumi.Parent(secret))
		if err != nil {
			return nil, errors.Wrapf(err, "failed to store the value of %s", secretName)
		}
		kept = append(kept, keptSecret{
			name:      variable.Name,
			valueFrom: pulumi.Sprintf("%s:::%s", secret.Arn, version.VersionId),
		})
	}
	return kept, nil
}

// readableOnlyBy is the resource policy that lets exactly one role -- the
// execution role the ECS agent fetches secrets as -- read the secret.
func readableOnlyBy(roleArn string) (string, error) {
	policy := map[string]interface{}{
		"Version": "2012-10-17",
		"Statement": []map[string]interface{}{{
			"Sid":       "ExecutionRoleReadsAtTaskStart",
			"Effect":    "Allow",
			"Principal": map[string]string{"AWS": roleArn},
			"Action":    "secretsmanager:GetSecretValue",
			"Resource":  "*",
		}},
	}
	document, err := json.Marshal(policy)
	if err != nil {
		return "", errors.Wrap(err, "failed to render the secret's resource policy")
	}
	return string(document), nil
}
