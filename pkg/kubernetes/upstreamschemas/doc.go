// Package upstreamschemas is the one committed store of the upstream
// definitions Kubernetes catalog kinds are measured against: the
// CustomResourceDefinitions a kind's custom resources must validate against,
// the values (and values schema) of the Helm charts a kind installs, and the
// OpenAPI Kubernetes publishes for its own core/v1 types, which the catalog's
// shared types are measured against.
//
// Two consumers read the same files, so a definition is pinned once:
//
//   - pkg/providerparity accounts every Kubernetes kind's spec against the
//     definition its module installs, leaf by leaf, in both directions, with
//     every divergence recorded in the kind's iac/provider-parity.yaml.
//   - pkg/kubernetes/manifestprojection holds each projection kind (registry
//     kubernetes_manifest_projection) to its CustomResourceDefinition type for
//     type, and validates the kind's rendered examples against it.
//
// Every file is upstream's own document as fetched, before Planton stamps
// anything, under a short comment header. The header's machine-read lines
// carry the document's identity; the rest of the header says, for a person,
// where the document came from and how to replace it:
//
//	# upstream: chart:https://percona.github.io/percona-helm-charts/psmdb-operator@1.22.0
//	# document: values
//
// A blank line ends the header, so a document that opens with upstream's own
// comments (many values.yaml files do) keeps them.
//
// Identity lives in that content, never in the file name: file names are for
// people and diffs. The pin grammar is in pin.go.
//
// Files are read from the repository tree, never go:embed-ded: they are
// repository-audit data, and the parity check is linked into the customer
// CLI, which must not carry megabytes of definitions only repository gates
// read (the same rule pkg/providerparity's Terraform schema artifacts follow).
//
// The distiller (pkg/providerparity/kubernetesdistiller, run as
// `make generate-kubernetes-schemas`) writes every chart and bundle document
// from the pins the catalog's modules install, and Kubernetes' own API at the
// release catalog/kubernetes/shared-types-parity.yaml names. A served definition (one a
// platform serves and publishes nowhere, such as GKE's ComputeClass) is
// captured from a live cluster by hand, by the command its header records.
package upstreamschemas
