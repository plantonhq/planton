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
// a second small table with a global and a local secondary index (also with
// point-in-time recovery), and one small object cost cents a month, and
// reusing them across runs keeps each restore lane from waiting for a
// recovery window to open. They are intentionally NOT torn down per run, and
// their names start with `planton-e2e-ddb-`, outside every lane's and every
// sweep's prefix.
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
	// DynamodbIndexedRestoreSourceNameEnvVar is the token the restore
	// scenarios that start from a table with indexes name their source with.
	DynamodbIndexedRestoreSourceNameEnvVar = "PLANTON_E2E_DDB_INDEXED_RESTORE_SOURCE_NAME"

	dynamodbRestoreSourceTable        = "planton-e2e-ddb-restore-source"
	dynamodbIndexedRestoreSourceTable = "planton-e2e-ddb-restore-source-indexed"
	dynamodbRestoreBackupName         = "planton-e2e-ddb-restore-backup"
	dynamodbImportBucket              = "planton-e2e-ddb-import"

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

// dynamodbSourceTable is one standing source table: how it is created and
// the items written into it.
type dynamodbSourceTable struct {
	create *dynamodb.CreateTableInput
	items  []map[string]ddbtypes.AttributeValue
}

// dynamodbRestoreSource is the plain source: a partition key and nothing
// else, the table every create-source lane but the indexed restores starts
// from.
func dynamodbRestoreSource() dynamodbSourceTable {
	table := dynamodbSourceTable{create: &dynamodb.CreateTableInput{
		TableName:            aws.String(dynamodbRestoreSourceTable),
		BillingMode:          ddbtypes.BillingModePayPerRequest,
		AttributeDefinitions: []ddbtypes.AttributeDefinition{dynamodbStringAttribute("pk")},
		KeySchema:            []ddbtypes.KeySchemaElement{{AttributeName: aws.String("pk"), KeyType: ddbtypes.KeyTypeHash}},
		Tags:                 []ddbtypes.Tag{{Key: aws.String("managed-by"), Value: aws.String("planton-e2e")}},
	}}
	for _, pk := range dynamodbFixtureItems {
		table.items = append(table.items, map[string]ddbtypes.AttributeValue{"pk": dynamodbString(pk)})
	}
	return table
}

// dynamodbIndexedRestoreSource is the source with indexes: a composite key,
// a global secondary index (gsi1, projecting every attribute) and a local
// secondary index (by-created, keys only). A restore makes AWS rebuild both
// on the new table, which is what a restored table's second plan has to
// agree with. The restore-point-in-time-with-indexes-declared scenario
// spells the same schema; change both together.
func dynamodbIndexedRestoreSource() dynamodbSourceTable {
	table := dynamodbSourceTable{create: &dynamodb.CreateTableInput{
		TableName:   aws.String(dynamodbIndexedRestoreSourceTable),
		BillingMode: ddbtypes.BillingModePayPerRequest,
		AttributeDefinitions: []ddbtypes.AttributeDefinition{
			dynamodbStringAttribute("pk"), dynamodbStringAttribute("sk"),
			dynamodbStringAttribute("gsi1pk"), dynamodbStringAttribute("createdAt"),
		},
		KeySchema: []ddbtypes.KeySchemaElement{
			{AttributeName: aws.String("pk"), KeyType: ddbtypes.KeyTypeHash},
			{AttributeName: aws.String("sk"), KeyType: ddbtypes.KeyTypeRange},
		},
		GlobalSecondaryIndexes: []ddbtypes.GlobalSecondaryIndex{{
			IndexName: aws.String("gsi1"),
			KeySchema: []ddbtypes.KeySchemaElement{
				{AttributeName: aws.String("gsi1pk"), KeyType: ddbtypes.KeyTypeHash},
				{AttributeName: aws.String("sk"), KeyType: ddbtypes.KeyTypeRange},
			},
			Projection: &ddbtypes.Projection{ProjectionType: ddbtypes.ProjectionTypeAll},
		}},
		LocalSecondaryIndexes: []ddbtypes.LocalSecondaryIndex{{
			IndexName: aws.String("by-created"),
			KeySchema: []ddbtypes.KeySchemaElement{
				{AttributeName: aws.String("pk"), KeyType: ddbtypes.KeyTypeHash},
				{AttributeName: aws.String("createdAt"), KeyType: ddbtypes.KeyTypeRange},
			},
			Projection: &ddbtypes.Projection{ProjectionType: ddbtypes.ProjectionTypeKeysOnly},
		}},
		Tags: []ddbtypes.Tag{{Key: aws.String("managed-by"), Value: aws.String("planton-e2e")}},
	}}
	for i, pk := range dynamodbFixtureItems {
		table.items = append(table.items, map[string]ddbtypes.AttributeValue{
			"pk":        dynamodbString("customer-1"),
			"sk":        dynamodbString(pk),
			"gsi1pk":    dynamodbString("status-open"),
			"createdAt": dynamodbString(fmt.Sprintf("2026-12-0%dT00:00:00Z", i+1)),
		})
	}
	return table
}

