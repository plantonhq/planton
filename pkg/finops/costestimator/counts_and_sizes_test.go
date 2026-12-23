package costestimator

import (
	"strings"
	"testing"

	ecstaskv1 "github.com/plantonhq/planton/catalog/aws/awsecstaskdefinition/v1alpha1"
	aksnodepoolv1 "github.com/plantonhq/planton/catalog/azure/azureaksnodepool/v1alpha1"
	containerappv1 "github.com/plantonhq/planton/catalog/azure/azurecontainerapp/v1alpha1"
	derivationv1 "github.com/plantonhq/planton/finops/catalogkindcostderivation/v1"
)

// Secrets are a map from a variable's name to its secret, and each entry
// bills: counting a map counts its entries, set or not.
func TestTheEntriesOfAMapAreCounted(t *testing.T) {
	container := &ecstaskv1.AwsEcsTaskDefinitionContainer{
		Secrets:      map[string]string{"DB_PASSWORD": "arn:a", "API_KEY": ""},
		PortMappings: []*ecstaskv1.AwsEcsTaskDefinitionPortMapping{{}},
	}
	sc := scope{current: container.ProtoReflect(), root: container.ProtoReflect()}

	for path, want := range map[string]int{"secrets": 2, "docker_labels": 0, "port_mappings": 1} {
		if got, err := sc.count(path); err != nil || got != want {
			t.Errorf("%s: counted %d, %v, want %d", path, got, err, want)
		}
	}
	if _, err := sc.count("image"); err == nil {
		t.Error("a single value has no entries to count")
	}
	sum, err := sc.sumOfCounts(&derivationv1.SumOfCounts{CountOf: []string{"secrets", "port_mappings"}, Included: "1"})
	if err != nil || sum.RatString() != "2" {
		t.Errorf("a list and a map together: %v, %v, want 2", sum, err)
	}
}

// A size nobody can read is the manifest's own problem: the estimate is
// refused in words the person can act on, never an error that loses the
// whole build its prices.
func TestASizeNobodyCanReadIsRefusedInPlainWords(t *testing.T) {
	const want = `"template.containers.cpu" is set to "a lot", which can't be read as a size`
	if err := unreadableSize("template.containers.cpu", "a lot"); err.Error() != want {
		t.Errorf("said %q, want %q", err, want)
	}

	pool := &aksnodepoolv1.AzureAksNodePoolSpec{VmSize: "large"}
	container := &containerappv1.AzureContainerAppContainer{Memory: "a lot"}
	factors := map[string]struct {
		sc     scope
		factor *derivationv1.QuantityFactor
	}{
		"a field": {
			scope{current: container.ProtoReflect(), root: container.ProtoReflect()},
			&derivationv1.QuantityFactor{Factor: &derivationv1.QuantityFactor_FieldValue{FieldValue: &derivationv1.FieldValue{
				FieldPath: "memory", SizeUnit: derivationv1.SizeUnit_memory_gib,
			}}},
		},
		"an excess": {
			scope{current: pool.ProtoReflect(), root: pool.ProtoReflect()},
			&derivationv1.QuantityFactor{Factor: &derivationv1.QuantityFactor_SubtractBaseline{SubtractBaseline: &derivationv1.SubtractBaseline{
				FieldPath: "vm_size", Baseline: "3000",
			}}},
		},
		"a table's bands": {
			scope{current: pool.ProtoReflect(), root: pool.ProtoReflect(), spec: &derivationv1.CatalogKindCostDerivationSpec{
				Tables: []*derivationv1.ValueTable{{Name: "sizes", Rows: []*derivationv1.ValueRow{{UpTo: "4", Values: map[string]string{"units": "1"}}}}},
			}},
			&derivationv1.QuantityFactor{Factor: &derivationv1.QuantityFactor_FromTable{FromTable: &derivationv1.TableValue{
				Table: "sizes", FieldPath: "vm_size", Column: "units",
			}}},
		},
	}
	for name, c := range factors {
		_, err := factorValue(c.sc, &derivationv1.LineRule{SkuMeter: "m"}, c.factor)
		refusal, broken := asRefusal(err)
		if refusal == nil || broken != nil || !strings.Contains(refusal.Reason, "can't be read as a size") {
			t.Errorf("%s: %v, want a refusal", name, err)
		}
	}
}
