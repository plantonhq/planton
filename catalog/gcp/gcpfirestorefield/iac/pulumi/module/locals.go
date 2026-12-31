package module

import (
	gcpfirestorefieldv1alpha1 "github.com/plantonhq/planton/catalog/gcp/gcpfirestorefield/v1alpha1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// Locals holds resolved values used across the Pulumi module.
// A Firestore field carries no GCP labels, so there is no label merge.
type Locals struct {
	GcpFirestoreField *gcpfirestorefieldv1alpha1.GcpFirestoreField
}

func initializeLocals(_ *pulumi.Context, iacInput *gcpfirestorefieldv1alpha1.GcpFirestoreFieldIacInput) *Locals {
	return &Locals{
		GcpFirestoreField: iacInput.Target,
	}
}
