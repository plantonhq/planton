package costestimator

import (
	"math/big"
	"strings"
	"testing"

	aksclusterv1 "github.com/plantonhq/planton/catalog/azure/azureakscluster/v1alpha1"
	aksnodepoolv1 "github.com/plantonhq/planton/catalog/azure/azureaksnodepool/v1alpha1"
	containerappv1 "github.com/plantonhq/planton/catalog/azure/azurecontainerapp/v1alpha1"
	loadbalancerv1 "github.com/plantonhq/planton/catalog/azure/azureloadbalancer/v1alpha1"
	gkeclusterv1 "github.com/plantonhq/planton/catalog/gcp/gcpgkecluster/v1alpha1"
	gkenodepoolv1 "github.com/plantonhq/planton/catalog/gcp/gcpgkenodepool/v1alpha1"
	derivationv1 "github.com/plantonhq/planton/finops/catalogkindcostderivation/v1"
	pricebookv1 "github.com/plantonhq/planton/finops/pricebook/v1"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
)

func slugPrice(slug string) *derivationv1.LineRule_PriceSlug {
	return &derivationv1.LineRule_PriceSlug{PriceSlug: slug}
}

func at(entry *pricebookv1.PriceBookEntry, price string) *pricebookv1.PriceBookEntry {
	entry.Prices[0].ListUnitPrice = price
	return entry
}

// poolSpec prices an AKS node pool in its cluster's region, with a ceiling
// only the cluster's own setting could cap.
func poolSpec() *derivationv1.CatalogKindCostDerivationSpec {
	return &derivationv1.CatalogKindCostDerivationSpec{
		Currency: "USD", HoursPerMonth: 730,
		Region: &derivationv1.RegionBinding{FromField: "$cluster.region", Assumption: "eastus"},
		Links:  []*derivationv1.Link{{Name: "cluster", ViaField: "kubernetes_cluster_id", Kind: "AzureAksCluster"}},
		Lines: []*derivationv1.LineRule{{
			SkuMeter: "nodes", Price: slugPrice("node"), Basis: "nodes",
			Quantity: []*derivationv1.QuantityFactor{constantFactor("2")},
		}},
		Rates: []*derivationv1.RateRule{{
			SkuMeter: "traffic", Price: &derivationv1.RateRule_PriceSlug{PriceSlug: "node"}, Basis: "every GB",
		}},
	}
}

func clusterIn(region string) Links {
	return Links{"cluster": (&aksclusterv1.AzureAksClusterSpec{Region: region}).ProtoReflect()}
}

func TestALinkedRegionPricesTheChild(t *testing.T) {
	book := entriesBySlug(usdEntry("node", "Virtual Machines", "hours", "westeurope"))
	pool := &aksnodepoolv1.AzureAksNodePool{Spec: &aksnodepoolv1.AzureAksNodePoolSpec{}}

	preset, refusal, err := Evaluate(pool, poolSpec(), book, clusterIn("westeurope"))
	if err != nil || refusal != nil || preset.GetRegionAssumption() != "westeurope" {
		t.Fatalf("err=%v refusal=%+v preset=%v", err, refusal, preset)
	}

	// The cluster cannot be read: eastus is never assumed in its place.
	_, refusal, err = Evaluate(pool, poolSpec(), book, nil)
	if err != nil || refusal == nil || !strings.Contains(refusal.Reason, "AzureAksCluster") || len(refusal.Rates) != 0 {
		t.Fatalf("an unreadable cluster must refuse, naming it: err=%v refusal=%+v", err, refusal)
	}
}

