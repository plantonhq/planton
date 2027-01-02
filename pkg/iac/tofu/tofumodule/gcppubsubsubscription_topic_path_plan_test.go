package tofumodule

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	gcppubsubsubscriptionv1alpha1 "github.com/plantonhq/planton/catalog/gcp/gcppubsubsubscription/v1alpha1"
	"github.com/plantonhq/planton/pkg/fileutil"
	"github.com/plantonhq/planton/pkg/iac/tofu/generators"
	"github.com/plantonhq/planton/shared"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
)

// Google's Functions Framework reads a CloudEvent's source (the topic a message came from) from the
// push path, so a subscription with push_config.include_topic_in_path pushes to the endpoint followed
// by the topic's full name, and keeps the bare endpoint as the token's audience so Cloud Run still
// accepts it. The Pulumi module builds the same path (pushTopicPath). Planning needs the provider but
// no credential: the token is made up, the default project is GOOGLE_PROJECT, and nothing is refreshed.
func TestGcpPubSubSubscriptionPlansTheTopicIntoThePushPath(t *testing.T) {
	root, _ := isolatedPlanPreconditions(t)
	workDir := t.TempDir()
	if err := fileutil.CopyDir(filepath.Join(root, "catalog", "gcp", "gcppubsubsubscription", "iac", "tf"), workDir); err != nil {
		t.Fatalf("copy the Pub/Sub subscription module: %v", err)
	}
	_ = os.RemoveAll(filepath.Join(workDir, ".terraform"))

	env := []string{"PATH=" + os.Getenv("PATH"), "HOME=" + t.TempDir(), "TF_IN_AUTOMATION=1", "GOOGLE_OAUTH_ACCESS_TOKEN=made-up", "GOOGLE_PROJECT=ambient-project"}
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

	const endpoint = "https://reminders-abc123-ew.a.run.app"
	for _, tc := range []struct {
		name, endpoint, topic, project string
		inPath                         bool
		audience                       string
		wantEndpoint, wantAudience     string
	}{
		{"off: the endpoint as written", endpoint, "reminders", "my-project", false, "", endpoint, ""},
		{"a full topic name is the path as written", endpoint, "projects/other/topics/reminders", "my-project", true, "", endpoint + "/projects/other/topics/reminders", endpoint},
		{"a short topic name lives in the spec's project", endpoint, "reminders", "my-project", true, "", endpoint + "/projects/my-project/topics/reminders", endpoint},
		{"a short topic name with no project lives in the default project", endpoint, "reminders", "", true, "", endpoint + "/projects/ambient-project/topics/reminders", endpoint},
		{"a trailing slash is not doubled", endpoint + "/", "reminders", "my-project", true, "", endpoint + "/projects/my-project/topics/reminders", endpoint + "/"},
		{"an audience the spec sets is kept", endpoint, "reminders", "my-project", true, "https://custom", endpoint + "/projects/my-project/topics/reminders", "https://custom"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sub := &gcppubsubsubscriptionv1alpha1.GcpPubSubSubscription{
				ApiVersion: "gcp.planton.dev/v1alpha1",
				Kind:       "GcpPubSubSubscription",
				Metadata:   &shared.CatalogObjectMetadata{Name: "reminders-push"},
				Spec: &gcppubsubsubscriptionv1alpha1.GcpPubSubSubscriptionSpec{
					SubscriptionName: "reminders-push",
					Topic:            pubsubLiteral(tc.topic),
					PushConfig: &gcppubsubsubscriptionv1alpha1.GcpPubSubSubscriptionPushConfig{
						PushEndpoint:       pubsubLiteral(tc.endpoint),
						IncludeTopicInPath: tc.inPath,
						OidcToken: &gcppubsubsubscriptionv1alpha1.GcpPubSubSubscriptionPushConfigOidcToken{
							ServiceAccountEmail: pubsubLiteral("trigger@my-project.iam.gserviceaccount.com"),
							Audience:            tc.audience,
						},
					},
				},
			}
			if tc.project != "" {
				sub.Spec.ProjectId = pubsubLiteral(tc.project)
			}
			if err := generators.WriteVarFile(sub, filepath.Join(workDir, "terraform.tfvars")); err != nil {
				t.Fatalf("render tfvars: %v", err)
			}
			tofu(t, "plan", "-input=false", "-no-color", "-refresh=false", "-out=tfplan")

			var plan struct {
				PlannedValues struct {
					RootModule struct {
						Resources []struct {
							Address string `json:"address"`
							Values  struct {
								PushConfig []struct {
									PushEndpoint string `json:"push_endpoint"`
									OidcToken    []struct {
										Audience *string `json:"audience"`
									} `json:"oidc_token"`
								} `json:"push_config"`
							} `json:"values"`
						} `json:"resources"`
					} `json:"root_module"`
				} `json:"planned_values"`
			}
			if err := json.Unmarshal(tofu(t, "show", "-json", "tfplan"), &plan); err != nil {
				t.Fatalf("parse plan json: %v", err)
			}
			found := false
			for _, r := range plan.PlannedValues.RootModule.Resources {
				if r.Address != "google_pubsub_subscription.this" {
					continue
				}
				found = true
				push := r.Values.PushConfig[0]
				if push.PushEndpoint != tc.wantEndpoint {
					t.Errorf("push_endpoint = %q, want %q", push.PushEndpoint, tc.wantEndpoint)
				}
				audience := ""
				if a := push.OidcToken[0].Audience; a != nil {
					audience = *a
				}
				if audience != tc.wantAudience {
					t.Errorf("audience = %q, want %q", audience, tc.wantAudience)
				}
			}
			if !found {
				t.Fatal("the plan holds no google_pubsub_subscription.this")
			}
		})
	}
}

func pubsubLiteral(value string) *foreignkeyv1.StringValueOrRef {
	return &foreignkeyv1.StringValueOrRef{LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: value}}
}
