package specprojection

import (
	"encoding/json"
	"testing"

	kubernetesv1 "github.com/plantonhq/planton/catalog/kubernetes"
	operatorv1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesperconamongooperator/v1alpha1"
)

// Kubernetes' own types render in Kubernetes' spelling in every kind: a
// snake_case projection (a module's tfvars) writes a curated message's keys
// in snake_case, and an exact core/v1 message under it in Kubernetes' JSON,
// 64-bit integers as numbers. A module then reads Kubernetes' type as
// Kubernetes spells it, never re-spelled by hand.
func TestProject_KubernetesAPIMessagesKeepKubernetesSpelling(t *testing.T) {
	mount := &kubernetesv1.VolumeMount{
		Name:      "bundle",
		MountPath: "/etc/ssl/bundle",
		ClusterTrustBundle: &kubernetesv1.ClusterTrustBundleVolumeSource{
			SignerName:    "example.com/signer",
			LabelSelector: &kubernetesv1.KubernetesCoreV1ApiLabelSelector{MatchLabels: map[string]string{"team": "payments"}},
		},
	}
	got, err := Project(mount, SnakeCaseKeys)
	if err != nil {
		t.Fatal(err)
	}
	ctb, _ := got["cluster_trust_bundle"].(map[string]interface{})
	selector, _ := ctb["label_selector"].(map[string]interface{})
	if _, curated := ctb["signer_name"]; !curated || selector == nil {
		t.Fatalf("the curated message keeps snake_case keys: %s", asJSON(got))
	}
	if labels, ok := selector["matchLabels"].(map[string]interface{}); !ok || labels["team"] != "payments" {
		t.Errorf("the exact selector keeps Kubernetes' keys: %s", asJSON(got))
	}
	if _, snaked := selector["match_labels"]; snaked {
		t.Errorf("the exact selector must not be re-spelled: %s", asJSON(got))
	}

	seconds := int64(300)
	spec := &operatorv1.KubernetesPerconaMongoOperatorSpec{
		Tolerations: []*kubernetesv1.KubernetesCoreV1ApiToleration{{Key: "dedicated", TolerationSeconds: &seconds}},
	}
	got, err = Project(spec, SnakeCaseKeys)
	if err != nil {
		t.Fatal(err)
	}
	tolerations, _ := got["tolerations"].([]interface{})
	if len(tolerations) != 1 {
		t.Fatalf("tolerations: %s", asJSON(got))
	}
	toleration, _ := tolerations[0].(map[string]interface{})
	if n, ok := toleration["tolerationSeconds"].(float64); !ok || n != 300 {
		t.Errorf("an exact type's 64-bit integer is a number under Kubernetes' key: %s", asJSON(got))
	}
}

func TestIsKubernetesAPIMessage(t *testing.T) {
	if !IsKubernetesAPIMessage((&kubernetesv1.KubernetesCoreV1ApiAffinity{}).ProtoReflect().Descriptor()) {
		t.Error("the exact library's Affinity is Kubernetes' own type")
	}
	if IsKubernetesAPIMessage((&kubernetesv1.WorkloadPod{}).ProtoReflect().Descriptor()) {
		t.Error("Planton's own workload pod envelope is not")
	}
}

func asJSON(v interface{}) string {
	b, _ := json.Marshal(v)
	return string(b)
}
