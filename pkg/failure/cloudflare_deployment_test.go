package failure

import (
	"reflect"
	"testing"
)

// Cloudflare's own refusal (wrangler's tests carry its text), framed as each
// engine prints a failed deployment create.
func TestCloudflareRefusesAVersionOlderThanASecretChange(t *testing.T) {
	refusal := `{"success":false,"errors":[{"code":10220,"message":"A secret has changed since this version was active. If you are sure this is ok, add a ?force=true query parameter to allow the rollback. The following secrets have changed: CONTACT_SIGNING_KEY, MAILER_TOKEN"}]}`
	for name, output := range map[string]string{
		"opentofu": "│ Error: failed to make http request\n│ \n│   with cloudflare_workers_deployment.main,\n│ POST \"https://api.cloudflare.com/client/v4/accounts/abc/workers/scripts/kiln29-site/deployments\": 400 Bad Request " + refusal,
		"pulumi":   "  cloudflare:index:WorkersDeployment (main):\n    error: 1 error occurred:\n    \t* POST \"https://api.cloudflare.com/client/v4/accounts/abc/workers/scripts/kiln29-site/deployments\": 400 Bad Request " + refusal,
	} {
		t.Run(name, func(t *testing.T) {
			failures := Explain(output)
			var found *Failure
			for _, f := range failures {
				if f.Deployment != nil {
					found = f
				}
			}
			if found == nil {
				t.Fatalf("no deployment refusal explained in %q", output)
			}
			want := &DeploymentRefusal{Cloud: "cloudflare", Code: "10220", Names: []string{"CONTACT_SIGNING_KEY", "MAILER_TOKEN"}}
			if !reflect.DeepEqual(found.Deployment, want) {
				t.Errorf("got %+v, want %+v", found.Deployment, want)
			}
			if found.Refusal != nil {
				t.Errorf("a deployment refusal is no permission refusal: %+v", found.Refusal)
			}
		})
	}
}

func TestAnotherCloudflareErrorIsNoSecretRefusal(t *testing.T) {
	for _, f := range Explain(`400 Bad Request {"errors":[{"code":10021,"message":"Uncaught Error: boom"}]}`) {
		if f.Deployment != nil {
			t.Errorf("explained %+v", f.Deployment)
		}
	}
}
