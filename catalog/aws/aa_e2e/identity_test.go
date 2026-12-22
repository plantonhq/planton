package aa_e2e

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	permissionsv1 "github.com/plantonhq/planton/iac/catalogkindpermissions/v1"
	"github.com/plantonhq/planton/pkg/iac/permissions"
)

func TestTheLanePolicyHoldsExactlyTheHeldStatements(t *testing.T) {
	manifest := &permissionsv1.CatalogKindPermissions{Spec: &permissionsv1.CatalogKindPermissionsSpec{Aws: &permissionsv1.AwsPermissions{
		Statements: []*permissionsv1.AwsStatement{
			{Sid: "ManageDb", Actions: []string{"rds:CreateDBInstance"}, Resources: []string{"*"}},
			{Sid: "UseKey", Actions: []string{"kms:Decrypt"}, Resources: []string{"*"},
				Condition: &permissionsv1.PermissionCondition{SpecFieldSet: "kms_key_id"}},
		},
	}}}
	held := permissions.HeldGroups(manifest, []map[string]interface{}{{}})
	documents, err := declaredPolicyDocuments(manifest, held)
	if err != nil {
		t.Fatal(err)
	}
	if len(documents) != 1 {
		t.Fatalf("got %d documents, want 1", len(documents))
	}
	var doc struct {
		Statement []struct{ Sid string } `json:"Statement"`
	}
	if err := json.Unmarshal([]byte(documents[0]), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Statement) != 1 || doc.Statement[0].Sid != "ManageDb" {
		t.Fatalf("statements %+v: a condition the scenario never sets must stay out", doc.Statement)
	}
}

func TestALargeManifestSplitsAcrossManagedPolicies(t *testing.T) {
	var statements []*permissionsv1.AwsStatement
	for i := 0; i < 60; i++ {
		statements = append(statements, &permissionsv1.AwsStatement{
			Sid:     "S" + strings.Repeat("x", 3) + string(rune('A'+i%26)) + string(rune('A'+i/26)),
			Actions: []string{"ec2:DescribeInstances", "ec2:RunInstances", "ec2:TerminateInstances"}, Resources: []string{"arn:aws:ec2:*:*:instance/*"},
		})
	}
	manifest := &permissionsv1.CatalogKindPermissions{Spec: &permissionsv1.CatalogKindPermissionsSpec{Aws: &permissionsv1.AwsPermissions{Statements: statements}}}
	documents, err := declaredPolicyDocuments(manifest, permissions.Groups(manifest))
	if err != nil {
		t.Fatal(err)
	}
	if len(documents) < 2 {
		t.Fatalf("got %d documents, want the statements split", len(documents))
	}
	for _, d := range documents {
		if len(d) > managedPolicyLimit {
			t.Fatalf("a document of %d characters is past AWS's %d", len(d), managedPolicyLimit)
		}
	}
}

func TestOrganizationReachIsRefusedBeforeAnythingIsCreated(t *testing.T) {
	manifest := &permissionsv1.CatalogKindPermissions{Spec: &permissionsv1.CatalogKindPermissionsSpec{Aws: &permissionsv1.AwsPermissions{
		Statements: []*permissionsv1.AwsStatement{
			{Sid: "ManageAccounts", Actions: []string{"organizations:CreateAccount"}, Resources: []string{"*"}, Reach: permissionsv1.PermissionReach_organization},
		},
	}}}
	if _, err := declaredPolicyDocuments(manifest, permissions.Groups(manifest)); err == nil {
		t.Fatal("a statement reaching AWS Organizations must be refused")
	}
}

// Several test processes may share the account, so a user is a leftover
// only once it is older than any lane can run.
func TestOnlyIdentitiesOlderThanAnyLiveLaneAreLeftovers(t *testing.T) {
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	hourOld, oldest := now.Add(-time.Hour), now.Add(-13*time.Hour)
	if leftover(&hourOld, now) {
		t.Fatal("an hour-old identity may belong to a live lane")
	}
	if !leftover(&oldest, now) {
		t.Fatal("a 13-hour-old identity outlived every lane")
	}
	if leftover(nil, now) {
		t.Fatal("an unknown creation time is never a leftover")
	}
}