func TestOnlyACeilingNeedingALinkKeepsThePriceNow(t *testing.T) {
	spec := poolSpec()
	spec.Region = &derivationv1.RegionBinding{Assumption: "eastus"}
	spec.Lines[0].AtMostBasis = "ceiling"
	spec.Lines[0].AtMostQuantity = []*derivationv1.QuantityFactor{{Factor: &derivationv1.QuantityFactor_ZoneCount{ZoneCount: &derivationv1.ZoneCount{
		LocationField: "$cluster.region", RegionalDefault: "3",
	}}}}
	book := entriesBySlug(usdEntry("node", "Virtual Machines", "hours", "eastus"))
	pool := &aksnodepoolv1.AzureAksNodePool{Spec: &aksnodepoolv1.AzureAksNodePoolSpec{}}

	preset, refusal, err := Evaluate(pool, spec, book, nil)
	if err != nil || refusal != nil {
		t.Fatalf("err=%v refusal=%+v", err, refusal)
	}
	if preset.GetQuantityLines()[0].GetPricingQuantity() != "2" || preset.GetQuantityLines()[0].GetAtMostQuantity() != "" ||
		!strings.Contains(preset.GetAtMostUnknownReason(), "AzureAksCluster") {
		t.Errorf("want 2 now and an unknown maximum naming the cluster, got %v", preset)
	}

	preset, _, err = Evaluate(pool, spec, book, clusterIn("westeurope"))
	if err != nil || preset.GetQuantityLines()[0].GetAtMostQuantity() != "3" || preset.GetAtMostUnknownReason() != "" {
		t.Errorf("with the cluster read, want at most 3: err=%v %v", err, preset)
	}
}

func TestARefusalStatesTheRatesThatStillApply(t *testing.T) {
	spec := poolSpec()
	spec.Region = &derivationv1.RegionBinding{Assumption: "eastus"}
	spec.Refusals = []*derivationv1.RefusalRule{{
		When: []*derivationv1.Condition{condition("vm_size", derivationv1.Condition_is_unset, "")}, Reason: "no size",
	}}
	_, refusal, err := Evaluate(&aksnodepoolv1.AzureAksNodePool{Spec: &aksnodepoolv1.AzureAksNodePoolSpec{}}, spec,
		entriesBySlug(usdEntry("node", "Virtual Machines", "hours", "eastus")), nil)
	if err != nil || refusal == nil || refusal.Reason != "no size" {
		t.Fatalf("err=%v refusal=%+v", err, refusal)
	}
	if len(refusal.Rates) != 1 || refusal.Rates[0].GetPrice() != "node" || refusal.Currency != "USD" || refusal.Region != "eastus" {
		t.Errorf("want the traffic rate in USD for eastus, got %+v", refusal)
	}
}

func TestTablesPickARowOrRefuse(t *testing.T) {
	pool := func(size string, disk int32) *aksnodepoolv1.AzureAksNodePool {
		return &aksnodepoolv1.AzureAksNodePool{Spec: &aksnodepoolv1.AzureAksNodePoolSpec{VmSize: size, OsDiskSizeGb: disk}}
	}
	spec := poolSpec()
	spec.Region = &derivationv1.RegionBinding{Assumption: "eastus"}
	spec.Rates = nil
	spec.Tables = []*derivationv1.ValueTable{
		{Name: "sizes", Rows: []*derivationv1.ValueRow{
			{Match: []string{"D2", "D4"}, Values: map[string]string{"cores": "0.5"}},
		}},
		{Name: "tiers", Rows: []*derivationv1.ValueRow{
			{UpTo: "128", Values: map[string]string{"tier": "P10"}},
			{UpTo: "256", Values: map[string]string{"tier": "P15"}},
		}},
	}
	spec.Lines[0].Quantity = []*derivationv1.QuantityFactor{{Factor: &derivationv1.QuantityFactor_FromTable{
		FromTable: &derivationv1.TableValue{Table: "sizes", Column: "cores", FieldPath: "vm_size"},
	}}}
	spec.Lines[0].Price = &derivationv1.LineRule_PriceLookup{PriceLookup: &derivationv1.PriceLookup{
		ServiceName: "Storage", PricingUnit: "months",
		Attributes: []*derivationv1.AttributeBinding{{Key: "tier", Value: &derivationv1.AttributeBinding_FromTable{
			FromTable: &derivationv1.TableValue{Table: "tiers", Column: "tier", FieldPath: "os_disk_size_gb", DefaultWhenUnset: "128"},
		}}},
	}}
	tier := func(name string) *pricebookv1.PriceBookEntry {
		entry := usdEntry(strings.ToLower(name), "Storage", "months", "eastus")
		entry.Attributes = map[string]string{"tier": name}
		return entry
	}
	book := entriesBySlug(tier("P10"), tier("P15"))

	for _, test := range []struct {
		size  string
		disk  int32
		price string
	}{
		{"D2", 100, "p10"}, {"D4", 128, "p10"}, {"D4", 129, "p15"}, {"D4", 256, "p15"},
		{"D4", 257, ""}, {"D8", 100, ""}, {"", 100, ""},
	} {
		preset, refusal, err := Evaluate(pool(test.size, test.disk), spec, book, nil)
		if err != nil {
			t.Fatalf("%+v: %v", test, err)
		}
		if test.price == "" {
			if refusal == nil {
				t.Errorf("%+v: want a refusal, got %v", test, preset)
			}
			continue
		}
		if refusal != nil || preset.GetQuantityLines()[0].GetPrice() != test.price || preset.GetQuantityLines()[0].GetPricingQuantity() != "0.5" {
			t.Errorf("%+v: refusal=%+v preset=%v", test, refusal, preset)
		}
	}
}

