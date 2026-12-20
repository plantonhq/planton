package resources

import (
	"fmt"
	"strings"

	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/plantonhq/planton/operator/api/v1"
)

// The installation's own record, as its console shows it. The control plane
// answers "what is this installation?" (Settings -> Installation, `planton
// instance describe`) by reading its own PlantonPlatform live: the release
// and the operator, every component's state, and the declaration as applied.
// It needs exactly three facts from the operator, all here:
//
//   - a read grant on that ONE resource (a namespaced Role scoped by
//     resourceNames -- never a list, never another platform, never a write);
//   - the resource's name (the namespace is the pod's own, read from its
//     ServiceAccount mount);
//   - which of the declaration's fields hold a credential inline
//     (v1.HiddenFields), so the control plane hides them before the
//     declaration leaves it. The operator owns the types, so it owns the list;
//     a control plane given no list shows no declaration.
//
// Both variables are static per platform and per operator build, so neither
// ever rolls the pod.

// ControlPlaneInstallationReadRoleName returns the read grant's name:
// "{crName}-control-plane-installation-read".
func ControlPlaneInstallationReadRoleName(crName string) string {
	return fmt.Sprintf("%s-control-plane-installation-read", crName)
}

// ControlPlaneInstallationReadRole grants `get` on exactly this platform's
// own PlantonPlatform. Namespaced, owned by the platform, and garbage
// collected with it. Applied on every install, whatever is turned on: the
// console's Installation page is there for every self-hosted platform. The
// operator may grant it because it holds the same verb on the kind itself.
func ControlPlaneInstallationReadRole(cfg ControlPlaneConfig) *rbacv1.Role {
	role := &rbacv1.Role{
		TypeMeta: metav1.TypeMeta{APIVersion: "rbac.authorization.k8s.io/v1", Kind: "Role"},
		ObjectMeta: metav1.ObjectMeta{
			Name:      ControlPlaneInstallationReadRoleName(cfg.CRName),
			Namespace: cfg.Namespace,
			Labels:    controlPlaneComponentLabels(cfg.CRName),
		},
		Rules: []rbacv1.PolicyRule{{
			APIGroups:     []string{v1.GroupVersion.Group},
			Resources:     []string{"plantonplatforms"},
			ResourceNames: []string{cfg.CRName},
			Verbs:         []string{"get"},
		}},
	}
	if cfg.OwnerRef != nil {
		role.OwnerReferences = []metav1.OwnerReference{*cfg.OwnerRef}
	}
	return role
}

// ControlPlaneInstallationReadRoleBinding binds the read grant to the control
// plane's dedicated ServiceAccount -- never a namespace default, so no
// co-located workload inherits it.
func ControlPlaneInstallationReadRoleBinding(cfg ControlPlaneConfig) *rbacv1.RoleBinding {
	binding := &rbacv1.RoleBinding{
		TypeMeta: metav1.TypeMeta{APIVersion: "rbac.authorization.k8s.io/v1", Kind: "RoleBinding"},
		ObjectMeta: metav1.ObjectMeta{
			Name:      ControlPlaneInstallationReadRoleName(cfg.CRName),
			Namespace: cfg.Namespace,
			Labels:    controlPlaneComponentLabels(cfg.CRName),
		},
		RoleRef: rbacv1.RoleRef{
			APIGroup: "rbac.authorization.k8s.io",
			Kind:     "Role",
			Name:     ControlPlaneInstallationReadRoleName(cfg.CRName),
		},
		Subjects: []rbacv1.Subject{{
			Kind:      "ServiceAccount",
			Name:      ControlPlaneServiceAccountName(cfg.CRName),
			Namespace: cfg.Namespace,
		}},
	}
	if cfg.OwnerRef != nil {
		binding.OwnerReferences = []metav1.OwnerReference{*cfg.OwnerRef}
	}
	return binding
}

// installationEnvVars name the platform's own resource and the declaration's
// inline-credential paths. The paths are comma-separated, the form Spring's
// relaxed binding splits back into a list.
func installationEnvVars(crName string) []corev1.EnvVar {
	return []corev1.EnvVar{
		{Name: "PLANTON_INSTALLATION_RESOURCE_NAME", Value: crName},
		{Name: "PLANTON_INSTALLATION_HIDDEN_FIELDS", Value: strings.Join(v1.HiddenFields, ",")},
	}
}
