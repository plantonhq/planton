package aa_e2e

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	ddbtypes "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/pkg/errors"
)

// Standing fixtures for the DynamoDB create-source lanes. An AwsDynamodb
// table can start from another table's point-in-time state (by name or by
// ARN), from an on-demand backup, or from data in S3, and each path asks the
// deploying identity for actions the plain create never does. Those lanes
// need a source to start from that already exists when the lane begins:
// a kind can't be its own prerequisite, and a restore to the latest time
// needs a source whose point-in-time recovery has been on for minutes.
//
// The fixtures are STANDING account fixtures (the seeded-S3-bucket class): a
// three-item on-demand table with point-in-time recovery, one backup of it,
// and one small object cost cents a month, and reusing them across runs
// keeps each restore lane from waiting for a recovery window to open. They
// are intentionally NOT torn down per run, and their names start with
// `planton-e2e-ddb-`, outside every lane's and every sweep's prefix.
const (
	// DynamodbRestoreSourceNameEnvVar is the ${E2E_ENV:...} token the
	// point-in-time restore-by-name scenario names its source with.
	DynamodbRestoreSourceNameEnvVar = "PLANTON_E2E_DDB_RESTORE_SOURCE_NAME"
	// DynamodbRestoreSourceArnEnvVar is the token the restore-by-ARN
	// scenario names its source with.
	DynamodbRestoreSourceArnEnvVar = "PLANTON_E2E_DDB_RESTORE_SOURCE_ARN"
	// DynamodbBackupArnEnvVar is the token the restore-from-backup
	// scenario names its backup with.
	DynamodbBackupArnEnvVar = "PLANTON_E2E_DDB_BACKUP_ARN"
	// DynamodbImportBucketEnvVar is the token the S3-import scenario names
	// its source bucket with.
	DynamodbImportBucketEnvVar = "PLANTON_E2E_DDB_IMPORT_BUCKET"

	dynamodbRestoreSourceTable = "planton-e2e-ddb-restore-source"
	dynamodbRestoreBackupName  = "planton-e2e-ddb-restore-backup"
	dynamodbImportBucket       = "planton-e2e-ddb-import"

	// DynamodbImportKeyPrefix is where the import's one object lives; the
	// scenario spells it literally in spec.importTable.s3KeyPrefix.
	DynamodbImportKeyPrefix = "dynamodb-json/"

	// How long a first run waits for the new source's recovery window to
	// open and for its backup to become available. Later runs find both
	// ready and wait for nothing.
	dynamodbFixtureWait = 15 * time.Minute
)

// dynamodbFixtureItems are the source table's items, and the import's lines
// in DynamoDB JSON, so a restored or imported table holds data and the
// deploying identity's item actions are really exercised.
var dynamodbFixtureItems = []string{"order-1", "order-2", "order-3"}

// EnsureDynamodbCreateSourceFixtures idempotently makes the standing source
// table, its backup and the import object, and exports the four tokens. Call
// it from the DynamoDB test entrypoints BEFORE running scenarios.
func EnsureDynamodbCreateSourceFixtures(ctx context.Context) error {
	if os.Getenv(DynamodbRestoreSourceArnEnvVar) != "" {
		return nil
	}

	region := firstNonEmpty(os.Getenv("E2E_AWS_REGION"), os.Getenv("AWS_REGION"), defaultRegion)
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		return errors.Wrap(err, "failed to load AWS config for the DynamoDB create-source fixtures")
	}
	ddb := dynamodb.NewFromConfig(cfg)

	sourceArn, err := ensureDynamodbRestoreSource(ctx, ddb)
	if err != nil {
		return err
	}
	backupArn, err := ensureDynamodbRestoreBackup(ctx, ddb)
	if err != nil {
		return err
	}
	if err := ensureDynamodbImportObject(ctx, s3.NewFromConfig(cfg), region); err != nil {
		return err
	}

	for name, value := range map[string]string{
		DynamodbRestoreSourceNameEnvVar: dynamodbRestoreSourceTable,
		DynamodbRestoreSourceArnEnvVar:  sourceArn,
		DynamodbBackupArnEnvVar:         backupArn,
		DynamodbImportBucketEnvVar:      dynamodbImportBucket,
	} {
		if err := os.Setenv(name, value); err != nil {
			return errors.Wrapf(err, "export %s", name)
		}
	}
	fmt.Printf("  [aws] DynamoDB create-source fixtures ready: table %s, backup %s, s3://%s/%s\n",
		dynamodbRestoreSourceTable, backupArn, dynamodbImportBucket, DynamodbImportKeyPrefix)
	return nil
}

