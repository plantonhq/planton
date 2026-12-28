//go:build !codegen
// +build !codegen

package importmap

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	awsecrrepov1alpha1 "github.com/plantonhq/planton/catalog/aws/awsecrrepo/v1alpha1"
	kindv1 "github.com/plantonhq/planton/iac/catalogkindimportmap/v1"
	"github.com/plantonhq/planton/pkg/protobufyaml"
)

// recipe parses a test recipe written as the bundle writes it.
func recipe(t *testing.T, yaml string) *kindv1.CatalogKindImportRecipe {
	t.Helper()
	r := &kindv1.CatalogKindImportRecipe{}
	if err := protobufyaml.LoadYamlBytes([]byte(yaml), r); err != nil {
		t.Fatalf("parsing test recipe: %v", err)
	}
	return r
}

func tofuRows(t *testing.T, addresses ...string) []Row {
	t.Helper()
	var rows []Row
	for _, address := range addresses {
		row, ok := TofuRow(address)
		if !ok {
			t.Fatalf("TofuRow(%q) refused", address)
		}
		rows = append(rows, row)
	}
	return rows
}

const s3Recipe = `
map:
  values:
    - name: bucket
      derivations: [{from_metadata_name: true}, {from_arn_part: resource_id}]
      where_to_find: S3 console -> Buckets.
    - name: intelligent_tiering_name
      derivations: [{from_address_key: true}]
      where_to_find: S3 console -> Management.
resource_types:
  - {terraform_type: aws_s3_bucket, pulumi_type: "aws:s3/bucketV2:BucketV2", id_format: "{bucket}"}
  - {terraform_type: aws_s3_bucket_versioning, pulumi_type: "aws:s3/bucketVersioningV2:BucketVersioningV2", id_format: "{bucket}"}
  - terraform_type: aws_s3_bucket_intelligent_tiering_configuration
    id_format: "{bucket}:{intelligent_tiering_name}"
`

const vpcRecipe = `
map:
  values:
    - name: vpc_id
      derivations: [{from_output: vpc_id}, {from_arn_part: resource_id}]
      where_to_find: VPC console -> Your VPCs.
resource_types:
  - {terraform_type: aws_vpc, pulumi_type: "aws:ec2/vpc:Vpc", id_format: "{vpc_id}"}
`

func TestPlanImportDerivesEveryS3IDWithNothingTyped(t *testing.T) {
	rows := tofuRows(t, "aws_s3_bucket.this", "aws_s3_bucket_versioning.this[0]",
		`aws_s3_bucket_intelligent_tiering_configuration.this["archive"]`)
	plan := PlanImport(recipe(t, s3Recipe), rows, ResolveContext{MetadataName: "acme-orders"}, PlanOptions{})

	want := []string{"acme-orders", "acme-orders", "acme-orders:archive"}
	for i, entry := range plan.Entries {
		if entry.State != RowImports || entry.ID != want[i] {
			t.Errorf("row %s = state %v id %q, want imports by %q", entry.Row.Address, entry.State, entry.ID, want[i])
		}
	}
	if len(plan.ValueRequests) != 0 || !plan.Ready() {
		t.Errorf("a fully derived plan asks nothing and is ready; got %v ready=%v", plan.ValueRequests, plan.Ready())
	}
}

func TestPlanImportAsksExactlyWhatIsMissingThenAnArnFillsIt(t *testing.T) {
	r := recipe(t, vpcRecipe)
	rows := tofuRows(t, "aws_vpc.this")

	plan := PlanImport(r, rows, ResolveContext{MetadataName: "net"}, PlanOptions{})
	if got := plan.Entries[0]; got.State != RowNeedsValues || !reflect.DeepEqual(got.Needs, []string{"vpc_id"}) {
		t.Fatalf("the VPC row needs vpc_id; got %+v", got)
	}
	wantRequest := ValueRequest{Name: "vpc_id", WhereToFind: "VPC console -> Your VPCs.", ArnFills: true}
	if !reflect.DeepEqual(plan.ValueRequests, []ValueRequest{wantRequest}) {
		t.Errorf("value requests = %+v, want %+v", plan.ValueRequests, wantRequest)
	}
	if plan.Ready() {
		t.Error("a plan that still needs a value is not ready")
	}

	parts, ok := ArnParts("arn:aws:ec2:us-east-1:123456789012:vpc/vpc-0abc")
	if !ok {
		t.Fatal("ArnParts refused a VPC ARN")
	}
	plan = PlanImport(r, rows, ResolveContext{MetadataName: "net", ArnParts: parts}, PlanOptions{})
	if got := plan.Entries[0]; got.State != RowImports || got.ID != "vpc-0abc" {
		t.Errorf("the pasted ARN fills vpc_id; got %+v", got)
	}
}

