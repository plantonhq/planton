package module

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"os"
	"strings"

	"github.com/pkg/errors"
	"github.com/plantonhq/planton/pkg/iac/stagedassets/stagedpath"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/lambda"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/s3"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// packageCode points the function at spec.package, the zip the deploy
// machine staged from its OCI registry before the program ran
// (pkg/iac/stagedassets writes it where stagedpath.PackagePath names it).
// A package of 50 MB or less is uploaded directly as the function's code;
// with package_upload_bucket set, it is uploaded to that bucket first, as
// <function-name>/<digest>.zip, and the function reads it from S3 (the way
// past Lambda's direct-upload limit). The digest is in both the staged
// path and the object key, so a new package is a new code location and the
// same package plans no change. Mirrors the OpenTofu module's package
// locals.
func packageCode(ctx *pulumi.Context, locals *Locals, provider *aws.Provider, args *lambda.FunctionArgs) error {
	spec := locals.AwsLambda.Spec
	digest := spec.Package.GetDigest()
	path := stagedpath.PackagePath(digest)

	// The hash the function compares code by: the staged zip's own sha256,
	// as Lambda reports it, unless the spec names one.
	if spec.SourceCodeHash == "" {
		contents, err := os.ReadFile(path)
		if err != nil {
			return errors.Wrapf(err, "the package %s@%s is not staged at %s: it is pulled before the engine runs, "+
				"so deploy through the planton CLI or the platform, which stage it", spec.Package.GetRepository(), digest, path)
		}
		sum := sha256.Sum256(contents)
		args.SourceCodeHash = pulumi.String(base64.StdEncoding.EncodeToString(sum[:]))
	}

	bucket := spec.PackageUploadBucket.GetValue()
	if bucket == "" {
		args.Code = pulumi.NewFileArchive(path)
		return nil
	}
	object, err := s3.NewBucketObjectv2(ctx, "package", &s3.BucketObjectv2Args{
		Bucket: pulumi.String(bucket),
		Key:    pulumi.String(fmt.Sprintf("%s/%s.zip", locals.FunctionName, strings.TrimPrefix(digest, "sha256:"))),
		Source: pulumi.NewFileAsset(path),
		Tags:   pulumi.ToStringMap(locals.AwsTags),
	}, pulumi.Provider(provider))
	if err != nil {
		return errors.Wrapf(err, "failed to upload the package to s3://%s", bucket)
	}
	args.S3Bucket = object.Bucket
	args.S3Key = object.Key
	return nil
}
