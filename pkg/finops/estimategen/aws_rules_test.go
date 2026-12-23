package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"gopkg.in/yaml.v3"

	"github.com/plantonhq/planton/pkg/catalogkindreflect"
	"github.com/plantonhq/planton/pkg/finops/costderivation"
	"github.com/plantonhq/planton/pkg/finops/costestimator"
)

// TestAwsRulesBeyondThePresets pins billing facts no preset exercises, where
// a wrong rule still produces a believable figure: serverless capacity bills
// per instance, I/O-Optimized clusters buy instances at their own rate, and
// each disk type charges for performance differently. Quantities and the price
// entry are pinned, never a dollar figure, so a price refresh stays quiet.
func TestAwsRulesBeyondThePresets(t *testing.T) {
	book := loadBook(t, repoRoot(t), "aws")
	type line struct{ price, now, atMost string }
	cases := []struct {
		name, kind, spec string
		want             []line
	}{
		{
			"two serverless DocumentDB instances bill twice the floor", "awsdocumentdb",
			`{"region":"eu-central-1","serverlessV2Scaling":{"minCapacity":0.5,"maxCapacity":16},"instances":[{"name":"a","instanceClass":"db.serverless"},{"name":"b","instanceClass":"db.serverless"}]}`,
			[]line{{"docdb-serverless-dcu", "730", "23360"}},
		},
		{
			"two serverless Neptune instances on I/O-Optimized storage", "awsneptunecluster",
			`{"region":"eu-central-1","storageType":"iopt1","serverlessV2Scaling":{"minCapacity":1,"maxCapacity":8},"instances":[{"name":"a","instanceClass":"db.serverless"},{"name":"b","instanceClass":"db.serverless"}]}`,
			[]line{{"neptune-serverless-ncu-iopt1", "1460", "11680"}},
		},
		{
			"gp3 bills only what exceeds its included performance", "awsebsvolume",
			`{"region":"eu-central-1","type":"gp3","sizeGb":100,"iops":5000,"throughputMibps":253}`,
			[]line{{"ebs-gp3-storage", "100", ""}, {"ebs-gp3-iops", "2000", ""}, {"ebs-gp3-throughput", "0.125", ""}},
		},
		{
			"io1 bills every provisioned IOPS", "awsebsvolume",
			`{"region":"eu-central-1","type":"io1","sizeGb":100,"iops":1000}`,
			[]line{{"ebs-io1-storage", "100", ""}, {"ebs-io1-iops", "1000", ""}},
		},
		{
			"a table and its index bill the autoscaling range and the index's own capacity", "awsdynamodb",
			`{"region":"eu-central-1","provisionedThroughput":{"readCapacityUnits":10,"writeCapacityUnits":5},"autoscaling":{"read":{"minCapacity":5,"maxCapacity":100}},"globalSecondaryIndexes":[{"name":"g","provisionedThroughput":{"readCapacityUnits":3,"writeCapacityUnits":2}}]}`,
			[]line{{"dynamodb-provisioned-rcu", "5840", "75190"}, {"dynamodb-provisioned-wcu", "5110", ""}},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			manifest := specOf(t, c.kind, c.spec)
			rules, err := costderivation.Load(repoRoot(t), c.kind)
			if err != nil {
				t.Fatal(err)
			}
			got, refusal, err := costestimator.Evaluate(manifest, rules.GetSpec(), book, nil)
			if err != nil || refusal != nil {
				t.Fatalf("want a price, got refusal %v, error %v", refusal, err)
			}
			lines := map[string]line{}
			for _, l := range got.GetQuantityLines() {
				lines[l.GetPrice()] = line{l.GetPrice(), l.GetPricingQuantity(), l.GetAtMostQuantity()}
			}
			for _, want := range c.want {
				if lines[want.price] != want {
					t.Errorf("want %+v, got %+v", want, lines[want.price])
				}
			}
			if len(lines) != len(c.want) {
				t.Errorf("want %d lines, got %+v", len(c.want), lines)
			}
		})
	}
}

