package module

import (
	"github.com/pkg/errors"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/elasticache"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// noPasswordRequired is the spec's authentication type for a user that signs in
// without a password.
const noPasswordRequired = "no-password-required"

// user provisions the aws_elasticache_user. The modeled surface maps
// one-to-one onto AWS's CreateUser call: identity (user id + user name +
// engine), the ACL access string, and exactly one authentication mode.
func user(ctx *pulumi.Context, locals *Locals, provider pulumi.ProviderResource) error {
	spec := locals.AwsElasticacheUser.Spec

	args := &elasticache.UserArgs{
		// The AWS user id is create-time immutable and doubles as the
		// Pulumi resource name -- metadata.name on both engines.
		UserId: pulumi.String(locals.UserId),
		// user_name is what clients present in AUTH; it is NOT unique
		// per user (AWS unions credentials of same-named users), which
		// is why it is a spec field instead of reusing metadata.name.
		UserName:     pulumi.String(spec.UserName),
		Engine:       pulumi.String(spec.Engine),
		AccessString: pulumi.String(storedAccessString(spec.AccessString)),
		Tags:         pulumi.ToStringMap(locals.AwsTags),
	}

	if spec.AuthenticationMode.Type == noPasswordRequired {
		// A user without a password travels on the flat argument, never on
		// the authentication mode: AWS reports the type back as
		// "no-password", which the input vocabulary does not contain, so it
		// would show a change on every plan. The argument is never read
		// back. The price is that a password added outside Planton to such a
		// user does not show as a change.
		args.NoPasswordRequired = pulumi.Bool(true)
	} else {
		// Passwords are only present for the "password" type; CEL guarantees
		// the other types carry none.
		authMode := &elasticache.UserAuthenticationModeArgs{
			Type: pulumi.String(spec.AuthenticationMode.Type),
		}
		if len(spec.AuthenticationMode.Passwords) > 0 {
			authMode.Passwords = pulumi.ToStringArray(spec.AuthenticationMode.Passwords)
		}
		args.AuthenticationMode = authMode
	}

	created, err := elasticache.NewUser(ctx, locals.UserId, args, pulumi.Provider(provider))
	if err != nil {
		return errors.Wrap(err, "failed to create user")
	}

	ctx.Export(OpUserId, created.UserId)
	ctx.Export(OpArn, created.Arn)
	ctx.Export(OpUserName, created.UserName)

	return nil
}