func TestPlanImportPrefersDerivationsAndUsesTypedValuesOnlyAsTheFallback(t *testing.T) {
	r := recipe(t, vpcRecipe)
	rows := tofuRows(t, "aws_vpc.this")

	plan := PlanImport(r, rows, ResolveContext{
		Outputs:  map[string]string{"vpc_id": "vpc-from-output"},
		Supplied: map[string]string{"vpc_id": "vpc-typed"},
	}, PlanOptions{})
	if got := plan.Entries[0].ID; got != "vpc-from-output" {
		t.Errorf("a recorded output wins over a typed value; got %q", got)
	}

	plan = PlanImport(r, rows, ResolveContext{Supplied: map[string]string{"vpc_id": "vpc-typed"}}, PlanOptions{})
	if got := plan.Entries[0].ID; got != "vpc-typed" {
		t.Errorf("a typed value answers what nothing derives; got %q", got)
	}
}

func TestPlanImportReadsSpecFieldsAndConnectionFacts(t *testing.T) {
	r := recipe(t, `
map:
  values:
    - name: repository_name
      derivations: [{from_spec_field: repository_name}]
      where_to_find: ECR console.
    - name: project_id
      derivations: [{from_connection: project_id}]
      where_to_find: The project the connection deploys into.
resource_types:
  - {terraform_type: aws_ecr_repository, id_format: "{repository_name}"}
  - {terraform_type: google_project_service, id_format: "{project_id}/compute.googleapis.com"}
`)
	rows := tofuRows(t, "aws_ecr_repository.this", "google_project_service.compute")
	plan := PlanImport(r, rows, ResolveContext{
		Spec:            &awsecrrepov1alpha1.AwsEcrRepoSpec{RepositoryName: "team/app"},
		ConnectionFacts: map[string]string{"project_id": "acme-prod"},
	}, PlanOptions{})
	if got := plan.Entries[0].ID; got != "team/app" {
		t.Errorf("spec field: got %q", got)
	}
	if got := plan.Entries[1].ID; got != "acme-prod/compute.googleapis.com" {
		t.Errorf("connection fact: got %q", got)
	}
}

func TestPlanImportNeverBlocksOnAnOptionalPlaceholder(t *testing.T) {
	r := recipe(t, `
map:
  values:
    - name: table_name
      derivations: [{from_metadata_name: true}]
    - name: index_name
      where_to_find: The index, when the insights are an index's.
    - name: account_id
      derivations: [{from_arn_part: account_id}]
      where_to_find: The account.
resource_types:
  - terraform_type: aws_dynamodb_contributor_insights
    id_format: "name:{table_name}/index:{index_name?}/{account_id}"
`)
	rows := tofuRows(t, "aws_dynamodb_contributor_insights.this")
	plan := PlanImport(r, rows, ResolveContext{MetadataName: "orders", ArnParts: map[string]string{"account_id": "123456789012"}}, PlanOptions{})
	if got := plan.Entries[0]; got.State != RowImports || got.ID != "name:orders/index:/123456789012" {
		t.Errorf("optional segment renders empty; got %+v", got)
	}
}

