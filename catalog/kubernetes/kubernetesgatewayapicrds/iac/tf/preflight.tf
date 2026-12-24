# The channel-switch refusal, as a precondition on a terraform_data holder
# that the bundle depends on (the preflight pattern of
# kubernetesagentsubstrate/iac/tf/preflight.tf). Every value it reads is known
# at plan time, so a failing condition stops the plan before anything is
# written, and conditions are not evaluated on destroy.
#
# Upstream's safe-upgrades ValidatingAdmissionPolicy, in both channels'
# bundles, refuses experimental CRDs over standard ones. So a switch from
# standard to experimental is refused here, in upstream's own words, while
# its binding exists; once the person deletes the binding, the deploy
# updates the CRDs first and puts the policy back after them (main.tf). On a
# fresh install the CRD isn't there and the read returns an empty list.
# Twin: preflight.go. The words are the same.
#
# NO depends_on ON THE DATA SOURCES: a data source that depends on a resource
# is read at apply time, and the refusal must fire at plan time.

data "kubernetes_resources" "gateways_crd" {
  api_version    = "apiextensions.k8s.io/v1"
  kind           = "CustomResourceDefinition"
  field_selector = "metadata.name=gateways.gateway.networking.k8s.io"
}

data "kubernetes_resources" "safe_upgrades_binding" {
  api_version    = "admissionregistration.k8s.io/v1"
  kind           = "ValidatingAdmissionPolicyBinding"
  field_selector = "metadata.name=safe-upgrades.gateway.networking.k8s.io"
}

locals {
  live_channel = try(data.kubernetes_resources.gateways_crd.objects[0].metadata.annotations["gateway.networking.k8s.io/channel"], "")

  safe_upgrades_bound = length(data.kubernetes_resources.safe_upgrades_binding.objects) > 0

  channel_switch_refused = local.live_channel == "standard" && local.is_experimental && local.safe_upgrades_bound
}

resource "terraform_data" "preflight" {
  lifecycle {
    precondition {
      condition     = !local.channel_switch_refused
      error_message = "the cluster's Gateway API CRDs are on the standard channel, and upstream's safe-upgrades admission policy refuses experimental CRDs over standard ones. To switch to the experimental channel, delete its binding (kubectl delete validatingadmissionpolicybinding safe-upgrades.gateway.networking.k8s.io) and deploy again: the deploy updates the CRDs first, then puts the policy back."
    }
  }
}
