package resources

import (
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// The control plane reads exactly its own platform, and only reads it: one
// rule, one resource name, one verb. A wider grant (list, another name, a
// write) would let the console's reader see or change what it must not.
func TestControlPlaneInstallationReadRole(t *testing.T) {
	cfg := testControlPlaneConfig()
	cfg.OwnerRef = &metav1.OwnerReference{APIVersion: "planton.ai/v1", Kind: "PlantonPlatform", Name: cfg.CRName, UID: "uid-1"}

	role := ControlPlaneInstallationReadRole(cfg)
	if role.Name != "planton-control-plane-installation-read" || role.Namespace != cfg.Namespace {
		t.Fatalf("Role = %s/%s, want %s/planton-control-plane-installation-read", role.Namespace, role.Name, cfg.Namespace)
	}
	if len(role.Rules) != 1 {
		t.Fatalf("Role has %d rules, want exactly 1", len(role.Rules))
	}
	rule := role.Rules[0]
	if len(rule.APIGroups) != 1 || rule.APIGroups[0] != "planton.ai" ||
		len(rule.Resources) != 1 || rule.Resources[0] != "plantonplatforms" ||
		len(rule.ResourceNames) != 1 || rule.ResourceNames[0] != cfg.CRName ||
		len(rule.Verbs) != 1 || rule.Verbs[0] != "get" {
		t.Errorf("rule = %+v, want get on planton.ai/plantonplatforms named %q only", rule, cfg.CRName)
	}
	if len(role.OwnerReferences) != 1 || role.OwnerReferences[0].UID != "uid-1" {
		t.Errorf("Role must be owned by the platform so it is garbage-collected with it: %+v", role.OwnerReferences)
	}

	binding := ControlPlaneInstallationReadRoleBinding(cfg)
	if binding.RoleRef.Kind != "Role" || binding.RoleRef.Name != role.Name {
		t.Errorf("RoleRef = %+v, want Role %q", binding.RoleRef, role.Name)
	}
	if len(binding.Subjects) != 1 ||
		binding.Subjects[0].Kind != "ServiceAccount" ||
		binding.Subjects[0].Name != ControlPlaneServiceAccountName(cfg.CRName) ||
		binding.Subjects[0].Namespace != cfg.Namespace {
		t.Errorf("subjects = %+v, want only the control plane's own ServiceAccount", binding.Subjects)
	}
	if len(binding.OwnerReferences) != 1 {
		t.Errorf("RoleBinding must be owned by the platform: %+v", binding.OwnerReferences)
	}
}

// The control plane learns which resource is its own and which fields to
// hide; both ride every install.
func TestControlPlaneInstallationEnv(t *testing.T) {
	cfg := testControlPlaneConfig()
	env := envVarMap(ControlPlaneDeployment(cfg).Spec.Template.Spec.Containers[0].Env)

	if got := env["PLANTON_INSTALLATION_RESOURCE_NAME"]; got != cfg.CRName {
		t.Errorf("PLANTON_INSTALLATION_RESOURCE_NAME = %q, want %q", got, cfg.CRName)
	}
	if got := env["PLANTON_INSTALLATION_HIDDEN_FIELDS"]; got != "spec.license.key" {
		t.Errorf("PLANTON_INSTALLATION_HIDDEN_FIELDS = %q, want spec.license.key", got)
	}
}
