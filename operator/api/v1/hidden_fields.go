package v1

// HiddenFields are the declaration's paths that hold a credential inline,
// dotted from the resource's root (spec.license.key). They are the only
// values of a PlantonPlatform its own console never shows.
//
// The law behind the list: a PlantonPlatform carries credentials by
// reference -- the name of a Secret and the key inside it -- so the
// declaration itself can live in a Git repository every engineer reads, and
// the control plane can show it to every member of the installation's
// organizations (Settings -> Installation, `planton instance describe`). A
// field that must hold a credential inline is the exception, and it is made
// three ways at once, in one operator release:
//
//  1. its type carries `+kubebuilder:validation:Format=password`, so the
//     generated definition marks it for every schema-aware tool;
//  2. its path is listed here;
//  3. the operator hands this list to the control plane
//     (PLANTON_INSTALLATION_HIDDEN_FIELDS), which replaces each value with
//     "<hidden>" before the declaration leaves it, and shows no declaration
//     at all when the list is absent.
//
// Two tests hold the three together: the list equals the password-marked
// paths of the generated definition, and no credential-shaped field exists
// that is neither marked here nor shaped as a reference.
var HiddenFields = []string{
	"spec.license.key",
}
