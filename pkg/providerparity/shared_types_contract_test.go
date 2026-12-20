//go:build !codegen
// +build !codegen

package providerparity

import (
	"strings"
	"testing"

	kubernetesv1 "github.com/plantonhq/planton/catalog/kubernetes"
	"github.com/plantonhq/planton/pkg/kubernetes/upstreamschemas"
)

// storeDir is the upstream definitions store, relative to this package's
// directory (where go test and Bazel both run it).
const storeDir = "../kubernetes/upstreamschemas/definitions"

// The exact core/v1 library declares itself by name: every
// KubernetesCoreV1Api<X> is one, and exactly one, schema of the Kubernetes
// API the store holds -- core/v1 <X>, or meta/v1 <X> where core/v1 has none.
// A message whose name reaches no schema would never be measured, and one
// reaching two would be measured against a guess.
func TestSharedTypes_TheExactLibraryNamesItsKubernetesTypes(t *testing.T) {
	store, err := upstreamschemas.Load(storeDir)
	if err != nil {
		t.Fatal(err)
	}
	var core *upstreamschemas.Document
	for _, d := range store.OpenAPIDocuments() {
		if d.Pin.Family() == KubernetesCoreAPIPin("").Family() {
			d := d
			core = &d
		}
	}
	if core == nil {
		t.Fatal("the store holds no Kubernetes core/v1 API document")
	}
	docs := []upstreamschemas.Document{*core}
	api, err := ReadOpenAPI(core.Body)
	if err != nil {
		t.Fatal(err)
	}
	shared := &sharedTypes{pkg: sharedTypesPackage, manifest: &SharedTypesManifest{}, api: api}
	messages := kubernetesv1.File_catalog_kubernetes_core_v1_api_proto.Messages()
	if messages.Len() == 0 {
		t.Fatal("the exact library has no messages")
	}
	for i := 0; i < messages.Len(); i++ {
		md := messages.Get(i)
		name := strings.TrimPrefix(string(md.Name()), exactLibraryPrefix)
		var found []string
		for _, group := range exactLibraryGroups {
			if api.Has(group + name) {
				found = append(found, group+name)
			}
		}
		switch {
		case !strings.HasPrefix(string(md.Name()), exactLibraryPrefix):
			t.Errorf("%s is in the exact library but not named %s<upstream type>", md.Name(), exactLibraryPrefix)
		case len(found) != 1:
			t.Errorf("%s names %d schemas of Kubernetes %s (%v): want exactly one", md.Name(), len(found), docs[0].Pin.Version, found)
		case shared.upstreamOf(md) != found[0]:
			t.Errorf("%s resolves to %q, want %s", md.Name(), shared.upstreamOf(md), found[0])
		}
	}
}
