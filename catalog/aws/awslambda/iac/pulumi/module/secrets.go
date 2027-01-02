package module

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/pkg/errors"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/secretsmanager"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// secretVariables returns the value each spec.secrets variable carries: the
// ARN of a Secrets Manager secret, never the secret itself. Lambda has no way
// to put a secret's value in a variable without showing it in the function's
// configuration, so the function reads the value at runtime, as its execution
// role.
//
//   - value_from_secrets_manager names a secret that already exists (a
//     platform writes it there when the secret lives in the organization's
//     own Secrets Manager); the variable carries its ARN, and the module
//     grants nothing.
//   - secret_value is kept in a secret of the module's own, named
//     "<function>/<variable>", whose resource policy lets only the execution
//     role read it (so the author's role needs no edit). Its recovery window
//     is zero: the copy is derived -- whoever supplied the value holds it --
//     and a scheduled deletion would reserve the name, so recreating a
//     function of the same name would fail. A changed value stores a new
//     version under the same ARN, which the function reads on its next
//     fetch; the variable, and so the function's configuration, is
//     unchanged.
//
// The OpenTofu module's secrets.tf makes the same choices.
func secretVariables(ctx *pulumi.Context, locals *Locals, provider *aws.Provider) (pulumi.StringMap, error) {
	spec := locals.AwsLambda.Spec
	variables := pulumi.StringMap{}
	var policy string
	for _, variable := range spec.Secrets {
		if source := variable.ValueFromSecretsManager; source != nil {
			variables[variable.Name] = pulumi.String(source.Secret.GetValue())
			continue
		}
		if policy == "" {
			var err error
			if policy, err = readableOnlyBy(spec.RoleArn.GetValue()); err != nil {
				return nil, err
			}
		}
		secretName := fmt.Sprintf("%s/%s", locals.FunctionName, variable.Name)
		resourceName := "secret-" + strings.ReplaceAll(secretName, "/", "-")
		secret, err := secretsmanager.NewSecret(ctx, resourceName, &secretsmanager.SecretArgs{
			Name:                 pulumi.String(secretName),
			Description:          pulumi.String(fmt.Sprintf("Value of %s for Lambda function %s", variable.Name, locals.FunctionName)),
			RecoveryWindowInDays: pulumi.Int(0),
			Policy:               pulumi.String(policy),
			Tags:                 pulumi.ToStringMap(locals.AwsTags),
		}, pulumi.Provider(provider))
		if err != nil {
			return nil, errors.Wrapf(err, "failed to create Secrets Manager secret %s", secretName)
		}
		if _, err := secretsmanager.NewSecretVersion(ctx, resourceName, &secretsmanager.SecretVersionArgs{
			SecretId:     secret.ID(),
			SecretString: pulumi.ToSecret(pulumi.String(variable.SecretValue)).(pulumi.StringOutput),
		}, pulumi.Provider(provider), pulumi.Parent(secret)); err != nil {
			return nil, errors.Wrapf(err, "failed to store the value of %s", secretName)
		}
		variables[variable.Name] = secret.Arn
	}
	return variables, nil
}

// readableOnlyBy is the resource policy that lets exactly one role -- the
// function's execution role, which the code reads secrets as -- read the
// secret.
func readableOnlyBy(roleArn string) (string, error) {
	policy := map[string]interface{}{
		"Version": "2012-10-17",
		"Statement": []map[string]interface{}{{
			"Sid":       "ExecutionRoleReads",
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
