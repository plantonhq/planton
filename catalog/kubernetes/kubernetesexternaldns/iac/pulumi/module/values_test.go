package module

import (
	"encoding/json"
	"reflect"
	"testing"

	kubernetesprovider "github.com/plantonhq/planton/catalog/kubernetes"
	kubernetesexternaldnsv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesexternaldns/v1alpha1"
	"github.com/plantonhq/planton/shared"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
	"google.golang.org/protobuf/proto"
)

// These tests pin the listener-set switch: on, the chart value that adds
// the controller's --gateway-listener-sets flag and its permission to read
// ListenerSets is rendered; off, nothing is, so the chart keeps its own
// default. The OpenTofu twin renders the same key from the same field.

func listenerSetLocals(on bool) *Locals {
	return initializeLocals(nil, &kubernetesexternaldnsv1alpha1.KubernetesExternalDnsIacInput{
		Target: &kubernetesexternaldnsv1alpha1.KubernetesExternalDns{
			Metadata: &shared.CatalogObjectMetadata{Name: "external-dns"},
			Spec: &kubernetesexternaldnsv1alpha1.KubernetesExternalDnsSpec{
				Namespace: &foreignkeyv1.StringValueOrRef{
					LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: "external-dns"},
				},
				DnsProvider: &kubernetesexternaldnsv1alpha1.KubernetesExternalDnsSpec_InMemory{
					InMemory: &kubernetesexternaldnsv1alpha1.KubernetesExternalDnsInMemory{},
				},
				Sources:             []string{"gateway-httproute"},
				GatewayListenerSets: on,
			},
		},
	})
}

func TestListenerSetsRenderTheChartsSwitch(t *testing.T) {
	values, err := buildHelmValues(listenerSetLocals(true))
	if err != nil {
		t.Fatalf("buildHelmValues: %v", err)
	}
	if values["enableGatewayListenerSets"] != true {
		t.Errorf("enableGatewayListenerSets = %v, want true", values["enableGatewayListenerSets"])
	}
}

func TestListenerSetsOffRenderNothing(t *testing.T) {
	values, err := buildHelmValues(listenerSetLocals(false))
	if err != nil {
		t.Fatalf("buildHelmValues: %v", err)
	}
	if _, present := values["enableGatewayListenerSets"]; present {
		t.Errorf("enableGatewayListenerSets rendered while off: %v", values["enableGatewayListenerSets"])
	}
}

// Resources and tolerations reach the chart under Kubernetes' own keys, so
// every resource name a user sets (here ephemeral-storage) is rendered.
func TestResourcesAndTolerationsTakeKubernetesOwnKeys(t *testing.T) {
	locals := listenerSetLocals(false)
	locals.Spec.Resources = &kubernetesprovider.KubernetesCoreV1ApiResourceRequirements{
		Requests: map[string]string{"cpu": "50m", "ephemeral-storage": "1Gi"},
		Limits:   map[string]string{"memory": "128Mi"},
	}
	locals.Spec.Tolerations = []*kubernetesprovider.KubernetesCoreV1ApiToleration{
		{Key: "dedicated", Operator: proto.String("Equal"), Value: "dns", Effect: proto.String("NoExecute"), TolerationSeconds: proto.Int64(60)},
	}
	values, err := buildHelmValues(locals)
	if err != nil {
		t.Fatalf("buildHelmValues: %v", err)
	}
	wantResources := map[string]interface{}{
		"requests": map[string]interface{}{"cpu": "50m", "ephemeral-storage": "1Gi"},
		"limits":   map[string]interface{}{"memory": "128Mi"},
	}
	if !reflect.DeepEqual(values["resources"], wantResources) {
		t.Errorf("resources = %#v, want %#v", values["resources"], wantResources)
	}
	want := `[{"effect":"NoExecute","key":"dedicated","operator":"Equal","tolerationSeconds":60,"value":"dns"}]`
	if got, _ := json.Marshal(values["tolerations"]); string(got) != want {
		t.Errorf("tolerations = %s, want %s", got, want)
	}
}
