package capacityestimator

import "testing"

func TestFlinkMemoryQuantity(t *testing.T) {
	for in, want := range map[string]string{
		"2048m": "2048Mi", "2g": "2Gi", "1536MB": "1536Mi", "512 kb": "512Ki", "1t": "1Ti", "100b": "100",
		"2Gi": "2Gi", "1536Mi": "1536Mi", "": "",
	} {
		if got := flinkMemoryQuantity(in); got != want {
			t.Errorf("flinkMemoryQuantity(%q) = %q, want %q", in, got, want)
		}
	}
}
