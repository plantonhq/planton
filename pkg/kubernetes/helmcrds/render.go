package helmcrds

import (
	"strings"

	"github.com/pkg/errors"
	"helm.sh/helm/v3/pkg/action"
	"helm.sh/helm/v3/pkg/chart"
	"helm.sh/helm/v3/pkg/chart/loader"
	"helm.sh/helm/v3/pkg/chartutil"
	"helm.sh/helm/v3/pkg/cli"
	"helm.sh/helm/v3/pkg/registry"
)

// renderResult is one client-side render: every document Helm produced, and
// the names of the CRDs that came from the chart's crds/ directory rather than
// its templates. Helm exposes the two surfaces differently at install time
// (skip_crds governs only the directory), so ownership depends on knowing
// which is which.
type renderResult struct {
	documents      []string
	directoryNames map[string]bool
}

// render templates the pinned chart client-side with CRDs included and
// returns every rendered document: the templated body AND the chart's crds/
// directory (a kind may ship its CRDs on either surface). Nothing touches a
// cluster; the render only needs the chart repository, which the release
// install needs anyway. The chart is fetched as loadChart says.
func render(src Source, releaseName, namespace string) (renderResult, error) {
	install, err := newInstall(src)
	if err != nil {
		return renderResult{}, err
	}
	install.DryRun = true
	install.ClientOnly = true
	install.IncludeCRDs = true
	install.ReleaseName = releaseName
	install.Namespace = namespace
	if len(src.APIVersions) > 0 {
		install.APIVersions = chartutil.VersionSet(src.APIVersions)
	}
	if src.KubeVersion != "" {
		kubeVersion, err := chartutil.ParseKubeVersion(src.KubeVersion)
		if err != nil {
			return renderResult{}, errors.Wrapf(err, "invalid KubeVersion %q", src.KubeVersion)
		}
		install.KubeVersion = kubeVersion
	}

	chrt, err := loadChart(install, src)
	if err != nil {
		return renderResult{}, err
	}

	values, err := mergeValueDocuments(append(append([]string{}, src.Values...), src.CRDOverride))
	if err != nil {
		return renderResult{}, renderFailure(src, err)
	}

	release, err := install.Run(chrt, values)
	if err != nil {
		return renderResult{}, renderFailure(src, err)
	}

	// With IncludeCRDs the SDK prepends the chart's crds/ directory to the
	// rendered manifest (verified against v3.20.2 with a crds/-directory
	// chart), so one manifest carries both surfaces; templated CRDs are in
	// it by construction. The directory's own object list (subcharts
	// included) says which names came from that surface.
	directoryNames := map[string]bool{}
	for _, object := range chrt.CRDObjects() {
		for _, doc := range splitDocuments(string(object.File.Data)) {
			if name := crdName(doc); name != "" {
				directoryNames[name] = true
			}
		}
	}
	return renderResult{documents: splitDocuments(release.Manifest), directoryNames: directoryNames}, nil
}

// newInstall is the Helm client every chart fetch goes through, carrying the
// source's version and credentials: the same SDK path the release install
// takes, so a chart that cannot be fetched here cannot be installed either.
func newInstall(src Source) (*action.Install, error) {
	cfg := new(action.Configuration)
	registryClient, err := registry.NewClient()
	if err != nil {
		return nil, errors.Wrap(err, "failed to create the Helm registry client")
	}
	cfg.RegistryClient = registryClient
	install := action.NewInstall(cfg)
	install.ChartPathOptions.Version = src.Version
	install.ChartPathOptions.Username = src.Username
	install.ChartPathOptions.Password = src.Password
	return install, nil
}

// loadChart locates the source's chart at its version (downloading it into
// the process's Helm cache) and loads it.
//
// The Helm environment (repository config and cache) is deliberately the
// process's own, not an isolated one: the release install runs in the same
// environment, so a stale local repository entry must fail here exactly as it
// would fail the install, and the Failure text carries the remedy.
func loadChart(install *action.Install, src Source) (*chart.Chart, error) {
	// OCI charts are addressed by a single reference; HTTP charts by
	// repository URL plus name. Helm's own CLI makes the same split.
	chartRef := src.Chart
	if strings.HasPrefix(src.Repository, "oci://") {
		chartRef = strings.TrimSuffix(src.Repository, "/") + "/" + src.Chart
	} else {
		install.ChartPathOptions.RepoURL = src.Repository
	}
	chartPath, err := install.ChartPathOptions.LocateChart(chartRef, cli.New())
	if err != nil {
		return nil, classifyLocateError(src, err)
	}
	chrt, err := loader.Load(chartPath)
	if err != nil {
		return nil, renderFailure(src, err)
	}
	return chrt, nil
}

// mergeValueDocuments applies helm -f semantics: later documents override
// earlier ones, maps merge recursively, everything else replaces. Empty
// documents are skipped.
func mergeValueDocuments(documents []string) (map[string]interface{}, error) {
	merged := map[string]interface{}{}
	for _, doc := range documents {
		if strings.TrimSpace(doc) == "" {
			continue
		}
		values, err := chartutil.ReadValues([]byte(doc))
		if err != nil {
			return nil, errors.Wrap(err, "values document is not valid YAML")
		}
		merged = mergeMaps(merged, values.AsMap())
	}
	return merged, nil
}

func mergeMaps(base, overlay map[string]interface{}) map[string]interface{} {
	out := make(map[string]interface{}, len(base))
	for k, v := range base {
		out[k] = v
	}
	for k, v := range overlay {
		if overlayMap, ok := v.(map[string]interface{}); ok {
			if baseMap, ok := out[k].(map[string]interface{}); ok {
				out[k] = mergeMaps(baseMap, overlayMap)
				continue
			}
		}
		out[k] = v
	}
	return out
}
