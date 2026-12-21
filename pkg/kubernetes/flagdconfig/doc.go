// Package flagdconfig renders what a KubernetesFlagd spec means to flagd
// itself: the `flagd start` arguments, the SourceConfig array flagd reads
// from FLAGD_SOURCES, the volumes its sources and certificates mount from,
// and the names and defaults both engines share. It imports no IaC engine:
// the workload renderer (pkg/kubernetes/workload) builds flagd's Deployment
// from it, and the Pulumi module builds the sources Secret, the
// ServiceAccount and the FeatureFlag reader grants from it, so the pod and
// the objects beside it never disagree.
package flagdconfig