func TestPlanImportSaysWhyRowsImportAnotherWay(t *testing.T) {
	r := recipe(t, `
map:
  values:
    - name: bucket
      derivations: [{from_metadata_name: true}]
resource_types:
  - {terraform_type: aws_s3_bucket, id_format: "{bucket}"}
  - terraform_type: aws_s3_bucket_policy_upsert
    not_importable_upstream_reason: "no Importer at v6.58.0; the Put is an idempotent upsert"
  - terraform_type: aws_eip_association
    not_importable_upstream_reason: "no Importer; AWS assigns the association ID"
    cloud_assigns_id: true
`)
	rows := tofuRows(t, "aws_s3_bucket.this", "aws_s3_bucket_policy_upsert.this", "aws_eip_association.this", "aws_unmapped_thing.this")
	plan := PlanImport(r, rows, ResolveContext{MetadataName: "b"}, PlanOptions{})

	wantStates := []RowState{RowImports, RowRecreated, RowCannotBeAdopted, RowGivesID}
	for i, entry := range plan.Entries {
		if entry.State != wantStates[i] {
			t.Errorf("row %s state %v, want %v", entry.Row.Address, entry.State, wantStates[i])
		}
		if entry.State != RowImports && entry.Reason == "" {
			t.Errorf("row %s carries no reason", entry.Row.Address)
		}
	}
	if plan.Ready() {
		t.Error("a plan with a row that can't be adopted is not ready")
	}
}

func TestTofuRowSkipsTrackersDataSourcesAndModules(t *testing.T) {
	for _, address := range []string{"terraform_data.replace_trigger", "data.aws_caller_identity.current", "module.vpc.aws_vpc.this"} {
		if _, ok := TofuRow(address); ok {
			t.Errorf("TofuRow(%q) took an address no import takes", address)
		}
	}
	row, ok := TofuRow("aws_subnet.private[2]")
	if !ok || row.Type != "aws_subnet" || row.LogicalName != "private" || !row.HasAddressIndex || row.AddressIndex != 2 || row.AddressKey != "" {
		t.Errorf("counted address parsed as %+v", row)
	}
}

const natsRecipe = `
map:
  values:
    - name: password_value
      tofu_resource_name: user
      derivations:
        - from_cluster_secret_key: {name_suffix: "-auth", key_from_address_key: true}
      where_to_find: SECRET MATERIAL — kubectl get secret <name>-auth.
resource_types:
  - {terraform_type: random_password, id_format: "{password_value}"}
`

func TestPlanImportReadsClusterSecretsAndHidesTheID(t *testing.T) {
	r := recipe(t, natsRecipe)
	rows := tofuRows(t, `random_password.user["app"]`)
	var read []string
	plan := PlanImport(r, rows, ResolveContext{
		MetadataName: "orders-nats",
		ReadClusterSecret: func(secretName, key string) (string, error) {
			read = append(read, secretName+"/"+key)
			return "s3cret", nil
		},
	}, PlanOptions{})

	entry := plan.Entries[0]
	if entry.State != RowImports || !entry.Hidden || entry.ID != "s3cret" {
		t.Errorf("a secret-derived ID imports, marked hidden; got %+v", entry)
	}
	if !reflect.DeepEqual(read, []string{"orders-nats-auth/app"}) {
		t.Errorf("the per-user key comes from the address key; read %v", read)
	}
}

func TestPlanImportNeverAsksForSecretMaterial(t *testing.T) {
	r := recipe(t, natsRecipe)
	rows := tofuRows(t, `random_password.user["app"]`)
	plan := PlanImport(r, rows, ResolveContext{
		MetadataName: "orders-nats",
		Supplied:     map[string]string{"password_value": "typed-secret"},
		ReadClusterSecret: func(string, string) (string, error) {
			return "", fmt.Errorf("%w: secrets \"orders-nats-auth\" not found", ErrSecretNotFound)
		},
	}, PlanOptions{})

	entry := plan.Entries[0]
	if entry.State != RowSecretUnreadable || entry.ID != "" {
		t.Fatalf("an unreadable Secret never falls back to a typed secret; got %+v", entry)
	}
	if !strings.Contains(entry.Reason, "the Secret orders-nats-auth, which isn't there") {
		t.Errorf("the reason names the Secret in words; got %q", entry.Reason)
	}
	if !strings.Contains(entry.Detail, `secrets "orders-nats-auth" not found`) {
		t.Errorf("the cluster's words stay in the detail; got %q", entry.Detail)
	}
	if plan.Ready() {
		t.Error("a row waiting on a Secret blocks the import")
	}
	if len(plan.ValueRequests) != 0 {
		t.Errorf("secret material is never requested; got %+v", plan.ValueRequests)
	}
}

