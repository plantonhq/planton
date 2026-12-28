package module

import "testing"

func TestSplitDockerImage(t *testing.T) {
	digest := "sha256:" + "a1b2c3d4a1b2c3d4a1b2c3d4a1b2c3d4a1b2c3d4a1b2c3d4a1b2c3d4a1b2c3d4"
	cases := []struct {
		reference string
		want      dockerImage
	}{
		{"myregistry.azurecr.io/web/quote-api:1.4.2", dockerImage{"https://myregistry.azurecr.io", "web/quote-api:1.4.2"}},
		{"myregistry.azurecr.io/web/quote-api:1.4.2@" + digest, dockerImage{"https://myregistry.azurecr.io", "web/quote-api@" + digest}},
		{"ghcr.io/acme/site@" + digest, dockerImage{"https://ghcr.io", "acme/site@" + digest}},
		{"localhost:5000/app:dev", dockerImage{"https://localhost:5000", "app:dev"}},
		{"nginx:1.27", dockerImage{dockerHubRegistryURL, "nginx:1.27"}},
		{"acme/site:2", dockerImage{dockerHubRegistryURL, "acme/site:2"}},
	}
	for _, c := range cases {
		if got := splitDockerImage(c.reference); got != c.want {
			t.Errorf("splitDockerImage(%q) = %+v, want %+v", c.reference, got, c.want)
		}
	}
}
