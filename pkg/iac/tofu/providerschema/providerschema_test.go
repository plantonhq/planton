package providerschema

import "testing"

const output = `{
 "format_version": "1.0",
 "provider_schemas": {
  "registry.opentofu.org/cloudflare/cloudflare": {
   "provider": {"block": {"attributes": {"api_token": {"type": "string", "optional": true, "sensitive": true}}}},
   "resource_schemas": {
    "cloudflare_workers_deployment": {"block": {"attributes": {
     "script_name": {"type": "string", "required": true},
     "created_on": {"type": "string", "computed": true},
     "annotations": {"optional": true, "computed": true, "nested_type": {"nesting_mode": "single", "attributes": {
      "workers_message": {"type": "string", "optional": true},
      "workers_triggered_by": {"type": "string", "computed": true}}}}}}}
   }
  }
 }
}`

func TestDecode_ReadsAResourceTypeOnDemand(t *testing.T) {
	schemas, err := Decode([]byte(output))
	if err != nil {
		t.Fatal(err)
	}
	provider := schemas.Provider("registry.opentofu.org/cloudflare/cloudflare")
	if provider == nil || schemas.ForSource("cloudflare/cloudflare") != provider {
		t.Fatal("the provider is found by its address and by its source")
	}
	if !provider.Provider.Block.Attributes["api_token"].Sensitive {
		t.Error("the provider's own block is read")
	}
	block, err := provider.Resource("cloudflare_workers_deployment")
	if err != nil || block == nil {
		t.Fatalf("resource not read: %v", err)
	}
	if !block.Attributes["created_on"].ComputedOnly() || block.Attributes["script_name"].ComputedOnly() {
		t.Error("computed-only is computed and neither optional nor required")
	}
	annotations := block.Attributes["annotations"]
	if annotations.ComputedOnly() || !annotations.NestedType.Attributes["workers_triggered_by"].ComputedOnly() {
		t.Error("a computed-and-optional block is settable; its computed child is not")
	}
	if missing, err := provider.Resource("cloudflare_nothing"); missing != nil || err != nil {
		t.Error("an unknown resource type is nil with no error")
	}
}
