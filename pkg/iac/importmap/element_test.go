package importmap

import (
	"testing"

	"github.com/plantonhq/planton/catalog/digitalocean"
	bucketv1 "github.com/plantonhq/planton/catalog/digitalocean/digitaloceanbucket/v1alpha1"

	nicv1 "github.com/plantonhq/planton/catalog/azure/azurenetworkinterface/v1alpha1"
	kindv1 "github.com/plantonhq/planton/iac/catalogkindimportmap/v1"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
)

func ref(value string) *foreignkeyv1.StringValueOrRef {
	return &foreignkeyv1.StringValueOrRef{LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: value}}
}

func nicSpec() *nicv1.AzureNetworkInterfaceSpec {
	return &nicv1.AzureNetworkInterfaceSpec{
		ApplicationSecurityGroupIds: []*foreignkeyv1.StringValueOrRef{ref("/subscriptions/s/resourceGroups/g/providers/Microsoft.Network/applicationSecurityGroups/asg-a"), ref("/subscriptions/s/resourceGroups/g/providers/Microsoft.Network/applicationSecurityGroups/asg-b")},
		IpConfigurations: []*nicv1.AzureNetworkInterfaceIpConfiguration{
			{Name: "primary", LoadBalancerBackendAddressPoolIds: []*foreignkeyv1.StringValueOrRef{ref("pool-0"), ref("pool-1")}},
			{Name: "secondary", LoadBalancerBackendAddressPoolIds: []*foreignkeyv1.StringValueOrRef{ref("pool-2")}},
		},
	}
}

func TestSpecElementCountIndex(t *testing.T) {
	source := &kindv1.FromSpecElement{Path: "application_security_group_ids[$index].value"}
	got := specElementValue(nicSpec(), source, ResolveContext{AddressIndex: 1, HasAddressIndex: true})
	if got != "/subscriptions/s/resourceGroups/g/providers/Microsoft.Network/applicationSecurityGroups/asg-b" {
		t.Fatalf("got %q", got)
	}
	if got := specElementValue(nicSpec(), source, ResolveContext{}); got != "" {
		t.Fatalf("no count index must resolve empty, got %q", got)
	}
	if got := specElementValue(nicSpec(), source, ResolveContext{AddressIndex: 5, HasAddressIndex: true}); got != "" {
		t.Fatalf("an index past the list must resolve empty, got %q", got)
	}
}

func TestSpecElementMatchByKeyGroups(t *testing.T) {
	source := &kindv1.FromSpecElement{
		Path:       "ip_configurations[name=$config].load_balancer_backend_address_pool_ids[$position].value",
		KeyPattern: &kindv1.ImportValuePattern{Pattern: `^(?P<config>[^/]+)/(?P<position>\d+)$`, Group: "config"},
	}
	if got := specElementValue(nicSpec(), source, ResolveContext{AddressKey: "secondary/0"}); got != "pool-2" {
		t.Fatalf("got %q, want pool-2", got)
	}
	if got := specElementValue(nicSpec(), source, ResolveContext{AddressKey: "primary/1"}); got != "pool-1" {
		t.Fatalf("got %q, want pool-1", got)
	}
	if got := specElementValue(nicSpec(), source, ResolveContext{AddressKey: "missing/0"}); got != "" {
		t.Fatalf("an unmatched element must resolve empty, got %q", got)
	}
}

func TestSpecElementTransforms(t *testing.T) {
	last := &kindv1.FromSpecElement{
		Path:      "application_security_group_ids[$index].value",
		Transform: &kindv1.ImportValueTransform{Kind: &kindv1.ImportValueTransform_LastPathSegment{LastPathSegment: true}},
	}
	if got := specElementValue(nicSpec(), last, ResolveContext{HasAddressIndex: true}); got != "asg-a" {
		t.Fatalf("last_path_segment got %q", got)
	}
	pattern := &kindv1.FromSpecElement{
		Path: "application_security_group_ids[$index].value",
		Transform: &kindv1.ImportValueTransform{Kind: &kindv1.ImportValueTransform_Pattern{Pattern: &kindv1.ImportValuePattern{
			Pattern: `^/subscriptions/(?P<subscription>[^/]+)/resourceGroups/(?P<group>[^/]+)/`, Group: "group"}}},
	}
	if got := specElementValue(nicSpec(), pattern, ResolveContext{HasAddressIndex: true}); got != "g" {
		t.Fatalf("pattern transform got %q", got)
	}
}

