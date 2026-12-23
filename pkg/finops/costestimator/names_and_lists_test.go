package costestimator

import (
	"strings"
	"testing"

	bigtablev1 "github.com/plantonhq/planton/catalog/gcp/gcpbigtableinstance/v1alpha1"
	cloudsqlv1 "github.com/plantonhq/planton/catalog/gcp/gcpcloudsql/v1alpha1"
	derivationv1 "github.com/plantonhq/planton/finops/catalogkindcostderivation/v1"
)

// A size written inside a name is read exactly or refused: a name the rule
// does not know never prices as something else, and never fails the plan.
func TestANumberInsideANameIsReadOrRefused(t *testing.T) {
	for _, tc := range []struct {
		tier     string
		position int32
		want     string // empty when refused
	}{
		{"db-custom-4-15360", 1, "4"},
		{"db-custom-4-15360", 2, "15360"},
		{"db-custom-4-15360", 3, ""},
		{"db-custom-four-15360", 1, ""},
		{"db-custom--15360", 1, ""},
		{"db-custom-", 1, ""},
		{"db-f1-micro", 1, ""},
		{"", 1, ""},
	} {
		spec := &cloudsqlv1.GcpCloudSqlSpec{Tier: tc.tier}
		sc := scope{current: spec.ProtoReflect(), root: spec.ProtoReflect()}
		got, err := sc.namePart(&derivationv1.NamePart{FieldPath: "tier", Prefix: "db-custom-", Delimiter: "-", Position: tc.position})
		if tc.want != "" {
			if err != nil || got.RatString() != tc.want {
				t.Errorf("%q part %d: got %v, %v, want %s", tc.tier, tc.position, got, err, tc.want)
			}
			continue
		}
		if refusal, broken := asRefusal(err); refusal == nil || broken != nil {
			t.Errorf("%q part %d: got %v, %v, want a refusal", tc.tier, tc.position, got, err)
		}
	}
}

func TestAListGivesARegionOnlyWhenEveryElementAgrees(t *testing.T) {
	for _, tc := range []struct {
		name   string
		zones  []string
		zonal  bool
		want   string
		reason string
	}{
		{"one zone", []string{"asia-south1-a"}, true, "asia-south1", ""},
		{"two zones of one region", []string{"us-central1-a", "us-central1-b"}, true, "us-central1", ""},
		{"zones are compared as written without zone_to_region", []string{"us-central1-a", "us-central1-b"}, false, "", "different regions"},
		{"two regions", []string{"us-central1-a", "us-east1-b"}, true, "", "us-central1 and us-east1"},
		{"one element says nothing", []string{"us-central1-a", ""}, true, "", "is unset"},
		{"a placeholder says nothing", []string{"<zone>"}, true, "", "is unset"},
		{"an empty list", nil, true, "", "is empty"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			spec := &bigtablev1.GcpBigtableInstanceSpec{}
			for _, zone := range tc.zones {
				spec.Clusters = append(spec.Clusters, &bigtablev1.GcpBigtableInstanceCluster{Zone: zone})
			}
			sc := scope{current: spec.ProtoReflect(), root: spec.ProtoReflect()}
			got, err := resolveRegion(sc, &derivationv1.RegionBinding{
				FromList:     &derivationv1.RegionFromList{List: "clusters", FieldPath: "zone"},
				ZoneToRegion: tc.zonal,
			})
			if tc.reason == "" {
				if err != nil || got != tc.want {
					t.Fatalf("got %q, %v, want %s", got, err, tc.want)
				}
				return
			}
			if refusal, broken := asRefusal(err); refusal == nil || broken != nil || !strings.Contains(err.Error(), tc.reason) {
				t.Fatalf("got %q, %v, want a refusal saying %q", got, err, tc.reason)
			}
		})
	}
}