// ensureDynamodbRestoreSource makes the source table, writes its items, turns
// point-in-time recovery on, and waits until AWS reports a latest restorable
// time, so a restore to the latest time can start at once.
func ensureDynamodbRestoreSource(ctx context.Context, ddb *dynamodb.Client) (string, error) {
	_, err := ddb.CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName:            aws.String(dynamodbRestoreSourceTable),
		BillingMode:          ddbtypes.BillingModePayPerRequest,
		AttributeDefinitions: []ddbtypes.AttributeDefinition{{AttributeName: aws.String("pk"), AttributeType: ddbtypes.ScalarAttributeTypeS}},
		KeySchema:            []ddbtypes.KeySchemaElement{{AttributeName: aws.String("pk"), KeyType: ddbtypes.KeyTypeHash}},
		Tags:                 []ddbtypes.Tag{{Key: aws.String("managed-by"), Value: aws.String("planton-e2e")}},
	})
	var inUse *ddbtypes.ResourceInUseException
	if err != nil && !errors.As(err, &inUse) {
		return "", errors.Wrapf(err, "create the restore source table %s", dynamodbRestoreSourceTable)
	}
	waiter := dynamodb.NewTableExistsWaiter(ddb)
	described, err := waiter.WaitForOutput(ctx, &dynamodb.DescribeTableInput{TableName: aws.String(dynamodbRestoreSourceTable)}, dynamodbFixtureWait)
	if err != nil {
		return "", errors.Wrapf(err, "wait for the restore source table %s", dynamodbRestoreSourceTable)
	}

	for _, pk := range dynamodbFixtureItems {
		if _, err := ddb.PutItem(ctx, &dynamodb.PutItemInput{
			TableName: aws.String(dynamodbRestoreSourceTable),
			Item:      map[string]ddbtypes.AttributeValue{"pk": &ddbtypes.AttributeValueMemberS{Value: pk}},
		}); err != nil {
			return "", errors.Wrapf(err, "write item %s to the restore source", pk)
		}
	}

	if _, err := ddb.UpdateContinuousBackups(ctx, &dynamodb.UpdateContinuousBackupsInput{
		TableName:                        aws.String(dynamodbRestoreSourceTable),
		PointInTimeRecoverySpecification: &ddbtypes.PointInTimeRecoverySpecification{PointInTimeRecoveryEnabled: aws.Bool(true)},
	}); err != nil {
		return "", errors.Wrap(err, "turn on the restore source's point-in-time recovery")
	}
	if err := waitForDynamodbRecoveryWindow(ctx, ddb); err != nil {
		return "", err
	}
	return aws.ToString(described.Table.TableArn), nil
}

