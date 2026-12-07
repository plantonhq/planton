package stagedassets

import (
	"context"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/pkg/errors"
	"github.com/plantonhq/planton/pkg/cloudflare/r2"
)

// r2Store reads objects through R2's S3-compatible API.
type r2Store struct {
	client *s3.Client
}

// openR2Store connects to the account's R2 S3 endpoint the way both Worker
// modules read r2_bundle: the connection's endpoint override, else the
// account's default endpoint; the connection's key pair, else the client's own
// credential chain; region "auto" and path-style addressing. Checksums are
// sent and verified only when an operation requires them, the setting R2's S3
// compatibility asks of aws-sdk-go-v2 clients.
func openR2Store(ctx context.Context, accountID string, creds R2Credentials) (ObjectStore, error) {
	endpoint := creds.Endpoint
	if endpoint == "" {
		endpoint = r2.S3Endpoint(accountID, "")
	}

	loadOpts := []func(*awsconfig.LoadOptions) error{awsconfig.WithRegion(r2.Region)}
	if creds.AccessKeyID != "" || creds.SecretAccessKey != "" {
		loadOpts = append(loadOpts, awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(creds.AccessKeyID, creds.SecretAccessKey, "")))
	}
	cfg, err := awsconfig.LoadDefaultConfig(ctx, loadOpts...)
	if err != nil {
		return nil, errors.Wrap(err, "failed to load the R2 client configuration")
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(endpoint)
		o.UsePathStyle = true
		o.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
		o.ResponseChecksumValidation = aws.ResponseChecksumValidationWhenRequired
	})
	return &r2Store{client: client}, nil
}

func (s *r2Store) ListKeys(ctx context.Context, bucket, prefix string) ([]string, error) {
	var keys []string
	pages := s3.NewListObjectsV2Paginator(s.client, &s3.ListObjectsV2Input{
		Bucket: aws.String(bucket),
		Prefix: aws.String(prefix),
	})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, obj := range page.Contents {
			keys = append(keys, aws.ToString(obj.Key))
		}
	}
	return keys, nil
}

func (s *r2Store) Open(ctx context.Context, bucket, key string) (io.ReadCloser, error) {
	out, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, err
	}
	return out.Body, nil
}
