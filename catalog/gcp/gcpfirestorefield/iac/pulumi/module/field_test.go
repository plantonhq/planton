package module

import (
	"sync"
	"testing"

	gcpfirestorefieldv1alpha1 "github.com/plantonhq/planton/catalog/gcp/gcpfirestorefield/v1alpha1"
	"github.com/plantonhq/planton/shared"
	"github.com/pulumi/pulumi/sdk/v3/go/common/resource"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// mocks answers the program's registrations the way the provider answers a
// field with a TTL policy: its inputs, its resource name, and the TTL state
// Google reports while it applies the policy. It keeps the field's inputs so
// a test can read what the program sent.
type mocks struct {
	mu          sync.Mutex
	fieldInputs resource.PropertyMap
}

func (m *mocks) NewResource(args pulumi.MockResourceArgs) (string, resource.PropertyMap, error) {
	state := args.Inputs.Copy()
	if args.TypeToken == "gcp:firestore/field:Field" {
		m.mu.Lock()
		m.fieldInputs = args.Inputs.Copy()
		m.mu.Unlock()
		state["name"] = resource.NewStringProperty("projects/p/databases/app-db/collectionGroups/sessions/fields/expiresAt")
		if ttl, ok := args.Inputs["ttlConfig"]; ok && ttl.IsObject() {
			ttlState := ttl.ObjectValue().Copy()
			ttlState["state"] = resource.NewStringProperty("CREATING")
			state["ttlConfig"] = resource.NewObjectProperty(ttlState)
		}
	}
	return args.Name + "-id", state, nil
}

func (m *mocks) Call(args pulumi.MockCallArgs) (resource.PropertyMap, error) {
	return args.Args, nil
}

func run(t *testing.T, spec *gcpfirestorefieldv1alpha1.GcpFirestoreFieldSpec) resource.PropertyMap {
	t.Helper()
	m := &mocks{}
	iacInput := &gcpfirestorefieldv1alpha1.GcpFirestoreFieldIacInput{
		Target: &gcpfirestorefieldv1alpha1.GcpFirestoreField{
			Metadata: &shared.CatalogObjectMetadata{Name: "sessions-expires-at"},
			Spec:     spec,
		},
	}
	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		return Resources(ctx, iacInput)
	}, pulumi.WithMocks("gcp-firestore-field", "test", m))
	if err != nil {
		t.Fatalf("the program must run to completion: %v", err)
	}
	return m.fieldInputs
}

// TestResources_TtlAndExemption runs the whole program: a program that
// type-checks can still panic when its outputs are wired (an applier whose
// parameter the output cannot supply), and only running it proves the
// wiring. It also checks the two presence-shaped blocks reach the provider:
// exempt as an index_config with no indexes, a declared TTL block as a
// ttlConfig.
func TestResources_TtlAndExemption(t *testing.T) {
	inputs := run(t, &gcpfirestorefieldv1alpha1.GcpFirestoreFieldSpec{
		Collection:  "sessions",
		Field:       "expiresAt",
		IndexConfig: &gcpfirestorefieldv1alpha1.GcpFirestoreFieldIndexConfig{Exempt: boolPtr(true)},
		TtlConfig:   &gcpfirestorefieldv1alpha1.GcpFirestoreFieldTtlConfig{ExpirationOffset: "3600s"},
	})
	indexConfig, ok := inputs["indexConfig"]
	if !ok || !indexConfig.IsObject() {
		t.Fatalf("exempt must send an index_config block, got %v", inputs["indexConfig"])
	}
	if indexes, ok := indexConfig.ObjectValue()["indexes"]; ok && indexes.IsArray() && len(indexes.ArrayValue()) > 0 {
		t.Fatalf("exempt must send no indexes, got %v", indexes)
	}
	ttl, ok := inputs["ttlConfig"]
	if !ok || !ttl.IsObject() {
		t.Fatalf("a declared ttl_config must send a ttlConfig block, got %v", inputs["ttlConfig"])
	}
	if got := ttl.ObjectValue()["expirationOffset"]; !got.IsString() || got.StringValue() != "3600s" {
		t.Fatalf("expiration_offset must reach the provider, got %v", got)
	}
}

// TestResources_TtlSwitchedOff proves enabled: false keeps TTL off and an
// unset index_config leaves the inherited indexes alone.
func TestResources_TtlSwitchedOff(t *testing.T) {
	inputs := run(t, &gcpfirestorefieldv1alpha1.GcpFirestoreFieldSpec{
		Collection: "sessions",
		Field:      "expiresAt",
		TtlConfig:  &gcpfirestorefieldv1alpha1.GcpFirestoreFieldTtlConfig{Enabled: boolPtr(false)},
	})
	if _, ok := inputs["ttlConfig"]; ok {
		t.Fatalf("enabled: false must send no ttlConfig, got %v", inputs["ttlConfig"])
	}
	if _, ok := inputs["indexConfig"]; ok {
		t.Fatalf("an unset index_config must send nothing, got %v", inputs["indexConfig"])
	}
}

// TestResources_Indexes proves listed indexes reach the provider, each with
// only the arguments it sets.
func TestResources_Indexes(t *testing.T) {
	inputs := run(t, &gcpfirestorefieldv1alpha1.GcpFirestoreFieldSpec{
		Collection: "sessions",
		Field:      "tags",
		IndexConfig: &gcpfirestorefieldv1alpha1.GcpFirestoreFieldIndexConfig{
			Indexes: []*gcpfirestorefieldv1alpha1.GcpFirestoreFieldIndex{
				{ArrayConfig: "CONTAINS"},
				{Order: "ASCENDING", QueryScope: "COLLECTION_GROUP"},
			},
		},
	})
	indexes := inputs["indexConfig"].ObjectValue()["indexes"].ArrayValue()
	if len(indexes) != 2 {
		t.Fatalf("want 2 indexes, got %v", indexes)
	}
	first := indexes[0].ObjectValue()
	if first["arrayConfig"].StringValue() != "CONTAINS" || first.HasValue("order") || first.HasValue("queryScope") {
		t.Fatalf("the array-contains index must carry only arrayConfig, got %v", first)
	}
	second := indexes[1].ObjectValue()
	if second["order"].StringValue() != "ASCENDING" || second["queryScope"].StringValue() != "COLLECTION_GROUP" {
		t.Fatalf("the ordered index must carry its order and scope, got %v", second)
	}
}

func boolPtr(b bool) *bool { return &b }
