package module

import (
	"testing"

	kubernetesflagdv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesflagd/v1alpha1"
	"github.com/plantonhq/planton/shared"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
)

func lit(v string) *foreignkeyv1.StringValueOrRef {
	return &foreignkeyv1.StringValueOrRef{LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: v}}
}

func TestTheServiceMonitorSelectsTheService(t *testing.T) {
	locals, err := initializeLocals(&kubernetesflagdv1alpha1.KubernetesFlagdIacInput{Target: &kubernetesflagdv1alpha1.KubernetesFlagd{
		Metadata: &shared.CatalogObjectMetadata{Name: "flagd"},
		Spec: &kubernetesflagdv1alpha1.KubernetesFlagdSpec{
			Namespace: lit("flags"),
			Sources: []*kubernetesflagdv1alpha1.KubernetesFlagdSource{
				{Kind: &kubernetesflagdv1alpha1.KubernetesFlagdSource_ConfigMap{ConfigMap: &kubernetesflagdv1alpha1.KubernetesFlagdConfigMapSource{
					ConfigMapName: lit("release-flags"), Key: lit("flags.flagd.json"),
				}}},
			},
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	labels := serviceLabels(locals)
	for k, v := range locals.SelectorLabels {
		if labels[k] != v {
			t.Fatalf("the ServiceMonitor selects the Service by %s=%s, which the Service does not carry: %v", k, v, labels)
		}
	}
	for k, v := range locals.Labels {
		if labels[k] != v {
			t.Fatalf("the Service lost its Planton label %s: %v", k, labels)
		}
	}
}
