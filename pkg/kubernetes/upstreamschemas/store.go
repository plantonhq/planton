package upstreamschemas

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/pkg/errors"
	"sigs.k8s.io/yaml"
)

// DefaultDir is the store's directory, repository-root-relative (where the
// CLI and the distiller run). A test elsewhere reads it relative to its own
// package directory, which is where `go test` and Bazel both run it.
const DefaultDir = "pkg/kubernetes/upstreamschemas/definitions"

// DocumentType says what an upstream document is.
type DocumentType string

const (
	// CRD is one CustomResourceDefinition.
	CRD DocumentType = "crd"
	// Values is a chart's values.yaml.
	Values DocumentType = "values"
	// ValuesSchema is a chart's values.schema.json, stored as YAML (JSON is
	// YAML) so it can carry the same comment header.
	ValuesSchema DocumentType = "values-schema"
	// OpenAPI is the OpenAPI v3 document Kubernetes publishes for one API
	// group version (its api/openapi-spec/v3 directory), stored as published:
	// the definition of Kubernetes' own types (a pod's affinity, a
	// container's resources), which the catalog's shared types are measured
	// against. It carries a bundle pin: the URL names the Kubernetes release.
	OpenAPI DocumentType = "openapi"
)

// Header lines the store reads. Every other comment line in a header is for
// people.
const (
	upstreamHeader = "# upstream: "
	documentHeader = "# document: "
)

// Document is one stored upstream document.
type Document struct {
	// Path is where the document is stored.
	Path string
	Pin  Pin
	Type DocumentType
	// Body is the document without its header: upstream's bytes.
	Body []byte
	// Group and Kind identify a CustomResourceDefinition's resource
	// (spec.group, spec.names.kind); empty for chart values.
	Group string
	Kind  string
}

// Store is every document in one directory.
type Store struct {
	Documents []Document
}

// Load reads every *.yaml document under dir. A document whose header does
// not name its pin and type, or whose CustomResourceDefinition carries no
// group and kind, fails the load: a definition with no readable identity
// can't be measured against, and silently skipping it would hide that.
func Load(dir string) (*Store, error) {
	var paths []string
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(path, ".yaml") {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		return nil, errors.Wrapf(err, "reading the upstream definitions in %s", dir)
	}
	sort.Strings(paths)
	store := &Store{}
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, errors.Wrapf(err, "reading %s", path)
		}
		doc, err := ParseDocument(path, raw)
		if err != nil {
			return nil, err
		}
		store.Documents = append(store.Documents, doc)
	}
	return store, nil
}

// ParseDocument reads one stored document's header and identity.
func ParseDocument(path string, raw []byte) (Document, error) {
	doc := Document{Path: path}
	var pinText, typeText string
	scanner := bufio.NewScanner(bytes.NewReader(raw))
	scanner.Buffer(make([]byte, 64*1024), len(raw)+1)
	headerLen := 0
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "#") {
			// One blank line ends the header, so an upstream document
			// that opens with its own comments keeps them in its body.
			if line == "" {
				headerLen++
			}
			break
		}
		headerLen += len(line) + 1
		switch {
		case strings.HasPrefix(line, upstreamHeader):
			pinText = strings.TrimPrefix(line, upstreamHeader)
		case strings.HasPrefix(line, documentHeader):
			typeText = strings.TrimPrefix(line, documentHeader)
		}
	}
	if pinText == "" || typeText == "" {
		return Document{}, errors.Errorf(
			"%s has no %q and %q header lines: every stored definition names its pin and type (see pkg/kubernetes/upstreamschemas)",
			path, strings.TrimSpace(upstreamHeader), strings.TrimSpace(documentHeader))
	}
	pin, err := ParsePin(pinText)
	if err != nil {
		return Document{}, errors.Wrapf(err, "%s", path)
	}
	doc.Pin = pin
	doc.Type = DocumentType(strings.TrimSpace(typeText))
	if headerLen > len(raw) {
		headerLen = len(raw)
	}
	doc.Body = raw[headerLen:]
	switch doc.Type {
	case CRD:
		var crd struct {
			Kind string `json:"kind"`
			Spec struct {
				Group string `json:"group"`
				Names struct {
					Kind string `json:"kind"`
				} `json:"names"`
			} `json:"spec"`
		}
		if err := yaml.Unmarshal(doc.Body, &crd); err != nil {
			return Document{}, errors.Wrapf(err, "%s is not a readable CustomResourceDefinition", path)
		}
		if crd.Kind != "CustomResourceDefinition" || crd.Spec.Group == "" || crd.Spec.Names.Kind == "" {
			return Document{}, errors.Errorf("%s is typed crd but is not a CustomResourceDefinition with a group and kind", path)
		}
		doc.Group, doc.Kind = crd.Spec.Group, crd.Spec.Names.Kind
	case Values, ValuesSchema:
		if pin.Kind != PinChart {
			return Document{}, errors.Errorf("%s is typed %s, which only a chart pin carries (its pin is %s)", path, doc.Type, pin)
		}
	case OpenAPI:
		if pin.Kind != PinBundle {
			return Document{}, errors.Errorf("%s is typed %s, which only a bundle pin carries: the URL Kubernetes publishes it at (its pin is %s)", path, doc.Type, pin)
		}
	default:
		return Document{}, errors.Errorf("%s has document type %q: want crd, values, values-schema or openapi", path, doc.Type)
	}
	return doc, nil
}

// Header renders the machine-read header lines for a document, followed by
// the person-facing note (each line prefixed "# ") and the blank line that
// ends the header. The distiller writes it; ParseDocument reads it back.
func Header(pin Pin, docType DocumentType, note []string) string {
	var b strings.Builder
	b.WriteString(upstreamHeader + pin.String() + "\n")
	b.WriteString(documentHeader + string(docType) + "\n")
	for _, line := range note {
		if line == "" {
			b.WriteString("#\n")
			continue
		}
		b.WriteString("# " + line + "\n")
	}
	b.WriteString("\n")
	return b.String()
}

// CRDs returns every stored definition of a custom resource, across pins.
func (s *Store) CRDs(group, kind string) []Document {
	var out []Document
	for _, d := range s.Documents {
		if d.Type == CRD && d.Group == group && d.Kind == kind {
			out = append(out, d)
		}
	}
	return out
}

// OpenAPIDocuments returns every stored OpenAPI document, across pins.
func (s *Store) OpenAPIDocuments() []Document {
	var out []Document
	for _, d := range s.Documents {
		if d.Type == OpenAPI {
			out = append(out, d)
		}
	}
	return out
}

// Family returns every stored document of one upstream (a pin family:
// kind and source, any version).
func (s *Store) Family(family string) []Document {
	var out []Document
	for _, d := range s.Documents {
		if d.Pin.Family() == family {
			out = append(out, d)
		}
	}
	return out
}
