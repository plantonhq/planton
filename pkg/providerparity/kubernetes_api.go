//go:build !codegen
// +build !codegen

// Kubernetes' own API: the OpenAPI v3 documents Kubernetes publishes for its
// API group versions, stored in pkg/kubernetes/upstreamschemas as "openapi"
// documents at the release catalog/kubernetes/shared-types-parity.yaml names
// (kubernetesApi). Two things are measured against them:
//
//   - the catalog's shared types (shared_types.go): Kubernetes' own types a
//     kind places under an upstream key, measured once each;
//   - the built-in objects a module applies itself (a Deployment, a Job): an
//     "api:" source, measured against the object's spec schema, the way a
//     chart's values or a custom resource's definition is (kubernetes_accounting.go).
//
// Each group's document carries its own copies of the core/v1 types it
// references, identical to core/v1's, so the documents load into one set of
// named schemas.

package providerparity

import (
	"fmt"
	"sort"
	"strings"

	"github.com/pkg/errors"
	"github.com/plantonhq/planton/pkg/kubernetes/upstreamschemas"
)

// KubernetesAPIGroup is one API group version whose published OpenAPI the
// catalog is measured against.
type KubernetesAPIGroup struct {
	// Group is the API group ("" for core) and Version its version.
	Group, Version string
	// Document is the document's name in Kubernetes' api/openapi-spec/v3
	// ("api__v1", "apis__apps__v1").
	Document string
	// Schemas prefixes the named schemas the group defines
	// ("io.k8s.api.apps.v1.").
	Schemas string
}

// KubernetesAPIGroups are the groups the catalog is measured against: core/v1
// for the shared types, and the groups of the built-in workload objects
// modules apply.
var KubernetesAPIGroups = []KubernetesAPIGroup{
	{Group: "", Version: "v1", Document: "api__v1", Schemas: "io.k8s.api.core.v1."},
	{Group: "apps", Version: "v1", Document: "apis__apps__v1", Schemas: "io.k8s.api.apps.v1."},
	{Group: "batch", Version: "v1", Document: "apis__batch__v1", Schemas: "io.k8s.api.batch.v1."},
}

// kubernetesAPISourcePrefix and kubernetesAPISourceSuffix frame where
// Kubernetes publishes a group's OpenAPI v3 document for a release tag.
const (
	kubernetesAPISourcePrefix = "https://raw.githubusercontent.com/kubernetes/kubernetes/{{version}}/api/openapi-spec/v3/"
	kubernetesAPISourceSuffix = "_openapi.json"
)

// Pin is the group's document pin at a release ("v1.37.1").
func (g KubernetesAPIGroup) Pin(version string) upstreamschemas.Pin {
	return upstreamschemas.Pin{Kind: upstreamschemas.PinBundle, Source: kubernetesAPISourcePrefix + g.Document + kubernetesAPISourceSuffix, Version: version}
}

// APIVersion is the group version as an object's apiVersion spells it.
func (g KubernetesAPIGroup) APIVersion() string {
	if g.Group == "" {
		return g.Version
	}
	return g.Group + "/" + g.Version
}

// Name names the group version for a person ("core/v1", "apps/v1").
func (g KubernetesAPIGroup) Name() string {
	if g.Group == "" {
		return "core/" + g.Version
	}
	return g.APIVersion()
}

// FileName is the stored document's file name stem
// ("kubernetes-apps-v1").
func (g KubernetesAPIGroup) FileName() string {
	group := g.Group
	if group == "" {
		group = "core"
	}
	return "kubernetes-" + group + "-" + g.Version
}

// isKubernetesAPISource reports whether a pin's source is a document
// Kubernetes publishes for its own API.
func isKubernetesAPISource(source string) bool {
	return strings.HasPrefix(source, kubernetesAPISourcePrefix) && strings.HasSuffix(source, kubernetesAPISourceSuffix)
}

// kubernetesAPIGroupOf is the group an apiVersion names.
func kubernetesAPIGroupOf(apiVersion string) (KubernetesAPIGroup, bool) {
	for _, g := range KubernetesAPIGroups {
		if g.APIVersion() == apiVersion {
			return g, true
		}
	}
	return KubernetesAPIGroup{}, false
}

// kubernetesAPI is the stored Kubernetes API, loaded once per run.
type kubernetesAPI struct {
	api *OpenAPIDefinitions
	// pins maps each loaded group's Document to the pin measured against;
	// docPaths are the stored documents.
	pins     map[string]upstreamschemas.Pin
	docPaths []string
}

// loadKubernetesAPI loads every group's stored document at version into one
// set of named schemas. A group stored at another version only is loaded
// with a stale-pin finding; a group not stored is a missing-definition
// finding, and its schemas are absent (nil when no group is stored).
func loadKubernetesAPI(version string, store *upstreamschemas.Store) (*kubernetesAPI, []Finding, error) {
	k := &kubernetesAPI{pins: map[string]upstreamschemas.Pin{}}
	var findings []Finding
	docs := store.OpenAPIDocuments()
	for _, g := range KubernetesAPIGroups {
		want := g.Pin(version)
		var doc *upstreamschemas.Document
		var others []upstreamschemas.Document
		for i := range docs {
			switch {
			case docs[i].Pin == want:
				doc = &docs[i]
			case docs[i].Pin.Family() == want.Family():
				others = append(others, docs[i])
			}
		}
		if doc == nil {
			if len(others) == 0 {
				findings = append(findings, Finding{"definition:" + want.String(),
					fmt.Sprintf("%s names Kubernetes %s, whose %s OpenAPI is not in the store -- %s", SharedTypesManifestFileName, version, g.Name(), regenerateDefinitions)})
				continue
			}
			sort.Slice(others, func(i, j int) bool { return others[i].Pin.Version < others[j].Pin.Version })
			doc = &others[len(others)-1]
			findings = append(findings, Finding{"definition:" + doc.Pin.String(),
				fmt.Sprintf("stale pin: %s names Kubernetes %s, but the store holds %s -- %s", SharedTypesManifestFileName, version, doc.Pin, regenerateDefinitions)})
		}
		defs, err := ReadOpenAPI(doc.Body)
		if err != nil {
			return nil, nil, errors.Wrapf(err, "reading %s", doc.Path)
		}
		if k.api == nil {
			k.api = defs
		} else {
			k.api.merge(defs)
		}
		k.pins[g.Document] = doc.Pin
		k.docPaths = append(k.docPaths, doc.Path)
	}
	if k.api == nil {
		return nil, findings, nil
	}
	return k, findings, nil
}

// pinOf is the pin of the document that defines a named schema: its group's,
// or core/v1's for the apimachinery types every document carries.
func (k *kubernetesAPI) pinOf(schema string) upstreamschemas.Pin {
	for _, g := range KubernetesAPIGroups {
		if strings.HasPrefix(schema, g.Schemas) {
			if p, ok := k.pins[g.Document]; ok {
				return p
			}
		}
	}
	return k.pins[KubernetesAPIGroups[0].Document]
}
