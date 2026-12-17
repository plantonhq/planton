package module

var vars = struct {
	// DefaultChartRepository is the OCI registry path holding the
	// planton-runner chart when spec.chart_repository is unset; mirrors the
	// proto field's default. Pulumi's helm.v3.Release does not resolve
	// oci:// through RepositoryOpts the way the Terraform provider does — the chart
	// reference must be the JOINED "<repo>/<chart>" string (see main.go).
	DefaultChartRepository string

	// HelmChartName is Planton's runner chart.
	HelmChartName string

	// DefaultChartVersion is the chart this catalog release was validated
	// against — the version installed when spec.chart_version is unset.
	// Bump it together with a re-validation of the values contract below
	// (enrollment block, resources, build block). 0.14.0 hands the runner
	// build.largestSize as BUILD_LARGEST_SIZE, the largest build size its
	// cluster's machines hold. 0.13.0 hands the runner
	// build.allowPrivilegedSteps as BUILD_ALLOW_PRIVILEGED_STEPS, which lets
	// build steps run privileged. 0.12.0 gives a stopping
	// runner runner.stopGraceSeconds (an hour by default) to finish its
	// running infra jobs, as the pod's termination grace and STOP_GRACE
	// alike. 0.11.0 requests the
	// runner's memory alike with its 2Gi limit, which the runner admits IaC
	// operations against (iac.maxConcurrency is the most at once). 0.10.0
	// raises the default memory limit to 2Gi. 0.9.0 hands the runner
	// build.scheduling, the nodes every build pod may use, as
	// BUILD_NODE_SELECTOR and BUILD_TOLERATIONS. 0.8.0 grants the build
	// Role what the runner's build path uses: watch on PipelineRuns and
	// TaskRuns (the run watcher), patch on PipelineRuns (a cancel stops the
	// run's pods), and create/update/patch on ConfigMaps (Kubernetes refuses
	// the runner a grant to a build of any verb it does not hold itself, so
	// without them every in-cluster build fails at provisioning). Since
	// 0.5.0 the pod is probed over gRPC on the runner's port, the contract
	// every execution mode serves; 0.4.0 probed the tunnel agent's HTTP port
	// and restarted a runner enrolled with a tunnel-less instance every
	// liveness window.
	DefaultChartVersion string

	// MinChartVersion is the enrollment-contract floor: charts below
	// 0.4.0 predate token enrollment and silently IGNORE the enrollment
	// values — the runner would deploy with no way to join. Refused
	// loudly in both engines instead.
	MinChartVersion string

	// TokenSecretSuffix names the module-created Secret (`<name>-token`)
	// the chart reads the runner token from (its existingSecret form) —
	// the token never rides rendered chart values.
	TokenSecretSuffix string

	// TokenSecretKey is the key inside the Secret. Matches the chart's
	// own default so the values only need the Secret NAME.
	TokenSecretKey string
}{
	DefaultChartRepository: "oci://ghcr.io/plantonhq/charts",
	HelmChartName:          "planton-runner",
	DefaultChartVersion:    "0.14.0",
	MinChartVersion:        "0.4.0",
	TokenSecretSuffix:      "-token",
	TokenSecretKey:         "token",
}
