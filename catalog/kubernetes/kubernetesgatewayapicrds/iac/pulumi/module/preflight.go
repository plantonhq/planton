package module

import (
	"context"

	"github.com/pkg/errors"
	kubernetesprovider "github.com/plantonhq/planton/catalog/kubernetes"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/iacinput"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/kubernetes/workloadowner"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// channelSwitchRefusal is the refusal's text, the same words as the Terraform
// twin's precondition (iac/tf/preflight.tf).
const channelSwitchRefusal = "the cluster's Gateway API CRDs are on the standard channel, and upstream's safe-upgrades admission policy refuses experimental CRDs over standard ones. To switch to the experimental channel, delete its binding (kubectl delete validatingadmissionpolicybinding safe-upgrades.gateway.networking.k8s.io) and deploy again: the deploy updates the CRDs first, then puts the policy back."

var (
	crdResource           = schema.GroupVersionResource{Group: "apiextensions.k8s.io", Version: "v1", Resource: "customresourcedefinitions"}
	policyBindingResource = schema.GroupVersionResource{Group: "admissionregistration.k8s.io", Version: "v1", Resource: "validatingadmissionpolicybindings"}
)

// preflight refuses a switch from the standard to the experimental channel
// while upstream's safe-upgrades policy is bound, before anything registers
// (Terraform twin: iac/tf/preflight.tf, which carries the rationale). The
// policy, in both channels' bundles, refuses experimental CRDs over standard
// ones; once the person deletes its binding the deploy updates the CRDs and
// then puts the policy back (main.go applies it after them). Nothing is read
// during a destroy, and a fresh cluster has no CRD to read.
func preflight(providerConfig *kubernetesprovider.KubernetesProviderConfig, locals *Locals) error {
	if iacinput.IsDestroy() || !locals.IsExperimental {
		return nil
	}
	client, err := workloadowner.Client(providerConfig)
	if err != nil {
		return err
	}
	ctx := context.Background()
	crd, err := client.Resource(crdResource).Get(ctx, "gateways.gateway.networking.k8s.io", metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return errors.Wrap(err, "reading the cluster's Gateway API CRDs for the channel check")
	}
	if crd.GetAnnotations()["gateway.networking.k8s.io/channel"] != "standard" {
		return nil
	}
	_, err = client.Resource(policyBindingResource).Get(ctx, "safe-upgrades.gateway.networking.k8s.io", metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return errors.Wrap(err, "reading the safe-upgrades policy binding for the channel check")
	}
	return errors.New(channelSwitchRefusal)
}
