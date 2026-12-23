package module

import "testing"

func TestCheckPortSendsTheDefaultAwsWouldFillIn(t *testing.T) {
	cases := []struct {
		checkType string
		port      int32
		want      int32
	}{
		{"HTTP", 0, 80},
		{"HTTP_STR_MATCH", 0, 80},
		{"HTTPS", 0, 443},
		{"HTTPS_STR_MATCH", 0, 443},
		{"HTTPS", 8443, 8443},
		{"TCP", 5432, 5432},
		{"CALCULATED", 0, 0},
		{"CLOUDWATCH_METRIC", 0, 0},
	}
	for _, c := range cases {
		if got := checkPort(c.checkType, c.port); got != c.want {
			t.Errorf("checkPort(%q, %d) = %d, want %d", c.checkType, c.port, got, c.want)
		}
	}
}
