package driftsettings

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// The CloudflareWorker module's own declaration (catalog/cloudflare/cloudflareworker/iac/tf):
// force and code_update_strategy are sent when a deployment is created and never read back.
const workerModule = `
resource "cloudflare_workers_deployment" "main" {
  account_id = var.spec.account_id
  lifecycle {
    ignore_changes = [force, code_update_strategy]
  }
}

resource "cloudflare_worker" "main" {
  name = var.spec.worker_name
}

resource "terraform_data" "everything" {
  lifecycle { ignore_changes = all }
}

resource "cloudflare_dns_record" "nested" {
  lifecycle { ignore_changes = [settings.ipv4_only, tags[0]] }
}
`

func TestTofuIgnoredChanges_ReadsTheModulesDeclaration(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.tf"), []byte(workerModule), 0o600); err != nil {
		t.Fatal(err)
	}
	ignored, err := TofuIgnoredChanges(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{
		"cloudflare_workers_deployment.main": {"force", "code_update_strategy"},
		"terraform_data.everything":          {"*"},
		"cloudflare_dns_record.nested":       {"settings.ipv4_only", "tags[0]"},
	}
	if !reflect.DeepEqual(ignored, want) {
		t.Errorf("ignored = %v, want %v", ignored, want)
	}
}

// The refresh the runtime-settings lane read after its apply: the deferred code update strategy
// reads back empty, because Cloudflare never returns it. The module ignores it, so it is not drift.
func TestDropIgnored_ASettingTheModuleNeverReconcilesIsNotCompared(t *testing.T) {
	before := map[string]interface{}{"script_name": "s", "force": true,
		"code_update_strategy": map[string]interface{}{"mode": "deferred", "max_delay": 60}}
	after := map[string]interface{}{"script_name": "s", "force": nil, "code_update_strategy": nil}
	ignored := []string{"force", "code_update_strategy"}
	if !SameSetting(DropIgnored(before, ignored), DropIgnored(after, ignored)) {
		t.Error("the module's ignored settings must not read as drift")
	}
	if SameSetting(DropIgnored(map[string]interface{}{"script_name": "a"}, ignored), DropIgnored(map[string]interface{}{"script_name": "b"}, ignored)) {
		t.Error("everything else is still compared")
	}
	nested := DropIgnored(map[string]interface{}{"settings": map[string]interface{}{"ipv4_only": true, "ttl": 1}}, []string{"settings.ipv4_only"})
	if !reflect.DeepEqual(nested, map[string]interface{}{"settings": map[string]interface{}{"ttl": 1}}) {
		t.Errorf("a nested path drops only that setting, got %v", nested)
	}
	disk := DropIgnored(map[string]interface{}{"boot_disk": []interface{}{
		map[string]interface{}{"guest_os_features": []interface{}{"GVNIC"}, "auto_delete": true},
	}}, []string{"boot_disk[0].guest_os_features"})
	if !reflect.DeepEqual(disk, map[string]interface{}{"boot_disk": []interface{}{map[string]interface{}{"auto_delete": true}}}) {
		t.Errorf("an indexed path drops only that setting of that item, got %v", disk)
	}
	if DropIgnored(before, []string{"*"}) != nil {
		t.Error("ignore_changes = all leaves nothing to compare")
	}
}

func TestResourceKeyAndPulumiDropIgnored(t *testing.T) {
	for address, want := range map[string]string{
		"cloudflare_workers_deployment.main":      "cloudflare_workers_deployment.main",
		`cloudflare_workers_route.main["a.com"]`:  "cloudflare_workers_route.main",
		"module.child.cloudflare_worker.main":     "",
	} {
		if got := ResourceKey(address); got != want {
			t.Errorf("ResourceKey(%q) = %q, want %q", address, got, want)
		}
	}
	got := PulumiDropIgnored([]string{"codeUpdateStrategy", "codeUpdateStrategy.mode", "force", "versions[0].percentage", "forceful"}, []string{"force", "codeUpdateStrategy"})
	if !reflect.DeepEqual(got, []string{"versions[0].percentage", "forceful"}) {
		t.Errorf("got %v", got)
	}
}