func TestAddressKeyPatternSplitsAGoogleGrant(t *testing.T) {
	role := &kindv1.ImportValuePattern{Pattern: `^(?P<role>(?:roles|projects/[^/]+/roles|organizations/[^/]+/roles)/[^/|]+)[/|](?P<member>.+)$`, Group: "role"}
	member := &kindv1.ImportValuePattern{Pattern: role.Pattern, Group: "member"}
	for key, want := range map[string][2]string{
		"roles/storage.objectViewer/user:a@example.com":                      {"roles/storage.objectViewer", "user:a@example.com"},
		"projects/p/roles/custom|serviceAccount:x@p.iam.gserviceaccount.com": {"projects/p/roles/custom", "serviceAccount:x@p.iam.gserviceaccount.com"},
		"roles/viewer/principal://iam.googleapis.com/projects/1/x":           {"roles/viewer", "principal://iam.googleapis.com/projects/1/x"},
	} {
		if got := patternGroup(role, key); got != want[0] {
			t.Errorf("%s: role %q, want %q", key, got, want[0])
		}
		if got := patternGroup(member, key); got != want[1] {
			t.Errorf("%s: member %q, want %q", key, got, want[1])
		}
	}
}

func TestFromConnectionResolves(t *testing.T) {
	d := &kindv1.ImportValueDerivation{Source: &kindv1.ImportValueDerivation_FromConnection{FromConnection: "project_id"}}
	if got := resolveDerivation(d, ResolveContext{ConnectionFacts: map[string]string{"project_id": "acme-prod"}}); got != "acme-prod" {
		t.Fatalf("got %q", got)
	}
	if got := resolveDerivation(d, ResolveContext{}); got != "" {
		t.Fatalf("no connection must resolve empty, got %q", got)
	}
}

func TestValidateSpecElement(t *testing.T) {
	desc := (&nicv1.AzureNetworkInterfaceSpec{}).ProtoReflect().Descriptor()
	good := &kindv1.FromSpecElement{
		Path:       "ip_configurations[name=$config].load_balancer_backend_address_pool_ids[$position].value",
		KeyPattern: &kindv1.ImportValuePattern{Pattern: `^(?P<config>[^/]+)/(?P<position>\d+)$`},
	}
	if err := ValidateSpecElement(desc, good); err != nil {
		t.Fatalf("valid path refused: %v", err)
	}
	for path, keyPattern := range map[string]string{
		"ip_configurations.name":                         "",                 // repeated without selector
		"name[$index]":                                   "",                 // singular with selector
		"application_security_group_ids[$index]":         "",                 // message leaf
		"ip_configurations[name=$nope].name":             `^(?P<config>.+)$`, // unknown group
		"ip_configurations[missing=$key].name":           "",                 // unknown match field
		"application_security_group_ids[$index].nothing": "",                 // unknown field
	} {
		source := &kindv1.FromSpecElement{Path: path}
		if keyPattern != "" {
			source.KeyPattern = &kindv1.ImportValuePattern{Pattern: keyPattern}
		}
		if err := ValidateSpecElement(desc, source); err == nil {
			t.Errorf("%s: invalid path accepted", path)
		}
	}
}

func TestParseTofuAddressIndex(t *testing.T) {
	if i, ok := ParseTofuAddressIndex("azurerm_x.main[3]"); !ok || i != 3 {
		t.Fatalf("got %d %v", i, ok)
	}
	if _, ok := ParseTofuAddressIndex(`azurerm_x.main["k"]`); ok {
		t.Fatal("a for_each key is not a count index")
	}
	if _, ok := ParseTofuAddressIndex("azurerm_x.main"); ok {
		t.Fatal("a single instance has no index")
	}
}

