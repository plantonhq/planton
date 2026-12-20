package upstreamschemas

import (
	"strings"
	"testing"
)

func TestParsePin_EveryForm(t *testing.T) {
	cases := []struct {
		text              string
		kind              PinKind
		repository, chart string
		bundleURL         string
	}{
		{text: "chart:https://percona.github.io/percona-helm-charts/psmdb-operator@1.22.0", kind: PinChart,
			repository: "https://percona.github.io/percona-helm-charts", chart: "psmdb-operator"},
		{text: "chart:oci://ghcr.io/example/charts/thing@2.0.1", kind: PinChart,
			repository: "oci://ghcr.io/example/charts", chart: "thing"},
		{text: "bundle:https://example.com/releases/download/{{version}}/crds.yaml@v1.0.7", kind: PinBundle,
			bundleURL: "https://example.com/releases/download/v1.0.7/crds.yaml"},
		{text: "served:gke@1.36.4-gke.2046002", kind: PinServed},
	}
	for _, c := range cases {
		pin, err := ParsePin(c.text)
		if err != nil {
			t.Fatalf("%s: %v", c.text, err)
		}
		if pin.Kind != c.kind || pin.String() != c.text {
			t.Errorf("%s: read back as %s (%s)", c.text, pin, pin.Kind)
		}
		if pin.ChartRepository() != c.repository || pin.ChartName() != c.chart || pin.BundleURL() != c.bundleURL {
			t.Errorf("%s: repository %q chart %q bundle %q", c.text, pin.ChartRepository(), pin.ChartName(), pin.BundleURL())
		}
	}
}

func TestParsePin_RefusesWhatItCannotReadExactly(t *testing.T) {
	for _, text := range []string{
		"psmdb-operator@1.22.0",               // no kind
		"chart:https://example.com/charts/x",  // no version
		"chart:psmdb-operator@1.22.0",         // no repository
		"bundle:https://example.com/a.yaml@1", // no {{version}}
		"served:gke.example/x@1",              // a location, not a platform
		"helm:https://example.com/x@1",        // unknown kind
	} {
		if _, err := ParsePin(text); err == nil {
			t.Errorf("%s: read without an error", text)
		}
	}
}

func TestParseFamily(t *testing.T) {
	pin, err := ParseFamily("chart:https://charts.example.com/thing")
	if err != nil {
		t.Fatal(err)
	}
	if pin.Family() != "chart:https://charts.example.com/thing" || pin.At("1.2.3").String() != "chart:https://charts.example.com/thing@1.2.3" {
		t.Errorf("family read as %s", pin)
	}
}

func TestParseDocument(t *testing.T) {
	crd := Header(Pin{Kind: PinServed, Source: "gke", Version: "1.36"}, CRD, []string{"Captured by hand.", "", "kubectl get crd x"}) +
		"apiVersion: apiextensions.k8s.io/v1\nkind: CustomResourceDefinition\nspec:\n  group: cloud.google.com\n  names:\n    kind: ComputeClass\n"
	doc, err := ParseDocument("x.yaml", []byte(crd))
	if err != nil {
		t.Fatal(err)
	}
	if doc.Group != "cloud.google.com" || doc.Kind != "ComputeClass" || doc.Pin.Version != "1.36" {
		t.Errorf("read as %+v", doc)
	}
	if !strings.HasPrefix(string(doc.Body), "apiVersion:") {
		t.Errorf("body keeps the header: %q", doc.Body)
	}

	values := Header(Pin{Kind: PinChart, Source: "https://charts.example.com/thing", Version: "1.0.0"}, Values, nil) + "replicaCount: 1\n"
	if _, err := ParseDocument("v.yaml", []byte(values)); err != nil {
		t.Errorf("values: %v", err)
	}

	// Kubernetes publishes its OpenAPI as JSON, which is YAML: it is stored
	// as published, under the same header.
	openapi := Header(Pin{Kind: PinBundle, Source: "https://example.com/{{version}}/api__v1_openapi.json", Version: "v1.37.1"}, OpenAPI, nil) +
		`{"openapi":"3.0.0","components":{"schemas":{}}}` + "\n"
	doc, err = ParseDocument("o.yaml", []byte(openapi))
	if err != nil {
		t.Fatalf("openapi: %v", err)
	}
	if doc.Type != OpenAPI || !strings.HasPrefix(string(doc.Body), `{"openapi"`) {
		t.Errorf("openapi read as %+v", doc)
	}
	if got := (&Store{Documents: []Document{doc}}).OpenAPIDocuments(); len(got) != 1 {
		t.Errorf("OpenAPIDocuments: %d documents", len(got))
	}
}

func TestParseDocument_RefusesAnUnreadableIdentity(t *testing.T) {
	for name, raw := range map[string]string{
		"no header":          "replicaCount: 1\n",
		"no type":            "# upstream: served:gke@1\nkind: CustomResourceDefinition\n",
		"unknown type":       "# upstream: served:gke@1\n# document: manifest\nkind: Thing\n",
		"crd without kind":   "# upstream: served:gke@1\n# document: crd\nkind: CustomResourceDefinition\nspec: {}\n",
		"values off chart":   "# upstream: served:gke@1\n# document: values\nreplicaCount: 1\n",
		"openapi off bundle": "# upstream: chart:https://charts.example.com/x@1\n# document: openapi\n{}\n",
	} {
		if _, err := ParseDocument(name, []byte(raw)); err == nil {
			t.Errorf("%s: read without an error", name)
		}
	}
}
