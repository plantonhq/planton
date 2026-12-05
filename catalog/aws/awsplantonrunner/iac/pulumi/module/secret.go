package module

import (
	"encoding/json"
	"fmt"

	"github.com/pkg/errors"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/iam"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/secretsmanager"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// tokenSecret stores the runner token in Secrets Manager. The container
// never sees the token in its launch configuration: the task definition
// carries only this secret's ARN, and the ECS agent fetches the value at
// task start through the execution role -- so reading the task definition
// (a common, low-sensitivity permission) reveals nothing. The token
// authorizes JOINING and is never the runner's identity: the runner
// presents it once per enrollment, registers itself, and receives its own
// individually revocable identity from the control plane.
//
// Only the execution role reads the secret, through the secret's own
// resource policy. The role carries no inline policy: writing one is a power
// no connection can limit to a list of roles, so a module that wrote one
// could never deploy through a connection whose Access Granting names roles.
// Within one account the resource policy alone admits the read; when the
// role carries the connection's permissions boundary, the boundary must
// allow it too.
func tokenSecret(ctx *pulumi.Context, locals *Locals, provider *aws.Provider, executionRole *iam.Role) (*secretsmanager.Secret, error) {
	runnerName := locals.AwsPlantonRunner.Metadata.Name

	// Zero recovery window: the token is re-mintable credential material,
	// not data. Secrets Manager's default 30-day soft-delete would block
	// re-creating a same-named runner for a month after a destroy, with
	// no compensating benefit for a value that can simply be re-issued.
	createdSecret, err := secretsmanager.NewSecret(ctx,
		"token-secret",
		&secretsmanager.SecretArgs{
			Name:                 pulumi.String(fmt.Sprintf("%s-token", runnerName)),
			Description:          pulumi.String(fmt.Sprintf("Runner token for Planton runner '%s'", runnerName)),
			RecoveryWindowInDays: pulumi.Int(0),
			Policy:               executionRole.Arn.ApplyT(readableOnlyBy).(pulumi.StringOutput),
			Tags:                 pulumi.ToStringMap(locals.AwsTags),
		},
		pulumi.Provider(provider))
	if err != nil {
		return nil, errors.Wrap(err, "failed to create secret")
	}

	_, err = secretsmanager.NewSecretVersion(ctx,
		"token-secret-value",
		&secretsmanager.SecretVersionArgs{
			SecretId:     createdSecret.ID(),
			SecretString: pulumi.String(locals.AwsPlantonRunner.Spec.GetToken()),
		},
		pulumi.Provider(provider),
		pulumi.Parent(createdSecret))
	if err != nil {
		return nil, errors.Wrap(err, "failed to store secret value")
	}

	return createdSecret, nil
}

// readableOnlyBy is the token secret's resource policy: exactly one role --
// the execution role the ECS agent fetches the token as -- may read it.
// Matches the Terraform module statement for statement.
func readableOnlyBy(roleArn string) (string, error) {
	document, err := json.Marshal(map[string]interface{}{
		"Version": "2012-10-17",
		"Statement": []map[string]interface{}{{
			"Sid":       "ExecutionRoleReadsAtTaskStart",
			"Effect":    "Allow",
			"Principal": map[string]string{"AWS": roleArn},
			"Action":    "secretsmanager:GetSecretValue",
			"Resource":  "*",
		}},
	})
	if err != nil {
		return "", errors.Wrap(err, "failed to render the token secret's resource policy")
	}
	return string(document), nil
}
