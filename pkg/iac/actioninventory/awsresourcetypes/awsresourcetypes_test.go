package awsresourcetypes

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/plantonhq/planton/pkg/iac/permissions"
)

func packageDir(t *testing.T) string {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot resolve caller path")
	}
	return filepath.Dir(thisFile)
}

// repoRoot resolves the repository root from this file's location so the
// test reads the live tree it ships in.
func repoRoot(t *testing.T) string {
	t.Helper()
	return filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(packageDir(t)))))
}

// TestEveryManifestActionIsKnown holds the snapshot to the catalog: every
// AWS action a committed permissions manifest names is in it, so a reader
// of a grant never meets a catalog action this package cannot place.
func TestEveryManifestActionIsKnown(t *testing.T) {
	snapshot, err := Load()
	if err != nil {
		t.Fatalf("loading the embedded snapshot: %v", err)
	}
	root := repoRoot(t)
	discovered, err := permissions.Discover(root)
	if err != nil {
		t.Fatalf("discovering permissions manifests: %v", err)
	}
	for provider, kinds := range discovered {
		for _, kind := range kinds {
			manifest, err := permissions.Load(root, provider, kind)
			if err != nil {
				t.Fatalf("%s/%s: %v", provider, kind, err)
			}
			for _, statement := range manifest.GetSpec().GetAws().GetStatements() {
				for _, action := range statement.GetActions() {
					if strings.ContainsAny(action, "*?") {
						continue
					}
					if _, known := snapshot.Applies(action, "*"); !known {
						t.Errorf("%s/%s: %s is not in %s -- run `make generate-action-inventory ARMS=aws-resource-types`", provider, kind, action, FileName)
					}
				}
			}
		}
	}
}

// TestTheEmbeddedSnapshotIsTheCommittedFile guards the embed against a
// stale build: what the package answers from is the file beside it.
func TestTheEmbeddedSnapshotIsTheCommittedFile(t *testing.T) {
	onDisk, err := os.ReadFile(filepath.Join(packageDir(t), FileName))
	if err != nil {
		t.Fatal(err)
	}
	if string(onDisk) != string(embedded) {
		t.Fatal("the embedded snapshot differs from the committed file")
	}
	snapshot, err := Parse(onDisk)
	if err != nil {
		t.Fatal(err)
	}
	if Render(snapshot) != string(onDisk) {
		t.Fatal("the committed snapshot is not in Render's canonical form -- regenerate it")
	}
}

// TestAnActionAppliesOnlyToItsOwnResourceTypes reads AWS's real record,
// through the embedded snapshot, for the statements that mix resource types
// of one service.
func TestAnActionAppliesOnlyToItsOwnResourceTypes(t *testing.T) {
	cases := []struct {
		action, pattern string
		applies         bool
	}{
		// The runner's ManageEcs statement: one service, three types.
		{"ecs:CreateService", "arn:aws:ecs:*:*:service/*/*", true},
		{"ecs:CreateService", "arn:aws:ecs:*:*:cluster/*", false},
		{"ecs:CreateService", "arn:aws:ecs:*:*:task-definition/*:*", false},
		{"ecs:CreateCluster", "arn:aws:ecs:*:*:cluster/*", true},
		{"ecs:CreateCluster", "arn:aws:ecs:*:*:service/*/*", false},
		{"ecs:ListTagsForResource", "arn:aws:ecs:*:*:task-definition/*:*", true},
		// ECS's one-segment service pattern still names services.
		{"ecs:CreateService", "arn:aws:ecs:*:*:service/*", true},
		// The addon's ManageAddon statement: tags are listed on an addon,
		// never on a pod identity association.
		{"eks:ListTagsForResource", "arn:aws:eks:*:*:addon/*", true},
		{"eks:ListTagsForResource", "arn:aws:eks:*:*:podidentityassociation/*", false},
		{"eks:TagResource", "arn:aws:eks:*:*:podidentityassociation/*", true},
		// IAM role names may carry a path.
		{"iam:CreateRole", "arn:aws:iam::*:role/service-role/*", true},
		{"iam:CreateRole", "arn:aws:iam::*:policy/*", false},
		// IAM matches action names case-insensitively.
		{"ECS:createservice", "arn:aws:ecs:*:*:service/*/*", true},
		// A task definition's ARN carries one more colon (family:revision), so a
		// region wildcard that slid into the next field would read the runner's
		// cluster and service patterns as task definitions.
		{"ecs:RegisterTaskDefinition", "arn:aws:ecs:*:*:task-definition/*:*", true},
		{"ecs:RegisterTaskDefinition", "arn:aws:ecs:*:*:task-definition/*", true},
		{"ecs:RegisterTaskDefinition", "arn:aws:ecs:*:*:cluster/*", false},
		{"ecs:RegisterTaskDefinition", "arn:aws:ecs:*:*:service/*/*", false},
	}
	for _, c := range cases {
		applies, known := Applies(c.action, c.pattern)
		if !known {
			t.Errorf("%s: not in the snapshot", c.action)
			continue
		}
		if applies != c.applies {
			t.Errorf("Applies(%s, %s) = %v, want %v", c.action, c.pattern, applies, c.applies)
		}
	}
}