func TestSizesWrittenAsText(t *testing.T) {
	for _, test := range []struct {
		text string
		unit derivationv1.SizeUnit
		want string
	}{
		{"500m", derivationv1.SizeUnit_cpu_cores, "0.5"}, {"2", derivationv1.SizeUnit_cpu_cores, "2"}, {"0.25", derivationv1.SizeUnit_cpu_cores, "0.25"},
		{"1Gi", derivationv1.SizeUnit_memory_gib, "1"}, {"512Mi", derivationv1.SizeUnit_memory_gib, "0.5"}, {"0.5Gi", derivationv1.SizeUnit_memory_gib, "0.5"},
		{"1073741824", derivationv1.SizeUnit_memory_gib, "1"}, {"1.5", derivationv1.SizeUnit_size_unit_unspecified, "1.5"},
		{"1Gi", derivationv1.SizeUnit_cpu_cores, ""}, {"500m", derivationv1.SizeUnit_memory_gib, ""}, {"large", derivationv1.SizeUnit_memory_gib, ""},
	} {
		got, ok := parseSize(test.text, test.unit)
		if ok != (test.want != "") || ok && plainDecimal(got) != test.want {
			t.Errorf("parseSize(%q, %s) = %v, %v, want %q", test.text, test.unit, got, ok, test.want)
		}
	}
}

func TestAReplicaFloorReachesEveryContainer(t *testing.T) {
	spec := poolSpec()
	spec.Region = &derivationv1.RegionBinding{Assumption: "eastus"}
	spec.Links, spec.Rates = nil, nil
	idle, active := usdEntry("idle", "ACA", "seconds", "eastus"), usdEntry("active", "ACA", "seconds", "eastus")
	perReplica := func(replicas string) []*derivationv1.QuantityFactor {
		return []*derivationv1.QuantityFactor{fieldFactor("cpu", ""), fieldFactor(replicas, "")}
	}
	spec.Lines = []*derivationv1.LineRule{{
		SkuMeter: "vcpu", ExpandOver: "containers", Price: slugPrice("idle"), Basis: "waiting",
		Quantity: perReplica("$root.min_replicas"), AtMostQuantity: perReplica("$root.max_replicas"), AtMostBasis: "busy",
		AtMostPrice: &derivationv1.LineRule_AtMostPriceSlug{AtMostPriceSlug: "active"},
	}}
	app := func(min, max int32) *containerappv1.AzureContainerApp {
		return &containerappv1.AzureContainerApp{Spec: &containerappv1.AzureContainerAppSpec{
			MinReplicas: &min, MaxReplicas: &max,
			Containers: []*containerappv1.AzureContainerAppContainer{{Cpu: 0.5}, {Cpu: 1.5}},
		}}
	}

	line := func(min, max int32) (string, string, string, string) {
		preset, refusal, err := Evaluate(app(min, max), spec, entriesBySlug(at(idle, "1"), at(active, "8")), nil)
		if err != nil || refusal != nil || len(preset.GetQuantityLines()) != 1 {
			t.Fatalf("min %d max %d: err=%v refusal=%+v preset=%v", min, max, err, refusal, preset)
		}
		l := preset.GetQuantityLines()[0]
		return l.GetPricingQuantity(), l.GetPrice(), l.GetAtMostQuantity(), l.GetAtMostPrice()
	}
	// Two containers of 0.5 and 1.5 vCPU.
	if now, price, most, mostPrice := line(1, 4); now != "2" || price != "idle" || most != "8" || mostPrice != "active" {
		t.Errorf("1 to 4 replicas: %s %s, %s %s", now, price, most, mostPrice)
	}
	// One replica can still go from waiting to busy: same quantity, dearer rate.
	if now, _, most, mostPrice := line(1, 1); now != "2" || most != "2" || mostPrice != "active" {
		t.Errorf("1 to 1 replica: %s, %s %s", now, most, mostPrice)
	}
	// From zero there is no idle charge now, and the ceiling is all busy.
	if now, price, most, _ := line(0, 4); now != "0" || price != "active" || most != "8" {
		t.Errorf("0 to 4 replicas: %s %s, %s", now, price, most)
	}
}

