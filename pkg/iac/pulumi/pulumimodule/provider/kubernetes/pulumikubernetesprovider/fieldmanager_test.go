package pulumikubernetesprovider

import (
	"context"
	"sync"
	"testing"

	"github.com/pulumi/pulumi/sdk/v3/go/common/resource"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// The mock monitor records stack transforms without running them, so the
// registration and the transform are proven apart: one registration per
// program however many providers it builds, and what the transform does to
// each kind of resource. The managed fields a live apply writes are proven
// by the workload lanes (catalog/kubernetes/aa_e2e).
type transformRecorder struct {
	mu         sync.Mutex
	transforms []pulumi.ResourceTransform
}

func (m *transformRecorder) NewResource(args pulumi.MockResourceArgs) (string, resource.PropertyMap, error) {
	return args.Name + "-id", args.Inputs, nil
}

func (m *transformRecorder) Call(args pulumi.MockCallArgs) (resource.PropertyMap, error) {
	return args.Args, nil
}

func (m *transformRecorder) RegisterTransform(t pulumi.ResourceTransform) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.transforms = append(m.transforms, t)
}

func (m *transformRecorder) RegisterInvokeTransform(pulumi.InvokeTransform) {}

func TestEveryProviderRegistersTheFieldManagerOnce(t *testing.T) {
	mocks := &transformRecorder{}
	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		if _, err := GetWithKubernetesProviderConfig(ctx, nil, "kubernetes"); err != nil {
			return err
		}
		if _, err := GetWithKubernetesProviderConfigUpsert(ctx, nil, "kept-crds"); err != nil {
			return err
		}
		_, err := GetWithKubernetesProviderConfigAndNamespace(ctx, nil, "scoped", "apps")
		return err
	}, pulumi.WithMocks("project", "stack", mocks))
	if err != nil {
		t.Fatal(err)
	}
	if len(mocks.transforms) != 1 {
		t.Fatalf("registered %d transforms, want exactly 1 per program", len(mocks.transforms))
	}
}

func fieldManagerOf(props pulumi.Map) string {
	metadata, _ := props["metadata"].(pulumi.Map)
	annotations, _ := metadata["annotations"].(pulumi.Map)
	v, _ := annotations[patchFieldManagerAnnotation].(pulumi.String)
	return string(v)
}

func TestTheFieldManagerTransform(t *testing.T) {
	for _, tc := range []struct {
		name        string
		args        pulumi.ResourceTransformArgs
		want        string
		transformed bool
	}{
		{
			name: "a Kubernetes object applies as planton",
			args: pulumi.ResourceTransformArgs{Custom: true, Type: "kubernetes:core/v1:ConfigMap",
				Props: pulumi.Map{"metadata": pulumi.Map{"name": pulumi.String("app")}}},
			want: FieldManager, transformed: true,
		},
		{
			name: "a custom resource applies as planton",
			args: pulumi.ResourceTransformArgs{Custom: true, Type: "kubernetes:example.com/v1:Widget",
				Props: pulumi.Map{"apiVersion": pulumi.String("example.com/v1")}},
			want: FieldManager, transformed: true,
		},
		{
			name: "a manager the module names stays",
			args: pulumi.ResourceTransformArgs{Custom: true, Type: "kubernetes:apps/v1:Deployment",
				Props: pulumi.Map{"metadata": pulumi.Map{"annotations": pulumi.Map{
					patchFieldManagerAnnotation: pulumi.String("planton-replicas")}}}},
		},
		{
			name: "a Helm release keeps Helm as owner",
			args: pulumi.ResourceTransformArgs{Custom: true, Type: helmReleaseType, Props: pulumi.Map{}},
		},
		{
			name: "a chart component is left to its children",
			args: pulumi.ResourceTransformArgs{Custom: false, Type: "kubernetes:helm.sh/v3:Chart", Props: pulumi.Map{}},
		},
		{
			name: "another provider's resource is untouched",
			args: pulumi.ResourceTransformArgs{Custom: true, Type: "gcp:storage/bucket:Bucket", Props: pulumi.Map{}},
		},
		{
			name: "the Kubernetes provider itself is untouched",
			args: pulumi.ResourceTransformArgs{Custom: true, Type: "pulumi:providers:kubernetes", Props: pulumi.Map{}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := fieldManagerTransform(context.Background(), &tc.args)
			if (result != nil) != tc.transformed {
				t.Fatalf("transformed = %v, want %v", result != nil, tc.transformed)
			}
			if result == nil {
				return
			}
			if got := fieldManagerOf(result.Props); got != tc.want {
				t.Errorf("field manager %q, want %q", got, tc.want)
			}
		})
	}

	t.Run("the module's own annotations and metadata stay", func(t *testing.T) {
		original := pulumi.Map{"metadata": pulumi.Map{
			"name":        pulumi.String("app"),
			"annotations": pulumi.Map{"team": pulumi.String("payments")},
		}}
		result := fieldManagerTransform(context.Background(), &pulumi.ResourceTransformArgs{
			Custom: true, Type: "kubernetes:core/v1:Secret", Props: original,
		})
		metadata := result.Props["metadata"].(pulumi.Map)
		annotations := metadata["annotations"].(pulumi.Map)
		if annotations["team"] != pulumi.String("payments") || metadata["name"] != pulumi.String("app") {
			t.Errorf("metadata lost a value the module set: %v", metadata)
		}
		if _, touched := original["metadata"].(pulumi.Map)["annotations"].(pulumi.Map)[patchFieldManagerAnnotation]; touched {
			t.Error("the transform changed the caller's props in place")
		}
	})
}
