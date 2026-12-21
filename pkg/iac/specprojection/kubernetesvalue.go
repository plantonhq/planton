package specprojection

import "google.golang.org/protobuf/proto"

// KubernetesValue renders one of Kubernetes' own typed messages (an exact
// KubernetesCoreV1Api* type such as ResourceRequirements, or a block shaped
// like one) as the value a chart or a manifest takes: Kubernetes' own keys,
// unset fields dropped, 64-bit integers as numbers, references resolved to
// their value. It returns nil for an unset or empty message, so a caller
// leaves the key out and the chart's (or the module's) default applies.
//
// The OpenTofu twin receives the same rendering in its tfvars (the field is a
// Kubernetes type, so the tfvars converter projects it the same way) and
// passes it through; the two engines therefore send the same document.
func KubernetesValue(msg proto.Message) (map[string]interface{}, error) {
	if msg == nil || !msg.ProtoReflect().IsValid() {
		return nil, nil
	}
	out, err := Project(msg, JSONKeys)
	if err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

// KubernetesValues renders a repeated Kubernetes-typed field (tolerations,
// topology spread constraints) as the list a chart or a pod spec takes. It
// returns nil for an empty list.
func KubernetesValues[T proto.Message](items []T) ([]interface{}, error) {
	if len(items) == 0 {
		return nil, nil
	}
	out := make([]interface{}, 0, len(items))
	for _, item := range items {
		m, err := Project(item, JSONKeys)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}