func TestPlanImportHidesAnIDBuiltFromASecretTheCallerHolds(t *testing.T) {
	r := recipe(t, s3Recipe)
	rows := tofuRows(t, "aws_s3_bucket.this")
	plan := PlanImport(r, rows, ResolveContext{MetadataName: "token-in-name"}, PlanOptions{
		IsSecret: func(value string) bool { return value == "token-in-name" },
	})
	if entry := plan.Entries[0]; !entry.Hidden {
		t.Errorf("an ID built from a secret the caller holds is hidden; got %+v", entry)
	}
}

func TestPlanImportMatchesPulumiRowsByTypeToken(t *testing.T) {
	r := recipe(t, s3Recipe)
	rows := []Row{{
		Address:     "urn:pulumi:prod::bucket::aws:s3/bucketV2:BucketV2::acme-orders",
		Type:        "aws:s3/bucketV2:BucketV2",
		LogicalName: "acme-orders",
	}}
	plan := PlanImport(r, rows, ResolveContext{MetadataName: "acme-orders"}, PlanOptions{Engine: EnginePulumi})
	if entry := plan.Entries[0]; entry.State != RowImports || entry.ID != "acme-orders" {
		t.Errorf("Pulumi row = %+v", entry)
	}
}

func TestPlanImportResolvesLiteralsAndAddressKeySegments(t *testing.T) {
	r := recipe(t, `
map:
  values:
    - name: api_version
      derivations: [{from_address_key_segment: 0}]
    - name: kind
      derivations: [{from_address_key_segment: 1}]
    - name: name
      derivations: [{from_address_key_segment: 2}]
    - name: namespace
      derivations: [{from_address_key_segment: 3}]
resource_types:
  - {terraform_type: kubectl_manifest, id_format: "{api_version}//{kind}//{name}[//{namespace}]"}
`)
	rows := tofuRows(t, `kubectl_manifest.extra["v1//ConfigMap//app//data"]`, `kubectl_manifest.extra["rbac.authorization.k8s.io/v1//ClusterRole//reader"]`)
	plan := PlanImport(r, rows, ResolveContext{}, PlanOptions{})
	if got := plan.Entries[0].ID; got != "v1//ConfigMap//app//data" {
		t.Errorf("namespaced: %q", got)
	}
	if got := plan.Entries[1].ID; got != "rbac.authorization.k8s.io/v1//ClusterRole//reader" {
		t.Errorf("cluster-scoped drops its group: %q", got)
	}
}

func TestArnParts(t *testing.T) {
	cases := map[string]map[string]string{
		"arn:aws:s3:::my-bucket": {"resource_id": "my-bucket", "resource_name": "my-bucket", "account_id": "", "region": "", "arn": "arn:aws:s3:::my-bucket"},
		"arn:aws:lambda:us-east-1:123456789012:function:my-fn": {
			"resource_id": "my-fn", "resource_name": "my-fn", "account_id": "123456789012", "region": "us-east-1",
			"arn": "arn:aws:lambda:us-east-1:123456789012:function:my-fn"},
		"arn:aws:ecs:us-east-1:123456789012:service/cluster/app": {
			"resource_id": "cluster/app", "resource_name": "cluster/app", "account_id": "123456789012", "region": "us-east-1",
			"arn": "arn:aws:ecs:us-east-1:123456789012:service/cluster/app"},
	}
	for arn, want := range cases {
		got, ok := ArnParts("  " + arn + " ")
		if !ok || !reflect.DeepEqual(got, want) {
			t.Errorf("ArnParts(%q) = %v %v, want %v", arn, got, ok, want)
		}
	}
	for _, bad := range []string{"", "vpc-0abc", "arn:aws:ec2", "arn:aws:ec2:us-east-1:1:"} {
		if _, ok := ArnParts(bad); ok {
			t.Errorf("ArnParts(%q) accepted a non-ARN", bad)
		}
	}
}
