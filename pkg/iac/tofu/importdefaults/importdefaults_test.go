package importdefaults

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
			got, recorded, err := Record(store("cloudflare_secrets_store", tc.indexKey, "null"), []string{tc.address})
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
			if again, recorded, err := Record(got, []string{tc.address}); err != nil || recorded != nil || string(again) != string(got) {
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
			got, recorded, err := Record(tc.document, tc.addresses)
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
	if _, _, err := Record([]byte("not a state"), nil); err == nil {
		t.Fatal("expected an error")
	}
}