func TestParseIDInvertsRenderID(t *testing.T) {
	for _, c := range []struct {
		format, id string
		want       map[string]string
	}{
		{"{project}/{service}", "acme-prod/compute.googleapis.com", map[string]string{"project": "acme-prod", "service": "compute.googleapis.com"}},
		{"{api_version}//{kind}//{name}[//{namespace}]", "v1//ConfigMap//c//ns", map[string]string{"api_version": "v1", "kind": "ConfigMap", "name": "c", "namespace": "ns"}},
		{"{api_version}//{kind}//{name}[//{namespace}]", "v1//Namespace//n", map[string]string{"api_version": "v1", "kind": "Namespace", "name": "n"}},
		{"projects/{project}/locations/{location}/reservations/{reservation}/assignments/{assignment}", "projects/p/locations/us/reservations/r/assignments/123", map[string]string{"project": "p", "location": "us", "reservation": "r", "assignment": "123"}},
	} {
		got := ParseID(c.format, c.id)
		for k, v := range c.want {
			if got[k] != v {
				t.Errorf("%s from %s: %s = %q, want %q", c.format, c.id, k, got[k], v)
			}
		}
		if len(got) != len(c.want) {
			t.Errorf("%s from %s: got %v", c.format, c.id, got)
		}
	}
	if ParseID("{project}/{service}", "no-slash") != nil {
		t.Error("a non-matching ID must yield nil")
	}
}

func TestAnEnumRendersByItsName(t *testing.T) {
	spec := &bucketv1.DigitalOceanBucketSpec{Region: digitalocean.DigitalOceanRegion_nyc3}
	if got := specFieldValue(spec, "region"); got != "nyc3" {
		t.Fatalf("from_spec_field got %q, want nyc3", got)
	}
	if got := specElementValue(spec, &kindv1.FromSpecElement{Path: "region"}, ResolveContext{}); got != "nyc3" {
		t.Fatalf("from_spec_element got %q, want nyc3", got)
	}
}

func TestAnUnsetEnumResolvesEmpty(t *testing.T) {
	if got := specFieldValue(&bucketv1.DigitalOceanBucketSpec{}, "region"); got != "" {
		t.Fatalf("an enum left unset must resolve empty so the next derivation answers, got %q", got)
	}
}

func TestValidateAdoptable(t *testing.T) {
	fromOutput := &kindv1.ImportValueDerivation{Source: &kindv1.ImportValueDerivation_FromOutput{FromOutput: "cluster_id"}}
	keyedOutput := &kindv1.ImportValueDerivation{Source: &kindv1.ImportValueDerivation_FromOutputKeyedByAddress{FromOutputKeyedByAddress: "ids"}}
	clusterSecret := &kindv1.ImportValueDerivation{Source: &kindv1.ImportValueDerivation_FromClusterSecretKey{FromClusterSecretKey: &kindv1.FromClusterSecretKey{Key: "password"}}}
	fromName := &kindv1.ImportValueDerivation{Source: &kindv1.ImportValueDerivation_FromMetadataName{FromMetadataName: true}}
	cases := []struct {
		name  string
		value *kindv1.ImportValue
		ok    bool
	}{
		{"deploy outputs only, no where_to_find", &kindv1.ImportValue{Name: "cluster_id", Derivations: []*kindv1.ImportValueDerivation{fromOutput, keyedOutput}}, false},
		// A cluster Secret is read where the module deploys, adopting or not.
		{"a cluster Secret, no where_to_find", &kindv1.ImportValue{Name: "password", Derivations: []*kindv1.ImportValueDerivation{clusterSecret}}, true},
		{"deploy outputs only, with where_to_find", &kindv1.ImportValue{Name: "cluster_id", Derivations: []*kindv1.ImportValueDerivation{fromOutput}, WhereToFind: "The cluster's page, its ID"}, true},
		{"one derivation a person's resource still has", &kindv1.ImportValue{Name: "cluster_id", Derivations: []*kindv1.ImportValueDerivation{fromOutput, fromName}}, true},
		{"no derivations, no where_to_find", &kindv1.ImportValue{Name: "cluster_id"}, false},
		{"no derivations, with where_to_find", &kindv1.ImportValue{Name: "cluster_id", WhereToFind: "The cluster's page"}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := ValidateAdoptable(c.value)
			if (err == nil) != c.ok {
				t.Fatalf("ValidateAdoptable() = %v, want ok=%v", err, c.ok)
			}
		})
	}
}
