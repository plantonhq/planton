package helmcrds

import (
	"github.com/pkg/errors"
)

// Chart is one chart version exactly as its repository serves it, before
// anything renders, merges or stamps it: the documents a parity check
// measures a kind against (pkg/kubernetes/upstreamschemas stores them).
type Chart struct {
	// Values is the chart's own values.yaml, byte for byte; nil when the
	// chart ships none.
	Values []byte
	// ValuesSchema is the chart's values.schema.json, byte for byte; nil
	// when the chart ships none.
	ValuesSchema []byte
	// CRDs are the CustomResourceDefinitions on Helm's crds/ surface: the
	// chart's own crds/ directory and every subchart's, one per document,
	// unstamped, in the order the chart carries them. CRDs the chart
	// templates are not here; Upstream renders those.
	CRDs []CRD
}

// LoadChart fetches a render-branch source's chart at its version (from an
// https repository index or an oci:// registry, with the source's
// credentials) and returns its values, its values schema and its crds/
// definitions verbatim. Only Repository, Chart, Version, VersionField and the
// credentials are read; nothing is rendered.
func LoadChart(src Source) (Chart, error) {
	if src.IsBundle() {
		return Chart{}, errors.New("LoadChart reads a chart; a bundle source carries none")
	}
	if err := src.validate(); err != nil {
		return Chart{}, err
	}
	install, err := newInstall(src)
	if err != nil {
		return Chart{}, err
	}
	chrt, err := loadChart(install, src)
	if err != nil {
		return Chart{}, err
	}
	var out Chart
	// Raw holds the archive's files as packaged; the parsed Values map
	// would lose upstream's comments, order and formatting.
	for _, f := range chrt.Raw {
		switch f.Name {
		case "values.yaml":
			out.Values = f.Data
		case "values.schema.json":
			out.ValuesSchema = f.Data
		}
	}
	for _, object := range chrt.CRDObjects() {
		for _, doc := range splitDocuments(string(object.File.Data)) {
			if name := crdName(doc); name != "" {
				out.CRDs = append(out.CRDs, CRD{Name: name, YAML: doc})
			}
		}
	}
	return out, nil
}
