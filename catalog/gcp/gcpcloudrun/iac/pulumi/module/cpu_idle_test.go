package module

import (
	"testing"

	"github.com/pulumi/pulumi-gcp/sdk/v9/go/gcp/cloudrunv2"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"google.golang.org/protobuf/proto"

	gcpcloudrunv1alpha1 "github.com/plantonhq/planton/catalog/gcp/gcpcloudrun/v1alpha1"
)

// Google bills a container per instance when it sends resources without cpu_idle, and refuses a
// GPU service billed by request. What each container is sent decides the customer's bill. The
// OpenTofu module is held to the same table in pkg/iac/tofu/tofumodule.
func TestEveryContainerIsSentHowTheServiceIsBilled(t *testing.T) {
	type resources = gcpcloudrunv1alpha1.GcpCloudRunContainerResources
	byRequest, perInstance := pulumi.Bool(true), pulumi.Bool(false)
	const nothing = "no resources block"

	for _, tc := range []struct {
		name       string
		gpu        bool
		containers []*resources
		want       []any
	}{
		{"left out beside a size", false, []*resources{{Cpu: "1", Memory: "1Gi"}}, []any{byRequest}},
		{"left out in an empty block", false, []*resources{{}}, []any{byRequest}},
		{"left out beside the startup boost", false, []*resources{{StartupCpuBoost: true}}, []any{byRequest}},
		{"on", false, []*resources{{CpuIdle: proto.Bool(true)}}, []any{byRequest}},
		{"off", false, []*resources{{CpuIdle: proto.Bool(false)}}, []any{perInstance}},
		{"no resources at all", false, []*resources{nil}, []any{nothing}},
		{"off on one container only", false, []*resources{{CpuIdle: proto.Bool(false)}, {}, nil}, []any{perInstance, perInstance, perInstance}},
		{"a GPU service that leaves it out", true, []*resources{{Cpu: "4", Memory: "16Gi"}, nil}, []any{perInstance, perInstance}},
		{"what each container says is never changed", false, []*resources{{CpuIdle: proto.Bool(false)}, {CpuIdle: proto.Bool(true)}}, []any{perInstance, byRequest}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			spec := &gcpcloudrunv1alpha1.GcpCloudRunSpec{}
			if tc.gpu {
				spec.NodeSelector = &gcpcloudrunv1alpha1.GcpCloudRunNodeSelector{Accelerator: "nvidia-l4"}
			}
			for _, r := range tc.containers {
				spec.Containers = append(spec.Containers, &gcpcloudrunv1alpha1.GcpCloudRunContainer{Image: "app", Resources: r})
			}
			for i, container := range buildContainers(spec, nil) {
				got := any(nothing)
				if sent := container.(*cloudrunv2.ServiceTemplateContainerArgs).Resources; sent != nil {
					got = sent.(*cloudrunv2.ServiceTemplateContainerResourcesArgs).CpuIdle
				}
				if got != tc.want[i] {
					t.Errorf("container %d: cpu_idle sent as %v, want %v", i, got, tc.want[i])
				}
			}
		})
	}
}
