package module

import (
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/pkg/errors"
	pulumiyaml "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/yaml"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"gopkg.in/yaml.v3"
)

// policyKinds are the bundle's admission documents, applied after the CRDs:
// upstream's safe-upgrades ValidatingAdmissionPolicy and its binding (twin of
// the Terraform module's local.policy_kinds).
var policyKinds = map[string]bool{
	"ValidatingAdmissionPolicy":        true,
	"ValidatingAdmissionPolicyBinding": true,
}

// documentSeparator splits a multi-document YAML stream on `---` lines, never
// a bare "---" inside a CRD's description text.
var documentSeparator = regexp.MustCompile(`(?m)^---\s*$`)

// withoutPolicyDocuments leaves the admission documents out of the CRD
// ConfigFile: a document turned into an empty List registers nothing.
func withoutPolicyDocuments(state map[string]interface{}, _ ...pulumi.ResourceOption) {
	kind, _ := state["kind"].(string)
	if !policyKinds[kind] {
		return
	}
	for k := range state {
		delete(state, k)
	}
	state["apiVersion"] = "v1"
	state["kind"] = "List"
	state["items"] = []interface{}{}
}

// policy applies upstream's safe-upgrades policy and its binding after the
// CRDs (Terraform twin: kubectl_manifest.gateway_api_policy). The policy
// refuses experimental CRDs over standard ones, so a channel switch can't
// update the CRDs while it is bound; after the person deletes the binding
// (preflight.go says so), this order lets one deploy update the CRDs while no
// policy is active, then put the policy back.
//
// The two objects were children of the CRD ConfigFile before, under the same
// names, so each carries an alias to that parent: Pulumi moves them instead
// of deleting and creating them again.
func policy(ctx *pulumi.Context, locals *Locals, kubernetesProvider pulumi.ProviderResource, crds *pulumiyaml.ConfigFile) error {
	documents, err := fetchPolicyDocuments(locals.ManifestURL)
	if err != nil {
		return err
	}
	_, err = pulumiyaml.NewConfigGroup(ctx, locals.ResourceName+"-policy",
		&pulumiyaml.ConfigGroupArgs{
			YAML: documents,
		},
		pulumi.Provider(kubernetesProvider),
		pulumi.DependsOn([]pulumi.Resource{crds}),
		pulumi.Transformations([]pulumi.ResourceTransformation{
			func(args *pulumi.ResourceTransformationArgs) *pulumi.ResourceTransformationResult {
				if args.Type == "kubernetes:yaml:ConfigGroup" {
					return nil
				}
				return &pulumi.ResourceTransformationResult{
					Props: args.Props,
					Opts:  append(args.Opts, pulumi.Aliases([]pulumi.Alias{{Parent: crds}})),
				}
			},
		}))
	if err != nil {
		return errors.Wrap(err, "failed to apply the Gateway API admission policy")
	}
	return nil
}

// fetchPolicyDocuments downloads the pinned bundle and returns its admission
// documents. Fetching in module code keeps the same posture as the Terraform
// twin's data.http: the bundle is read from the pinned release at plan time.
func fetchPolicyDocuments(url string) ([]string, error) {
	client := &http.Client{Timeout: 2 * time.Minute}
	response, err := client.Get(url)
	if err != nil {
		return nil, errors.Wrapf(err, "fetching the Gateway API bundle from %s", url)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return nil, errors.Errorf("fetching the Gateway API bundle from %s: HTTP %d", url, response.StatusCode)
	}
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, errors.Wrap(err, "reading the Gateway API bundle")
	}
	var documents []string
	for _, document := range documentSeparator.Split(string(raw), -1) {
		if strings.TrimSpace(document) == "" {
			continue
		}
		var meta struct {
			Kind string `yaml:"kind"`
		}
		if err := yaml.Unmarshal([]byte(document), &meta); err != nil {
			return nil, errors.Wrap(err, "reading a Gateway API bundle document's kind")
		}
		if policyKinds[meta.Kind] {
			documents = append(documents, document)
		}
	}
	return documents, nil
}