// waitForDynamodbRecoveryWindow polls until the source reports a latest
// restorable time: right after recovery is turned on, AWS refuses a restore
// to the latest time until the window has opened.
func waitForDynamodbRecoveryWindow(ctx context.Context, ddb *dynamodb.Client) error {
	deadline := time.Now().Add(dynamodbFixtureWait)
	for {
		out, err := ddb.DescribeContinuousBackups(ctx, &dynamodb.DescribeContinuousBackupsInput{TableName: aws.String(dynamodbRestoreSourceTable)})
		if err != nil {
			return errors.Wrap(err, "read the restore source's recovery window")
		}
		pitr := out.ContinuousBackupsDescription.PointInTimeRecoveryDescription
		if pitr != nil && pitr.PointInTimeRecoveryStatus == ddbtypes.PointInTimeRecoveryStatusEnabled && pitr.LatestRestorableDateTime != nil {
			return nil
		}
		if time.Now().After(deadline) {
			return errors.Errorf("the restore source's recovery window did not open within %s", dynamodbFixtureWait)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(20 * time.Second):
		}
	}
}

// ensureDynamodbRestoreBackup finds the source's named on-demand backup, or
// takes it, and waits until it is available to restore from.
func ensureDynamodbRestoreBackup(ctx context.Context, ddb *dynamodb.Client) (string, error) {
	listed, err := ddb.ListBackups(ctx, &dynamodb.ListBackupsInput{
		TableName:  aws.String(dynamodbRestoreSourceTable),
		BackupType: ddbtypes.BackupTypeFilterUser,
	})
	if err != nil {
		return "", errors.Wrap(err, "list the restore source's backups")
	}
	var backupArn string
	for _, b := range listed.BackupSummaries {
		if aws.ToString(b.BackupName) == dynamodbRestoreBackupName && b.BackupStatus != ddbtypes.BackupStatusDeleted {
			backupArn = aws.ToString(b.BackupArn)
			break
		}
	}
	if backupArn == "" {
		created, err := ddb.CreateBackup(ctx, &dynamodb.CreateBackupInput{
			TableName:  aws.String(dynamodbRestoreSourceTable),
			BackupName: aws.String(dynamodbRestoreBackupName),
		})
		if err != nil {
			return "", errors.Wrap(err, "take the restore source's backup")
		}
		backupArn = aws.ToString(created.BackupDetails.BackupArn)
	}

	deadline := time.Now().Add(dynamodbFixtureWait)
	for {
		out, err := ddb.DescribeBackup(ctx, &dynamodb.DescribeBackupInput{BackupArn: aws.String(backupArn)})
		if err != nil {
			return "", errors.Wrapf(err, "read backup %s", backupArn)
		}
		if out.BackupDescription.BackupDetails.BackupStatus == ddbtypes.BackupStatusAvailable {
			return backupArn, nil
		}
		if time.Now().After(deadline) {
			return "", errors.Errorf("backup %s was not available within %s", backupArn, dynamodbFixtureWait)
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(10 * time.Second):
		}
	}
}

// ensureDynamodbImportObject makes the import bucket and writes its one
// object: the fixture items as DynamoDB JSON lines, uncompressed.
func ensureDynamodbImportObject(ctx context.Context, client *s3.Client, region string) error {
	createInput := &s3.CreateBucketInput{Bucket: aws.String(dynamodbImportBucket)}
	// us-east-1 is the only region CreateBucket forbids a location
	// constraint for.
	if region != "us-east-1" {
		createInput.CreateBucketConfiguration = &s3types.CreateBucketConfiguration{
			LocationConstraint: s3types.BucketLocationConstraint(region),
		}
	}
	if _, err := client.CreateBucket(ctx, createInput); err != nil && !isS3BucketExists(err) {
		return errors.Wrapf(err, "create the import bucket %s", dynamodbImportBucket)
	}

	var lines bytes.Buffer
	for _, pk := range dynamodbFixtureItems {
		fmt.Fprintf(&lines, "{\"Item\":{\"pk\":{\"S\":%q}}}\n", pk)
	}
	if _, err := client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(dynamodbImportBucket),
		Key:    aws.String(DynamodbImportKeyPrefix + "items.json"),
		Body:   bytes.NewReader(lines.Bytes()),
	}); err != nil {
		return errors.Wrap(err, "write the import object")
	}
	return nil
}
