package externalsecretsstore

import (
	kubernetesprovider "github.com/plantonhq/planton/catalog/kubernetes"
)

// StoreRef renders a KubernetesExternalSecretStoreRef into the ExternalSecret
// CRD's secretStoreRef. The arm is the grain: a cluster store renders its kind,
// a namespaced store renders only its name (SecretStore is the CRD's default).
// Every module that asks the operator to sync a secret renders the store
// through here, so a store reads the same in a KubernetesExternalSecret and in
// a workload whose secrets arrive through external-secrets.
func StoreRef(ref *kubernetesprovider.KubernetesExternalSecretStoreRef) map[string]interface{} {
	rendered := map[string]interface{}{}
	switch store := ref.GetStoreType().(type) {
	case *kubernetesprovider.KubernetesExternalSecretStoreRef_ClusterSecretStore:
		rendered["name"] = store.ClusterSecretStore.GetName().GetValue()
		rendered["kind"] = "ClusterSecretStore"
	case *kubernetesprovider.KubernetesExternalSecretStoreRef_SecretStore:
		rendered["name"] = store.SecretStore.GetName().GetValue()
	}
	return rendered
}
