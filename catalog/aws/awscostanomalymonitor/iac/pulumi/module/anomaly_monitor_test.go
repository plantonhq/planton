package module

import (
	"testing"

	structpb "google.golang.org/protobuf/types/known/structpb"
)

// What the provider reads back always names every member it knows, so the filter
// has to be sent that way or the monitor is replaced on every deploy.
func TestMonitorFilterJSONIsTheFormTheProviderReadsBack(t *testing.T) {
	const tagged = `{"And":null,"CostCategories":null,"Dimensions":null,"Not":null,"Or":null,"Tags":{"Key":"user:team","MatchOptions":null,"Values":["platform"]}}`

	cases := map[string]struct {
		filter map[string]any
		want   string
	}{
		"only what the person uses": {
			filter: map[string]any{"Tags": map[string]any{"Key": "team", "Values": []any{"platform"}}},
			want:   tagged,
		},
		"every member written out, one of them unknown to the plugin": {
			filter: map[string]any{
				"And": nil, "CostCategories": nil, "Dimensions": nil, "Not": nil, "Or": nil, "ProductAttributes": nil,
				"Tags": map[string]any{"Key": "user:team", "MatchOptions": nil, "Values": []any{"platform"}},
			},
			want: tagged,
		},
		"an AWS-generated tag keeps its prefix": {
			filter: map[string]any{"Tags": map[string]any{"Key": "aws:createdBy", "Values": []any{"x"}}},
			want:   `{"And":null,"CostCategories":null,"Dimensions":null,"Not":null,"Or":null,"Tags":{"Key":"aws:createdBy","MatchOptions":null,"Values":["x"]}}`,
		},
		"a dimension's key gets no prefix": {
			filter: map[string]any{"Dimensions": map[string]any{"Key": "LINKED_ACCOUNT", "Values": []any{"123456789012"}}},
			want:   `{"And":null,"CostCategories":null,"Dimensions":{"Key":"LINKED_ACCOUNT","MatchOptions":null,"Values":["123456789012"]},"Not":null,"Or":null,"Tags":null}`,
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			filter, err := structpb.NewStruct(c.filter)
			if err != nil {
				t.Fatal(err)
			}
			got, err := monitorFilterJSON(filter)
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want {
				t.Errorf("got  %s\nwant %s", got, c.want)
			}
		})
	}
}