func TestZonesAreCountedInTheProvidersOrder(t *testing.T) {
	count := &derivationv1.ZoneCount{
		Lists: []*derivationv1.ZoneList{
			{FieldPath: "node_locations"},
			{FieldPath: "$cluster.node_locations", AddsToLocationZone: true},
		},
		LocationField: "$cluster.location", RegionalDefault: "3",
	}
	for name, test := range map[string]struct {
		pool, cluster []string
		location      string
		want          int64
	}{
		"the pool's own zones":                {[]string{"a", "b"}, []string{"a", "b", "c"}, "us-central1", 2},
		"the cluster's zones":                 {nil, []string{"us-central1-a", "us-central1-b"}, "us-central1", 2},
		"a zonal cluster's zones and its own": {nil, []string{"us-central1-b", "us-central1-c"}, "us-central1-a", 3},
		"its own zone listed twice":           {nil, []string{"us-central1-a", "us-central1-b"}, "us-central1-a", 2},
		"a zonal cluster naming none":         {nil, nil, "us-central1-a", 1},
		"a regional cluster naming none":      {nil, nil, "us-central1", 3},
	} {
		sc := zoneScope(test.pool, test.cluster, test.location)
		got, err := sc.zoneCount(count)
		if err != nil || got.Cmp(big.NewRat(test.want, 1)) != 0 {
			t.Errorf("%s: got %v, %v, want %d", name, got, err, test.want)
		}
	}
	sc := zoneScope([]string{"a", "b"}, nil, "")
	sc.links = nil
	if got, err := sc.zoneCount(count); err != nil || got.Cmp(big.NewRat(2, 1)) != 0 {
		t.Errorf("a pool naming its zones never needs its cluster: %v, %v", got, err)
	}
	sc = zoneScope(nil, nil, "us-central1")
	sc.links = nil
	if _, err := sc.zoneCount(count); err == nil {
		t.Error("a cluster that can't be read must refuse, never default")
	}
}

func TestIncludedElementsAreFree(t *testing.T) {
	sum := &derivationv1.SumOfCounts{CountOf: []string{"rules", "outbound_rules"}, Included: "5"}
	for _, test := range []struct {
		rules, outbound int
		want            int64
	}{{0, 0, 0}, {4, 1, 0}, {4, 3, 2}, {0, 6, 1}} {
		spec := &loadbalancerv1.AzureLoadBalancerSpec{}
		for i := 0; i < test.rules; i++ {
			spec.Rules = append(spec.Rules, &loadbalancerv1.AzureLoadBalancerRule{})
		}
		for i := 0; i < test.outbound; i++ {
			spec.OutboundRules = append(spec.OutboundRules, &loadbalancerv1.AzureLoadBalancerOutboundRule{})
		}
		got, err := (scope{current: spec.ProtoReflect(), root: spec.ProtoReflect(), spec: &derivationv1.CatalogKindCostDerivationSpec{}}).sumOfCounts(sum)
		if err != nil || got.Cmp(big.NewRat(test.want, 1)) != 0 {
			t.Errorf("%d and %d: got %v, %v, want %d", test.rules, test.outbound, got, err, test.want)
		}
	}
}

