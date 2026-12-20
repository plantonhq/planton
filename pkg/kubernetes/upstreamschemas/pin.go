package upstreamschemas

import (
	"strings"

	"github.com/pkg/errors"
)

// PinKind says where an upstream definition is published, and therefore how
// it is fetched and what its version means.
type PinKind string

const (
	// PinChart is a Helm chart at an exact chart version: its values.yaml, its
	// values.schema.json when it ships one, and the CustomResourceDefinitions
	// it installs (its crds/ directories, subcharts included, and templated
	// definitions).
	PinChart PinKind = "chart"
	// PinBundle is a document published at a URL that names the release: a
	// set of CustomResourceDefinitions published as release manifests, or the
	// OpenAPI document Kubernetes publishes for its own types.
	PinBundle PinKind = "bundle"
	// PinServed is a definition a platform serves from its API server and
	// publishes nowhere else, captured from a cluster at a platform version.
	PinServed PinKind = "served"
)

// Pin is the exact upstream release a definition was taken from.
//
// Its text form is <kind>:<source>@<version>:
//
//	chart:https://percona.github.io/percona-helm-charts/psmdb-operator@1.22.0
//	chart:oci://ghcr.io/example/charts/thing@2.0.1
//	bundle:https://github.com/kubernetes-sigs/agent-sandbox/releases/download/{{version}}/sandbox.yaml@v1.0.7
//	bundle:https://raw.githubusercontent.com/kubernetes/kubernetes/{{version}}/api/openapi-spec/v3/api__v1_openapi.json@v1.37.1
//	served:gke@1.36.4-gke.2046002
//
// For a chart, the source is the repository followed by the chart's name as
// its last path segment. For a bundle, the source is a URL template in which
// {{version}} stands for the version. For a served definition, the source names
// the platform.
type Pin struct {
	Kind PinKind
	// Source is the release's origin without its version: a chart's
	// repository and name, a bundle's URL template, or a platform.
	Source  string
	Version string
}

// ParsePin reads a pin's text form, refusing anything it cannot read
// exactly: a pin half-read would measure a kind against the wrong release.
func ParsePin(text string) (Pin, error) {
	kind, rest, ok := strings.Cut(strings.TrimSpace(text), ":")
	if !ok {
		return Pin{}, errors.Errorf("pin %q has no kind: want chart:, bundle: or served:", text)
	}
	at := strings.LastIndex(rest, "@")
	if at <= 0 || at == len(rest)-1 {
		return Pin{}, errors.Errorf("pin %q has no version: want <kind>:<source>@<version>", text)
	}
	pin := Pin{Kind: PinKind(kind), Source: rest[:at], Version: rest[at+1:]}
	switch pin.Kind {
	case PinChart:
		if pin.ChartName() == "" {
			return Pin{}, errors.Errorf("pin %q names no chart: want chart:<repository>/<chart>@<version>", text)
		}
	case PinBundle:
		if !strings.Contains(pin.Source, "{{version}}") {
			return Pin{}, errors.Errorf("pin %q: a bundle's URL template must name {{version}}", text)
		}
	case PinServed:
		if strings.Contains(pin.Source, "/") {
			return Pin{}, errors.Errorf("pin %q: a served pin names a platform, not a location", text)
		}
	default:
		return Pin{}, errors.Errorf("pin %q has kind %q: want chart, bundle or served", text, kind)
	}
	return pin, nil
}

// ParseFamily reads a pin without its version (<kind>:<source>), the form a
// kind's manifest uses to name where its definition comes from while the
// version is read from what the module installs.
func ParseFamily(text string) (Pin, error) {
	kind, source, ok := strings.Cut(strings.TrimSpace(text), ":")
	if !ok || source == "" {
		return Pin{}, errors.Errorf("%q names no source: want chart:<repository>/<chart>, bundle:<url-template> or served:<platform>", text)
	}
	return ParsePin(kind + ":" + source + "@-")
}

// String is the pin's text form, the inverse of ParsePin.
func (p Pin) String() string {
	return string(p.Kind) + ":" + p.Source + "@" + p.Version
}

// Family is the pin without its version: two pins of one family are two
// releases of the same upstream.
func (p Pin) Family() string {
	return string(p.Kind) + ":" + p.Source
}

// At returns the same upstream at another version.
func (p Pin) At(version string) Pin {
	p.Version = version
	return p
}

// ChartRepository is a chart pin's repository (an https index or an oci://
// location), without the chart's name.
func (p Pin) ChartRepository() string {
	if p.Kind != PinChart {
		return ""
	}
	i := strings.LastIndex(p.Source, "/")
	if i <= 0 {
		return ""
	}
	return p.Source[:i]
}

// ChartName is a chart pin's chart name, the last segment of its source.
func (p Pin) ChartName() string {
	if p.Kind != PinChart {
		return ""
	}
	i := strings.LastIndex(p.Source, "/")
	if i <= 0 || i == len(p.Source)-1 {
		return ""
	}
	return p.Source[i+1:]
}

// BundleURL is a bundle pin's document URL at its version.
func (p Pin) BundleURL() string {
	if p.Kind != PinBundle {
		return ""
	}
	return strings.ReplaceAll(p.Source, "{{version}}", p.Version)
}