// TestAwsProxyReadsTheDatabaseBehindIt pins what a database proxy bills: the
// vCPUs of the instance or of every cluster member, at least two each, and at
// least eight capacity units for a serverless member. A proxy can sit in front
// of either resource, so each case states the one it is given.
func TestAwsProxyReadsTheDatabaseBehindIt(t *testing.T) {
	book := loadBook(t, repoRoot(t), "aws")
	rules, err := costderivation.Load(repoRoot(t), "awsrdsproxy")
	if err != nil {
		t.Fatal(err)
	}
	const instance = `"target":{"dbInstanceIdentifier":{"value":"orders"}}`
	const cluster = `"target":{"dbClusterIdentifier":{"value":"orders"}}`
	cases := []struct {
		name, spec             string
		link, linkKind, linked string
		want                   []string
		refused                string
	}{
		{"a small instance bills the two-vCPU minimum", instance, "instance", "awsrdsinstance",
			`{"region":"us-east-1","engine":"postgres","instanceClass":"db.t4g.micro"}`,
			[]string{"rds-proxy-vcpu-postgres x 1460"}, ""},
		{"every member of a cluster bills, and an extra endpoint bills each subnet",
			cluster + `,"endpoints":[{"name":"readers","vpcSubnetIds":[{"value":"a"},{"value":"b"}]}]`, "cluster", "awsrdscluster",
			`{"region":"us-east-1","engine":"aurora-mysql","instances":[{"name":"a","instanceClass":"db.r7g.2xlarge"},{"name":"b","instanceClass":"db.r6g.large"}]}`,
			[]string{"rds-proxy-vcpu-aurora-mysql x 7300", "vpc-endpoint-interface-hours x 1460"}, ""},
		{"a serverless member bills eight capacity units at least", cluster, "cluster", "awsrdscluster",
			`{"region":"us-east-1","engine":"aurora-postgresql","serverlessV2Scaling":{"minCapacity":0.5,"maxCapacity":32},"instances":[{"name":"a","instanceClass":"db.serverless"}]}`,
			[]string{"rds-proxy-acu-aurora-postgresql x 5840 up to 23360"}, ""},
		{"a Multi-AZ cluster keeps its machines to itself", cluster, "cluster", "awsrdscluster",
			`{"region":"us-east-1","engine":"mysql","dbClusterInstanceClass":"db.m6gd.large"}`, nil, "Multi-AZ"},
		{"a cluster that is not at hand", cluster, "", "", "", nil, "cluster"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			links := costestimator.Links{}
			if c.link != "" {
				linked := specOf(t, c.linkKind, c.linked)
				spec, err := costestimator.ManifestSpec(linked)
				if err != nil {
					t.Fatal(err)
				}
				links[c.link] = spec
			}
			manifest := specOf(t, "awsrdsproxy", `{"region":"us-east-1",`+c.spec+`}`)
			got, refusal, err := costestimator.Evaluate(manifest, rules.GetSpec(), book, links)
			if err != nil {
				t.Fatal(err)
			}
			if c.refused != "" {
				if refusal == nil || !strings.Contains(refusal.Reason, c.refused) {
					t.Fatalf("want a refusal naming %q, got %v", c.refused, refusal)
				}
				return
			}
			if refusal != nil {
				t.Fatalf("refused: %s", refusal.Reason)
			}
			if lines := describeLines(got); !slices.Equal(lines, c.want) {
				t.Errorf("lines %q, want %q", lines, c.want)
			}
		})
	}
}

func specOf(t *testing.T, kind, spec string) proto.Message {
	t.Helper()
	manifest, err := catalogkindreflect.NewInstance(catalogkindreflect.KindFromString(kind))
	if err != nil {
		t.Fatal(err)
	}
	if err := protojson.Unmarshal([]byte(`{"spec":`+spec+`}`), manifest); err != nil {
		t.Fatal(err)
	}
	return manifest
}

// TestPricingFilesUseNoYamlAliases keeps every pricing file readable outside
// Go. Go resolves an alias silently, while the platform's reader drops the
// whole file, so a kind would lose its price with every other gate green.
func TestPricingFilesUseNoYamlAliases(t *testing.T) {
	checked := 0
	err := filepath.WalkDir(filepath.Join(repoRoot(t), "catalog", "_pricing"), func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || filepath.Ext(path) != ".yaml" {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var doc yaml.Node
		if err := yaml.Unmarshal(raw, &doc); err != nil {
			return err
		}
		checked++
		if line := firstAliasLine(&doc); line != 0 {
			t.Errorf("%s:%d uses a YAML anchor or alias; write the block out in full", path, line)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked == 0 {
		t.Fatal("no pricing files were checked")
	}
}

func firstAliasLine(node *yaml.Node) int {
	if node.Kind == yaml.AliasNode || node.Anchor != "" {
		return node.Line
	}
	for _, child := range node.Content {
		if line := firstAliasLine(child); line != 0 {
			return line
		}
	}
	return 0
}
