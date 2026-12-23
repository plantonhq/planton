package tofumodule

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"google.golang.org/protobuf/proto"

	gcpcloudrunv1alpha1 "github.com/plantonhq/planton/catalog/gcp/gcpcloudrun/v1alpha1"
	"github.com/plantonhq/planton/pkg/fileutil"
	"github.com/plantonhq/planton/pkg/iac/tofu/generators"
	"github.com/plantonhq/planton/shared"
)

// Google bills a Cloud Run container per instance when it is sent resources without cpu_idle, and
// refuses a GPU service billed by request, so what the module plans for each container decides the
// customer's bill. The Pulumi module is held to the same table beside its code. Planning needs the
// provider but no credential: the token is made up and nothing is refreshed.
func TestGcpCloudRunPlansHowEveryContainerIsBilled(t *testing.T) {
	root, _ := isolatedPlanPreconditions(t)
	workDir := t.TempDir()
	if err := fileutil.CopyDir(filepath.Join(root, "catalog", "gcp", "gcpcloudrun", "iac", "tf"), workDir); err != nil {
		t.Fatalf("copy the Cloud Run module: %v", err)
	}
	_ = os.RemoveAll(filepath.Join(workDir, ".terraform"))

	env := []string{"PATH=" + os.Getenv("PATH"), "HOME=" + t.TempDir(), "TF_IN_AUTOMATION=1", "GOOGLE_OAUTH_ACCESS_TOKEN=made-up", "GOOGLE_PROJECT=made-up"}
	if cache := os.Getenv("TF_PLUGIN_CACHE_DIR"); cache != "" {
		env = append(env, "TF_PLUGIN_CACHE_DIR="+cache)
	}
	tofu := func(t *testing.T, args ...string) []byte {
		t.Helper()
		cmd := exec.Command("tofu", args...)
		cmd.Dir, cmd.Env = workDir, env
		out, err := cmd.Output()
		if err != nil {
			detail := ""
			if exit, ok := err.(*exec.ExitError); ok {
				detail = string(exit.Stderr)
			}
			t.Fatalf("tofu %v: %v\n%s\n%s", args, err, out, detail)
		}
		return out
	}
	tofu(t, "init", "-input=false", "-no-color")

	type resources = gcpcloudrunv1alpha1.GcpCloudRunContainerResources
	const byRequest, perInstance, nothing = "by request", "per instance", "no resources block"

	for _, tc := range []struct {
		name       string
		gpu        bool
		containers []*resources
		want       []string
	}{
		{"left out beside a size", false, []*resources{{Cpu: "1", Memory: "1Gi"}}, []string{byRequest}},
		{"left out in an empty block", false, []*resources{{}}, []string{byRequest}},
		{"left out beside the startup boost", false, []*resources{{StartupCpuBoost: true}}, []string{byRequest}},
		{"on", false, []*resources{{CpuIdle: proto.Bool(true)}}, []string{byRequest}},
		{"off", false, []*resources{{CpuIdle: proto.Bool(false)}}, []string{perInstance}},
		{"no resources at all", false, []*resources{nil}, []string{nothing}},
		{"off on one container only", false, []*resources{{CpuIdle: proto.Bool(false)}, {}, nil}, []string{perInstance, perInstance, perInstance}},
		{"a GPU service that leaves it out", true, []*resources{{Cpu: "4", Memory: "16Gi"}, nil}, []string{perInstance, perInstance}},
		{"what each container says is never changed", false, []*resources{{CpuIdle: proto.Bool(false)}, {CpuIdle: proto.Bool(true)}}, []string{perInstance, byRequest}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			service := &gcpcloudrunv1alpha1.GcpCloudRun{
				ApiVersion: "gcp.planton.dev/v1alpha1",
				Kind:       "GcpCloudRun",
				Metadata:   &shared.CatalogObjectMetadata{Name: "app"},
				Spec:       &gcpcloudrunv1alpha1.GcpCloudRunSpec{Region: "us-central1"},
			}
			if tc.gpu {
				service.Spec.NodeSelector = &gcpcloudrunv1alpha1.GcpCloudRunNodeSelector{Accelerator: "nvidia-l4"}
			}
			for _, r := range tc.containers {
				service.Spec.Containers = append(service.Spec.Containers, &gcpcloudrunv1alpha1.GcpCloudRunContainer{Image: "app", Resources: r})
			}
			if err := generators.WriteVarFile(service, filepath.Join(workDir, "terraform.tfvars")); err != nil {
				t.Fatalf("render tfvars: %v", err)
			}
			tofu(t, "plan", "-input=false", "-no-color", "-refresh=false", "-out=tfplan")

			var plan struct {
				PlannedValues struct {
					RootModule struct {
						Resources []struct {
							Address string `json:"address"`
							Values  struct {
								Template []struct {
									Containers []struct {
										Resources []struct {
											CPUIdle *bool `json:"cpu_idle"`
										} `json:"resources"`
									} `json:"containers"`
								} `json:"template"`
							} `json:"values"`
						} `json:"resources"`
					} `json:"root_module"`
				} `json:"planned_values"`
			}
			if err := json.Unmarshal(tofu(t, "show", "-json", "tfplan"), &plan); err != nil {
				t.Fatalf("parse plan json: %v", err)
			}
			var got []string
			for _, r := range plan.PlannedValues.RootModule.Resources {
				if r.Address != "google_cloud_run_v2_service.main" {
					continue
				}
				for _, c := range r.Values.Template[0].Containers {
					switch {
					case len(c.Resources) == 0:
						got = append(got, nothing)
					case c.Resources[0].CPUIdle == nil:
						got = append(got, "cpu_idle left out")
					case *c.Resources[0].CPUIdle:
						got = append(got, byRequest)
					default:
						got = append(got, perInstance)
					}
				}
			}
			if len(got) != len(tc.want) {
				t.Fatalf("planned %v, want %v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("container %d is billed %q, want %q", i, got[i], tc.want[i])
				}
			}
		})
	}
}
