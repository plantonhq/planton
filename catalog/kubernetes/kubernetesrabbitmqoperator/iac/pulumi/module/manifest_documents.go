package module

import (
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/pkg/errors"
	"gopkg.in/yaml.v3"
)

// documentSeparator splits a multi-document YAML stream on `---` lines,
// never a bare "---" inside a CRD's description text.
var documentSeparator = regexp.MustCompile(`(?m)^---\s*$`)

// manifestPartitions carries the release manifest split into its two apply
// groups. The CRD goes through its own provider (the upsert provider, which
// takes over a CRD the cluster already carries); everything else goes
// through the plain provider.
type manifestPartitions struct {
	// WorkloadsYaml carries every document that is not a CRD: the
	// rabbitmq-system Namespace, RBAC, the webhook and metrics Services,
	// the cert-manager Issuer and Certificates, the webhook configurations,
	// and the operator Deployment.
	WorkloadsYaml string
	// CrdsYaml carries the rabbitmq.com CRDs.
	CrdsYaml string
}

// fetchManifestPartitions downloads the released manifest and splits it into
// the two groups. Fetching in module code keeps the same posture as the
// Terraform twin's data.http: the manifest is read from the pinned,
// immutable release asset at plan/apply time.
func fetchManifestPartitions(url string) (*manifestPartitions, error) {
	client := &http.Client{Timeout: 2 * time.Minute}
	response, err := client.Get(url)
	if err != nil {
		return nil, errors.Wrapf(err, "fetching the release manifest from %s", url)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return nil, errors.Errorf("fetching the release manifest from %s: HTTP %d", url, response.StatusCode)
	}
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, errors.Wrap(err, "reading the release manifest body")
	}

	var workloadDocs, crdDocs []string
	for _, document := range documentSeparator.Split(string(raw), -1) {
		if strings.TrimSpace(document) == "" {
			continue
		}
		var meta struct {
			Kind string `yaml:"kind"`
		}
		if err := yaml.Unmarshal([]byte(document), &meta); err != nil {
			return nil, errors.Wrap(err, "reading a manifest document's kind")
		}
		switch meta.Kind {
		case "":
			// Comment-only fragments carry no kind and deploy nothing.
			continue
		case "CustomResourceDefinition":
			crdDocs = append(crdDocs, document)
		default:
			workloadDocs = append(workloadDocs, document)
		}
	}
	if len(crdDocs) == 0 || len(workloadDocs) == 0 {
		return nil, errors.Errorf(
			"the release manifest did not partition as expected (crds=%d, workloads=%d) — the pinned asset's shape changed",
			len(crdDocs), len(workloadDocs))
	}
	return &manifestPartitions{
		WorkloadsYaml: strings.Join(workloadDocs, "\n---\n"),
		CrdsYaml:      strings.Join(crdDocs, "\n---\n"),
	}, nil
}
