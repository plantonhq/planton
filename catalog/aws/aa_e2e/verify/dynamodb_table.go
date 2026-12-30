package verify

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	pkgerrors "github.com/pkg/errors"
)

// dynamodbTableVerifier verifies an AwsDynamodb table via DescribeTable,
// keyed on the table_name output. A table mid-deletion stays describable
// with a DELETING status before the service starts returning the typed
// ResourceNotFoundException -- the same lifecycle class as the RDS-shaped
// kinds -- so existence is "described AND not deleting", and absence
// accepts either signal. A global table exists only once every replica
// AWS lists is ACTIVE: a replica that failed to create leaves the table
// itself ACTIVE, and the deploy would otherwise read as proven.
type dynamodbTableVerifier struct{}

func (*dynamodbTableVerifier) IDOutputKey() string { return "table_name" }

func (*dynamodbTableVerifier) VerifyExists(ctx context.Context, cfg aws.Config, id, region string) error {
	table, err := describeLiveDynamodbTable(ctx, cfg, id, region)
	if err != nil {
		return pkgerrors.Wrapf(err, "awsdynamodb verify-exists failed for %q", id)
	}
	if table == nil {
		return pkgerrors.Errorf("awsdynamodb table %q not found after deploy", id)
	}
	if inactive := inactiveReplicas(table); len(inactive) > 0 {
		return pkgerrors.Errorf("awsdynamodb table %q is deployed but its replicas are not active: %s", id, strings.Join(inactive, ", "))
	}
	return nil
}

func (*dynamodbTableVerifier) VerifyAbsent(ctx context.Context, cfg aws.Config, id, region string) error {
	exists, err := dynamodbTableExists(ctx, cfg, id, region)
	if err != nil {
		return pkgerrors.Wrapf(err, "awsdynamodb verify-absent failed for %q", id)
	}
	if exists {
		return pkgerrors.Errorf("awsdynamodb table %q still exists after destroy", id)
	}
	return nil
}

// dynamodbTableExists reports whether the table is present and not
// already on its way out. A ResourceNotFoundException is treated as
// absent.
func dynamodbTableExists(ctx context.Context, cfg aws.Config, id, region string) (bool, error) {
	table, err := describeLiveDynamodbTable(ctx, cfg, id, region)
	return table != nil, err
}

// describeLiveDynamodbTable describes the table, or answers nil when it is
// absent or already on its way out.
func describeLiveDynamodbTable(ctx context.Context, cfg aws.Config, id, region string) (*types.TableDescription, error) {
	client := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
		if region != "" {
			o.Region = region
		}
	})
	out, err := client.DescribeTable(ctx, &dynamodb.DescribeTableInput{TableName: &id})
	if err != nil {
		var notFound *types.ResourceNotFoundException
		if errors.As(err, &notFound) {
			return nil, nil
		}
		return nil, err
	}
	if out.Table == nil {
		return nil, nil
	}
	if out.Table.TableStatus == types.TableStatusDeleting {
		return nil, nil
	}
	return out.Table, nil
}

// inactiveReplicas names every replica AWS lists that is not ACTIVE, with
// its status, so a failed replica reads as what it is.
func inactiveReplicas(table *types.TableDescription) []string {
	var inactive []string
	for _, replica := range table.Replicas {
		if replica.ReplicaStatus != types.ReplicaStatusActive {
			inactive = append(inactive, fmt.Sprintf("%s (%s)", aws.ToString(replica.RegionName), replica.ReplicaStatus))
		}
	}
	return inactive
}
