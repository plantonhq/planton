package importsettle

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// store is a state document holding one resource of the given type, with an
// optional index_key and the given value of force.
func store(resourceType, indexKey, force string) []byte {
	if indexKey != "" {
		indexKey = `"index_key":` + indexKey + `,`
	}
	return []byte(fmt.Sprintf(`{"version":4,"serial":12345678901234567890,"lineage":"l","resources":[
		{"mode":"managed","type":%q,"name":"main","instances":[{%s"attributes":{"id":"a<b","force":%s}}]}]}`,
		resourceType, indexKey, force))
}

func TestAnImportedStoreGetsTheProvidersDefault(t *testing.T) {
	for name, tc := range map[string]struct{ indexKey, address string }{
		"single":    {"", "cloudflare_secrets_store.main"},
		"by number": {"0", "cloudflare_secrets_store.main[0]"},
		"by key":    {`"a"`, `cloudflare_secrets_store.main["a"]`},
	} {
		t.Run(name, func(t *testing.T) {
			got, recorded, err := settleAll(store("cloudflare_secrets_store", tc.indexKey, "null"), []string{tc.address})
			if err != nil {
				t.Fatal(err)
			}
			if want := []string{tc.address + ".force"}; !reflect.DeepEqual(recorded, want) {
				t.Fatalf("recorded %v, want %v", recorded, want)
			}
			// Everything else is kept, the large number and the unescaped text included.
			for _, want := range []string{`"force": false`, `12345678901234567890`, `"a<b"`} {
				if !strings.Contains(string(got), want) {
					t.Errorf("the state lost %s:\n%s", want, got)
				}
			}
			if again, recorded, err := settleAll(got, []string{tc.address}); err != nil || recorded != nil || string(again) != string(got) {
				t.Errorf("a second import of the same store must change nothing: %v %v", recorded, err)
			}
		})
	}
}

func TestEverythingElseIsLeftUntouched(t *testing.T) {
	const address = "cloudflare_secrets_store.main"
	for name, tc := range map[string]struct {
		document  []byte
		addresses []string
	}{
		"a value someone set":        {store("cloudflare_secrets_store", "", "true"), []string{address}},
		"a store not being imported": {store("cloudflare_secrets_store", "", "null"), []string{"cloudflare_secrets_store.other"}},
		"another resource type":      {store("cloudflare_queue", "", "null"), []string{"cloudflare_queue.main"}},
		"an empty state":             {[]byte(`{"version":4,"resources":[]}`), []string{address}},
	} {
		t.Run(name, func(t *testing.T) {
			got, recorded, err := settleAll(tc.document, tc.addresses)
			if err != nil {
				t.Fatal(err)
			}
			if recorded != nil || string(got) != string(tc.document) {
				t.Fatalf("recorded %v and returned:\n%s", recorded, got)
			}
		})
	}
}

func TestAStateThatIsNotJSONIsRefused(t *testing.T) {
	if _, _, err := settleAll([]byte("not a state"), nil); err == nil {
		t.Fatal("expected an error")
	}
}

// settleAll is Settle with no planned values, returning what it recorded as
// bare "address.attribute" words, as the provider-default tests read them.
func settleAll(document []byte, addresses []string) ([]byte, []string, error) {
	got, settled, err := Settle(document, addresses, nil)
	var words []string
	for _, s := range settled {
		words = append(words, s.Attribute)
	}
	return got, words, err
}

func TestADatastreamImportGetsTheProvidersDefault(t *testing.T) {
	for _, kind := range []string{"google_datastream_private_connection", "google_datastream_stream"} {
		document := []byte(`{"version":4,"resources":[{"mode":"managed","type":"` + kind +
			`","name":"this","instances":[{"attributes":{"id":"x","create_without_validation":null}}]}]}`)
		got, settled, err := Settle(document, []string{kind + ".this"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(settled) != 1 || settled[0].Shape != ProviderDefault || !strings.Contains(string(got), `"create_without_validation": false`) {
			t.Errorf("%s: settled %v:\n%s", kind, settled, got)
		}
	}
}

func redshift(secretArn, manage string) []byte {
	return []byte(`{"version":4,"resources":[{"mode":"managed","type":"aws_redshift_cluster","name":"this","instances":[{"attributes":` +
		`{"id":"c","master_password_secret_arn":` + secretArn + `,"manage_master_password":` + manage + `}}]}]}`)
}

func TestARedshiftClusterWhosePasswordAWSManagesSaysSo(t *testing.T) {
	got, settled, err := Settle(redshift(`"arn:aws:secretsmanager:us-west-2:1:secret:rs"`, "null"), []string{"aws_redshift_cluster.this"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []Settled{{Attribute: "aws_redshift_cluster.this.manage_master_password", Shape: ImpliedValue}}
	if !reflect.DeepEqual(settled, want) || !strings.Contains(string(got), `"manage_master_password": true`) {
		t.Fatalf("settled %v:\n%s", settled, got)
	}
}

func TestARedshiftClusterWithItsOwnPasswordIsLeftAlone(t *testing.T) {
	for name, document := range map[string][]byte{
		"no secret":           redshift("null", "null"),
		"an empty secret ARN": redshift(`""`, "null"),
		"a value already set": redshift(`"arn:aws:secretsmanager:us-west-2:1:secret:rs"`, "false"),
	} {
		t.Run(name, func(t *testing.T) {
			got, settled, err := Settle(document, []string{"aws_redshift_cluster.this"}, nil)
			if err != nil || settled != nil || string(got) != string(document) {
				t.Fatalf("settled %v (%v):\n%s", settled, err, got)
			}
		})
	}
}

func TestOnlyACertificateNeedsAPlan(t *testing.T) {
	got := PlannedAddresses([]string{
		"azurerm_container_app_environment_certificate.main",
		`module.env["a.b"].azurerm_container_app_environment_certificate.main["x.y"]`,
		"aws_redshift_cluster.this",
		"cloudflare_secrets_store.main[0]",
	})
	want := []string{
		"azurerm_container_app_environment_certificate.main",
		`module.env["a.b"].azurerm_container_app_environment_certificate.main["x.y"]`,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
	if PlannedAddresses([]string{"aws_redshift_cluster.this"}) != nil {
		t.Fatal("no address needs a plan, so none must be named")
	}
}
