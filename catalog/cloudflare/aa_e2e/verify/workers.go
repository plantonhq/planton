// The Worker verifier. A Worker is found by its name, as every Cloudflare
// kind is found by its identity; what makes it a Worker's own verifier is
// that a deploy is proven by what SERVES, not only by what exists:
//
//   - The newest deployment of the Worker -- the one Cloudflare routes
//     requests by -- must be the deployment the apply declared (the
//     deployment_id output). A canary that took serves its split; a
//     rollback serves the earlier version; an apply that changed nothing
//     left the serving deployment alone.
//   - Every binding the manifest names in inherit_bindings must be on the
//     version the apply uploaded (the worker_id and version_id outputs). A
//     versioned upload keeps only the bindings it names, so this is how a
//     secret set outside the manifest is proven kept across an upload. The
//     expectation comes from the manifest under test, as an upgrade's
//     verifier reads what the second act declared.
package verify

import (
	"context"
	"encoding/json"
	"os"
	"strconv"
	"strings"

	"github.com/pkg/errors"
	"sigs.k8s.io/yaml"

	"github.com/plantonhq/planton/e2e/framework/provider"
)

type workerVerifier struct {
	apiPathVerifier
}

func (v *workerVerifier) VerifyExists(ctx context.Context, api API, outputs map[string]string) error {
	if err := v.apiPathVerifier.VerifyExists(ctx, api, outputs); err != nil {
		return err
	}
	if err := verifyWorkerServesItsDeployment(ctx, api, outputs); err != nil {
		return err
	}
	return verifyWorkerKeptItsInheritedBindings(ctx, api, outputs)
}

// verifyWorkerServesItsDeployment holds the newest live deployment to the
// one the apply declared.
func verifyWorkerServesItsDeployment(ctx context.Context, api API, outputs map[string]string) error {
	declared := outputs["deployment_id"]
	if declared == "" {
		return errors.New("cloudflareworker outputs carry no deployment_id -- cannot tell what serves")
	}
	path := "accounts/" + api.AccountID() + "/workers/scripts/" + outputs["script_name"] + "/deployments"
	raw, err := api.GetResult(ctx, path)
	if err != nil {
		return errors.Wrap(err, "cloudflareworker: reading the Worker's deployments")
	}
	serving, err := newestDeployment(raw)
	if err != nil {
		return errors.Wrapf(err, "cloudflareworker: GET %s", path)
	}
	if serving.ID != declared {
		return errors.Errorf("cloudflareworker %s serves deployment %s (%s, source %s), not the deployment the apply declared (%s)",
			outputs["script_name"], serving.ID, serving.describe(), serving.Source, declared)
	}
	return nil
}

// verifyWorkerKeptItsInheritedBindings holds the uploaded version to every
// binding the manifest inherits.
func verifyWorkerKeptItsInheritedBindings(ctx context.Context, api API, outputs map[string]string) error {
	manifestPath, _ := ctx.Value(provider.ManifestPathKey{}).(string)
	if manifestPath == "" {
		return nil
	}
	inherited, err := inheritedBindingNames(manifestPath)
	if err != nil {
		return err
	}
	if len(inherited) == 0 {
		return nil
	}
	if outputs["worker_id"] == "" || outputs["version_id"] == "" {
		return errors.New("cloudflareworker outputs carry no worker_id or version_id -- cannot read the uploaded version")
	}
	path := "accounts/" + api.AccountID() + "/workers/workers/" + outputs["worker_id"] + "/versions/" + outputs["version_id"]
	raw, err := api.GetResult(ctx, path)
	if err != nil {
		return errors.Wrap(err, "cloudflareworker: reading the uploaded version")
	}
	var version struct {
		Bindings []struct {
			Name string `json:"name"`
			Type string `json:"type"`
		} `json:"bindings"`
	}
	if err := json.Unmarshal(raw, &version); err != nil {
		return errors.Wrapf(err, "cloudflareworker: GET %s returned an unparseable version", path)
	}
	held := map[string]bool{}
	for _, b := range version.Bindings {
		held[b.Name] = true
	}
	var lost []string
	for _, name := range inherited {
		if !held[name] {
			lost = append(lost, name)
		}
	}
	if len(lost) > 0 {
		return errors.Errorf("cloudflareworker %s: the uploaded version %s lost the inherited bindings %s",
			outputs["script_name"], outputs["version_id"], strings.Join(lost, ", "))
	}
	return nil
}

type workerDeployment struct {
	ID       string `json:"id"`
	Source   string `json:"source"`
	Versions []struct {
		VersionID  string  `json:"version_id"`
		Percentage float64 `json:"percentage"`
	} `json:"versions"`
}

func (d workerDeployment) describe() string {
	parts := make([]string, 0, len(d.Versions))
	for _, v := range d.Versions {
		parts = append(parts, v.VersionID+" at "+strconv.FormatFloat(v.Percentage, 'f', -1, 64)+"%")
	}
	return strings.Join(parts, ", ")
}

// newestDeployment reads the first deployment of the list Cloudflare
// returns newest first -- the one serving.
func newestDeployment(raw json.RawMessage) (workerDeployment, error) {
	var list struct {
		Deployments []workerDeployment `json:"deployments"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		return workerDeployment{}, errors.Wrap(err, "unparseable deployments")
	}
	if len(list.Deployments) == 0 {
		return workerDeployment{}, errors.New("the Worker has no deployment")
	}
	return list.Deployments[0], nil
}

// inheritedBindingNames reads spec.inheritBindings[].name from the manifest
// under test.
func inheritedBindingNames(manifestPath string) ([]string, error) {
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, errors.Wrapf(err, "cloudflareworker: reading the manifest %s", manifestPath)
	}
	var manifest struct {
		Spec struct {
			InheritBindings []struct {
				Name string `json:"name"`
			} `json:"inheritBindings"`
		} `json:"spec"`
	}
	if err := yaml.Unmarshal(raw, &manifest); err != nil {
		return nil, errors.Wrapf(err, "cloudflareworker: parsing the manifest %s", manifestPath)
	}
	names := make([]string, 0, len(manifest.Spec.InheritBindings))
	for _, b := range manifest.Spec.InheritBindings {
		names = append(names, b.Name)
	}
	return names, nil
}