func TestAnActionTheSnapshotDoesNotHoldIsUnknown(t *testing.T) {
	for _, action := range []string{"ecs:FrobnicateService", "nosuchservice:Get", "no-colon"} {
		if _, known := Applies(action, "*"); known {
			t.Errorf("%s: read as known", action)
		}
	}
}

// TestOverlapLeansTowardsApplies pins the matching rule: a placeholder
// never holds a ":", and in the ARN's first five fields never a "/"; a
// pattern's wildcard in those fields stays in its field when the pattern
// writes all five. So the literal text after the account tells two types
// apart while a resource name may hold a path. Past that the match leans
// towards applying: S3's bucket format overlaps an object pattern rather
// than risk reading a pattern as not applying when it does.
func TestOverlapLeansTowardsApplies(t *testing.T) {
	cases := []struct {
		pattern, format string
		overlaps        bool
	}{
		{"arn:aws:s3:::*/*", "arn:${Partition}:s3:::${BucketName}/${ObjectName}", true},
		{"arn:aws:s3:::*/*", "arn:${Partition}:s3:::${BucketName}", true},
		{"arn:aws:s3:::my-bucket/logs/*", "arn:${Partition}:s3:::${BucketName}/${ObjectName}", true},
		{"arn:aws:lambda:*:*:layer:*:*", "arn:${Partition}:lambda:${Region}:${Account}:layer:${LayerName}:${LayerVersion}", true},
		{"arn:aws:ecs:*:*:cluster/*", "arn:${Partition}:ecs:${Region}:${Account}:service/${ClusterName}/${ServiceName}", false},
		{"arn:aws:ecs:us-east-1:*:service/*", "arn:${Partition}:ecs:${Region}:${Account}:service/${ClusterName}/${ServiceName}", true},
		{"arn:aws:ecs:us-east-1:*:service/*", "arn:${Partition}:ec2:${Region}:${Account}:service/${ServiceName}", false},
		{"*", "arn:${Partition}:ecs:${Region}:${Account}:cluster/${ClusterName}", true},
		{"arn:aws:ecs:*:*:cluster/?", "arn:${Partition}:ecs:${Region}:${Account}:cluster/${ClusterName}", true},
		// An AWS-owned resource's account field is empty.
		{"arn:aws:ssm:*::document/*", "arn:${Partition}:ssm:${Region}:${Account}:document/${DocumentName}", true},
		// A pattern that writes all five fields keeps each wildcard in its field:
		// the region's "*" never reaches into the resource, so "cluster/" is never
		// read inside a task definition's revision.
		{"arn:aws:ecs:*:*:cluster/*", "arn:${Partition}:ecs:${Region}:${Account}:task-definition/${TaskDefinitionFamilyName}:${TaskDefinitionRevisionNumber}", false},
		{"arn:aws:ecs:*:*:service/*/*", "arn:${Partition}:ecs:${Region}:${Account}:task-definition/${TaskDefinitionFamilyName}:${TaskDefinitionRevisionNumber}", false},
		// Inside the resource a wildcard still crosses ":", as IAM's does: a
		// log group's pattern reaches its streams.
		{"arn:aws:logs:*:*:log-group:*", "arn:${Partition}:logs:${Region}:${Account}:log-group:${LogGroupName}:log-stream:${LogStreamName}", true},
		// A pattern that skips fields is IAM-legal (AWS allows a task definition on
		// it), and its wildcard spans them.
		{"arn:aws:ecs:*:task-definition/*", "arn:${Partition}:ecs:${Region}:${Account}:task-definition/${TaskDefinitionFamilyName}:${TaskDefinitionRevisionNumber}", true},
	}
	for _, c := range cases {
		if got := overlap(c.pattern, c.format); got != c.overlaps {
			t.Errorf("overlap(%s, %s) = %v, want %v", c.pattern, c.format, got, c.overlaps)
		}
	}
}

func TestParseRefusesABrokenSnapshot(t *testing.T) {
	good := `services:
  - prefix: ecs
    source_url: https://example
    source_modified: "2026-01-01"
    retrieved_on: "2026-01-02"
    actions:
      - "CreateService"
    resource_types:
      - name: "service"
        arn_formats:
          - "arn:${Partition}:ecs:${Region}:${Account}:service/${ClusterName}/${ServiceName}"
        actions:
          - "CreateService"
`
	if _, err := Parse([]byte(good)); err != nil {
		t.Fatalf("a well-formed snapshot was refused: %v", err)
	}
	broken := map[string]string{
		"a type names an action its service lacks": strings.Replace(good, "        actions:\n          - \"CreateService\"", "        actions:\n          - \"DeleteService\"", 1),
		"an unknown field":                         strings.Replace(good, "    actions:\n", "    unknown: 1\n    actions:\n", 1),
		"no services":                              "services: []\n",
	}
	for name, raw := range broken {
		if _, err := Parse([]byte(raw)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