func dynamodbStringAttribute(name string) ddbtypes.AttributeDefinition {
	return ddbtypes.AttributeDefinition{AttributeName: aws.String(name), AttributeType: ddbtypes.ScalarAttributeTypeS}
}

func dynamodbString(value string) ddbtypes.AttributeValue {
	return &ddbtypes.AttributeValueMemberS{Value: value}
}

// EnsureDynamodbCreateSourceFixtures idempotently makes the standing source
// tables, the plain one's backup and the import object, and exports the five
// tokens. Call it from the DynamoDB test entrypoints BEFORE running
// scenarios; a second call in the same process finds the tokens set and
// returns at once.
func EnsureDynamodbCreateSourceFixtures(ctx context.Context) error {
	if os.Getenv(DynamodbRestoreSourceArnEnvVar) != "" && os.Getenv(DynamodbIndexedRestoreSourceNameEnvVar) != "" {
		return nil
	}

	region := firstNonEmpty(os.Getenv("E2E_AWS_REGION"), os.Getenv("AWS_REGION"), defaultRegion)
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		return errors.Wrap(err, "failed to load AWS config for the DynamoDB create-source fixtures")
	}
	ddb := dynamodb.NewFromConfig(cfg)

	sourceArn, err := ensureDynamodbSourceTable(ctx, ddb, dynamodbRestoreSource())
	if err != nil {
		return err
	}
	if _, err := ensureDynamodbSourceTable(ctx, ddb, dynamodbIndexedRestoreSource()); err != nil {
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
		// The indexed source is restored by name only; its ARN is not a token.
		DynamodbIndexedRestoreSourceNameEnvVar: dynamodbIndexedRestoreSourceTable,
	} {
		if err := os.Setenv(name, value); err != nil {
			return errors.Wrapf(err, "export %s", name)
		}
	}
	fmt.Printf("  [aws] DynamoDB create-source fixtures ready: tables %s and %s, backup %s, s3://%s/%s\n",
		dynamodbRestoreSourceTable, dynamodbIndexedRestoreSourceTable, backupArn, dynamodbImportBucket, DynamodbImportKeyPrefix)
	return nil
}

// ensureDynamodbSourceTable makes a source table, writes its items, turns
// point-in-time recovery on, and waits until AWS reports a latest restorable
// time, so a restore to the latest time can start at once. It returns the
// table's ARN.
func ensureDynamodbSourceTable(ctx context.Context, ddb *dynamodb.Client, table dynamodbSourceTable) (string, error) {
	name := aws.ToString(table.create.TableName)
	_, err := ddb.CreateTable(ctx, table.create)
	var inUse *ddbtypes.ResourceInUseException
	if err != nil && !errors.As(err, &inUse) {
		return "", errors.Wrapf(err, "create the restore source table %s", name)
	}
	waiter := dynamodb.NewTableExistsWaiter(ddb)
	described, err := waiter.WaitForOutput(ctx, &dynamodb.DescribeTableInput{TableName: aws.String(name)}, dynamodbFixtureWait)
	if err != nil {
		return "", errors.Wrapf(err, "wait for the restore source table %s", name)
	}

	for _, item := range table.items {
		if _, err := ddb.PutItem(ctx, &dynamodb.PutItemInput{TableName: aws.String(name), Item: item}); err != nil {
			return "", errors.Wrapf(err, "write an item to the restore source %s", name)
		}
	}

	if _, err := ddb.UpdateContinuousBackups(ctx, &dynamodb.UpdateContinuousBackupsInput{
		TableName:                        aws.String(name),
		PointInTimeRecoverySpecification: &ddbtypes.PointInTimeRecoverySpecification{PointInTimeRecoveryEnabled: aws.Bool(true)},
	}); err != nil {
		return "", errors.Wrapf(err, "turn on point-in-time recovery for the restore source %s", name)
	}
	if err := waitForDynamodbRecoveryWindow(ctx, ddb, name); err != nil {
		return "", err
	}
	return aws.ToString(described.Table.TableArn), nil
}

// waitForDynamodbRecoveryWindow polls until the source reports a latest
// restorable time: right after recovery is turned on, AWS refuses a restore
// to the latest time until the window has opened.
func waitForDynamodbRecoveryWindow(ctx context.Context, ddb *dynamodb.Client, table string) error {
	deadline := time.Now().Add(dynamodbFixtureWait)
	for {
		out, err := ddb.DescribeContinuousBackups(ctx, &dynamodb.DescribeContinuousBackupsInput{TableName: aws.String(table)})
		if err != nil {
			return errors.Wrapf(err, "read the recovery window of the restore source %s", table)
		}
		pitr := out.ContinuousBackupsDescription.PointInTimeRecoveryDescription
		if pitr != nil && pitr.PointInTimeRecoveryStatus == ddbtypes.PointInTimeRecoveryStatusEnabled && pitr.LatestRestorableDateTime != nil {
			return nil
		}
		if time.Now().After(deadline) {
			return errors.Errorf("the recovery window of the restore source %s did not open within %s", table, dynamodbFixtureWait)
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