func zoneScope(pool, cluster []string, location string) scope {
	poolSpec := &gkenodepoolv1.GcpGkeNodePoolSpec{NodeLocations: pool}
	clusterSpec := &gkeclusterv1.GcpGkeClusterSpec{NodeLocations: cluster, Location: location}
	return scope{
		current: poolSpec.ProtoReflect(), root: poolSpec.ProtoReflect(),
		links: Links{"cluster": clusterSpec.ProtoReflect()},
		spec:  &derivationv1.CatalogKindCostDerivationSpec{Links: []*derivationv1.Link{{Name: "cluster", ViaField: "cluster_name", Kind: "GcpGkeCluster"}}},
	}
}

// A pool states its own location and inherits its cluster's. A location that
// refers to the cluster is unknown until the cluster answers, never assumed.
func TestARegionFallsBackToTheLinkedResource(t *testing.T) {
	binding := &derivationv1.RegionBinding{
		FromField: "location", ElseFromFields: []string{"$cluster.location"}, Assumption: "us-central1", ZoneToRegion: true,
	}
	literal := func(value string) *foreignkeyv1.StringValueOrRef {
		return &foreignkeyv1.StringValueOrRef{LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: value}}
	}
	reference := &foreignkeyv1.StringValueOrRef{LiteralOrRef: &foreignkeyv1.StringValueOrRef_ValueFrom{
		ValueFrom: &foreignkeyv1.ValueFromRef{Name: "cluster"},
	}}
	for name, test := range map[string]struct {
		location *foreignkeyv1.StringValueOrRef
		cluster  string // "" when the cluster can't be read
		want     string // "" for a refusal
	}{
		"typed, cluster unseen":          {literal("europe-west1-b"), "", "europe-west1"},
		"typed, cluster seen":            {literal("europe-west1"), "asia-south1", "europe-west1"},
		"a reference, cluster seen":      {reference, "asia-south1", "asia-south1"},
		"a reference, cluster unseen":    {reference, "", ""},
		"nothing stated, cluster unseen": {nil, "", ""},
	} {
		sc := zoneScope(nil, nil, test.cluster)
		if test.cluster == "" {
			sc.links = nil
		}
		pool := &gkenodepoolv1.GcpGkeNodePoolSpec{Location: test.location}
		sc.current, sc.root = pool.ProtoReflect(), pool.ProtoReflect()
		got, err := resolveRegion(sc, binding)
		if refusal, broken := asRefusal(err); broken != nil || got != test.want || (refusal != nil) != (test.want == "") {
			t.Errorf("%s: got %q, %v, want %q", name, got, err, test.want)
		}
	}

	// With no second path, a reference still never takes the assumption.
	binding.ElseFromFields = nil
	sc := zoneScope(nil, nil, "")
	pool := &gkenodepoolv1.GcpGkeNodePoolSpec{Location: reference}
	sc.current, sc.root = pool.ProtoReflect(), pool.ProtoReflect()
	if got, err := resolveRegion(sc, binding); err == nil {
		t.Errorf("a referenced location was priced in %q", got)
	}
}

// A setting another resource fills is unknown, so the table's default for
// an unset field never applies to it.
func TestATableNeverDefaultsAReferencedSetting(t *testing.T) {
	spec := &derivationv1.CatalogKindCostDerivationSpec{Tables: []*derivationv1.ValueTable{{
		Name: "any", Rows: []*derivationv1.ValueRow{{Match: []string{"x"}, Values: map[string]string{"v": "1"}}},
	}}}
	read := &derivationv1.TableValue{Table: "any", Column: "v", FieldPath: "kubernetes_cluster_id", DefaultWhenUnset: "x"}
	pool := &aksnodepoolv1.AzureAksNodePoolSpec{}
	sc := scope{current: pool.ProtoReflect(), root: pool.ProtoReflect(), spec: spec}
	if value, err := sc.tableValue(read); err != nil || value != "1" {
		t.Errorf("unset takes the default: %q, %v", value, err)
	}
	pool.KubernetesClusterId = &foreignkeyv1.StringValueOrRef{LiteralOrRef: &foreignkeyv1.StringValueOrRef_ValueFrom{
		ValueFrom: &foreignkeyv1.ValueFromRef{Name: "other"},
	}}
	if value, err := sc.tableValue(read); err == nil {
		t.Errorf("a referenced setting took the default: %q", value)
	}
}
