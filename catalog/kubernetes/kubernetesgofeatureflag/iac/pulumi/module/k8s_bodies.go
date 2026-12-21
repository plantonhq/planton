package module

import (
	kubernetesprovider "github.com/plantonhq/planton/catalog/kubernetes"
	"github.com/plantonhq/planton/pkg/iac/specprojection"
	"google.golang.org/protobuf/proto"
)

// The chart passes nodeSelector, tolerations, affinity, podSecurityContext
// and securityContext straight through with toYaml. The spec types them with
// Kubernetes' own messages, so they are written as Kubernetes writes them
// (specprojection, Kubernetes JSON keys); the Terraform module receives the
// same rendering in its tfvars and passes it through.

// projected renders one Kubernetes-typed message in Kubernetes JSON. Returns
// nil for an unset or empty message, so the value is left to the chart.
func projected(msg proto.Message) (map[string]interface{}, error) {
	if msg == nil || !msg.ProtoReflect().IsValid() {
		return nil, nil
	}
	out, err := specprojection.Project(msg, specprojection.JSONKeys)
	if err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

// projectedList renders a repeated Kubernetes-typed field as a list. Returns
// nil for an empty list.
func projectedList[T proto.Message](items []T) ([]interface{}, error) {
	if len(items) == 0 {
		return nil, nil
	}
	out := make([]interface{}, 0, len(items))
	for _, item := range items {
		m, err := specprojection.Project(item, specprojection.JSONKeys)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}

// resourcesBody renders ContainerResources (nil when nothing is declared).
func resourcesBody(r *kubernetesprovider.ContainerResources) map[string]interface{} {
	if r == nil {
		return nil
	}
	out := map[string]interface{}{}
	if q := cpuMemory(r.GetRequests()); q != nil {
		out["requests"] = q
	}
	if l := cpuMemory(r.GetLimits()); l != nil {
		out["limits"] = l
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func cpuMemory(c *kubernetesprovider.CpuMemory) map[string]interface{} {
	if c == nil || (c.GetCpu() == "" && c.GetMemory() == "") {
		return nil
	}
	out := map[string]interface{}{}
	setString(out, "cpu", c.GetCpu())
	setString(out, "memory", c.GetMemory())
	return out
}
