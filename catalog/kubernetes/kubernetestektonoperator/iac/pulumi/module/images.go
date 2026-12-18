package module

import (
	"strings"

	"github.com/pkg/errors"
	"gopkg.in/yaml.v3"
)

// upstreamRegistry is the one registry Tekton publishes its images to. An
// image_registry replaces exactly this part of every image below and of the
// release manifest's own images; an image on any other host is not Tekton's
// and keeps its registry.
const upstreamRegistry = "ghcr.io"

// imageTable names every image the pinned operator installs that Tekton
// publishes, by the operator variable that redirects it. The operator
// rewrites a component's image only when its IMAGE_<COMPONENT>_<key>
// variable names it, keyed by container name or `arg_<flag>`, lowercased with
// `-` as `_` (pkg/reconciler/common/transformers.go at the operator tag); its
// own TEKTON_REGISTRY_OVERRIDE is not used because it rewrites every host,
// including the shell images on cgr.dev and mcr.microsoft.com and Results'
// bundled Postgres, which a mirror of Tekton's images does not carry.
//
// The entries are read from the component manifests bundled in the operator
// image itself (/var/run/ko/<component>/<version>/ in the image at
// OperatorRelease), never from the operator repository's components.yaml:
// that file can name a component version other than the one the image
// bundles and installs. Rebuild the table on every OperatorRelease move by
// exporting the operator image and listing each bundled Deployment's
// container images and `-*-image` args for Pipelines, Triggers, Dashboard,
// Chains, Results and the pruner. The manifest's own IMAGE_PIPELINES_PROXY
// and IMAGE_JOB_PRUNER_TKN are rewritten in place and are not repeated
// here. Entries are sorted by name so both engines render one env order.
//
// PARITY: the Terraform module carries this exact text (iac/tf/images.tf,
// under a `# parity:` marker the repository's cross-engine parity guard
// checks), so the two engines can never mirror different image sets.
const imageTable = `operatorRelease: v0.81.5
images:
  - name: IMAGE_CHAINS_TEKTON_CHAINS_CONTROLLER
    image: ghcr.io/tektoncd/chains/github.com/tektoncd/chains/cmd/controller:v0.29.10@sha256:ba8a1fef93d5e2032c002ab6922c0cbba828507c78d4da7209afc901f65dff2f
  - name: IMAGE_DASHBOARD_TEKTON_DASHBOARD
    image: ghcr.io/tektoncd/dashboard/dashboard-9623576a202fe86c8b7d1bc489905f86:v0.71.0@sha256:e8d29a97f0e0d0bc525692ab0a872f0c04cd8065806ae05c62757c441f4fcb82
  - name: IMAGE_PIPELINES_ARG__ENTRYPOINT_IMAGE
    image: ghcr.io/tektoncd/pipeline/entrypoint-bff0a22da108bc2f16c818c97641a296:v1.15.6@sha256:ae71a7f75a7f002b6bc961bb23657070e66af376337d9e4dded604df503aeeeb
  - name: IMAGE_PIPELINES_ARG__NOP_IMAGE
    image: ghcr.io/tektoncd/pipeline/nop-8eac7c133edad5df719dc37b36b62482:v1.15.6@sha256:cc201ad0d0fd24372e76d6fb377f6239fc0e5ab81fd8b4128da45303cd269561
  - name: IMAGE_PIPELINES_ARG__SIDECARLOGRESULTS_IMAGE
    image: ghcr.io/tektoncd/pipeline/sidecarlogresults-7501c6a20d741631510a448b48ab098f:v1.15.6@sha256:e7ffe819fc9a7d9fc1d6d4dc3463f7b78fb3e2126b465a2ffcd25555455b9218
  - name: IMAGE_PIPELINES_ARG__WORKINGDIRINIT_IMAGE
    image: ghcr.io/tektoncd/pipeline/workingdirinit-0c558922ec6a1b739e550e349f2d5fc1:v1.15.6@sha256:28b8480441e7a3cf6f67407e335916af247d98ffffb5be5071a96bc6c8631150
  - name: IMAGE_PIPELINES_CONTROLLER
    image: ghcr.io/tektoncd/pipeline/resolvers-ff86b24f130c42b88983d3c13993056d:v1.15.6@sha256:c44adce4d966c5a9819402ebcc0ce98856ffd00dea43ac40cc3fd80148f027c6
  - name: IMAGE_PIPELINES_TEKTON_EVENTS_CONTROLLER
    image: ghcr.io/tektoncd/pipeline/events-a9042f7efb0cbade2a868a1ee5ddd52c:v1.15.6@sha256:d1c9dc69e92ff4ae49b7539e61cd010071656eef2ab9b3521884b37968aad81a
  - name: IMAGE_PIPELINES_TEKTON_PIPELINES_CONTROLLER
    image: ghcr.io/tektoncd/pipeline/controller-10a3e32792f33651396d02b6855a6e36:v1.15.6@sha256:25cb9f2227edbf6be9915869a8d981660d08a6edba517a37118579a0b9cfe0a6
  - name: IMAGE_PIPELINES_WEBHOOK
    image: ghcr.io/tektoncd/pipeline/webhook-d4749e605405422fd87700164e31b2d1:v1.15.6@sha256:100d75feaa81913f72d3823cb6249572407b55f6ef4ba46d2c600dec299e77a2
  - name: IMAGE_PRUNER_CONTROLLER
    image: ghcr.io/tektoncd/pruner/controller-fb9e5cbe6aa14ed1aa64e966d9e4d295:v0.4.4@sha256:56640a0eee626f6f2f63a87886761787ea8272db256e7df574c71482bffc1354
  - name: IMAGE_PRUNER_WEBHOOK
    image: ghcr.io/tektoncd/pruner/webhook-19748cdf3f89caca6b5e27d42f93fa7f:v0.4.4@sha256:e4651d2cc0ff5473410932043d492bc668d65928829dc21ffeec27800cf7a43e
  - name: IMAGE_RESULTS_API
    image: ghcr.io/tektoncd/results/api-b1b7ffa9ba32f7c3020c3b68830b30a8:v0.20.0@sha256:b0d55e887a79d195d9964f42c3a1dc7967fb08f5307c350ab51905f9897a34ff
  - name: IMAGE_RESULTS_RETENTION_POLICY_AGENT
    image: ghcr.io/tektoncd/results/retention-policy-agent-07427b345034d96a9a27896ebb138518:v0.20.0@sha256:59a1fdde49bdbc6a26e5f3e630cbb86641a1848dd25ed587678c519aa6ea0c0f
  - name: IMAGE_RESULTS_WATCHER
    image: ghcr.io/tektoncd/results/watcher-83f971ea227fb24157c0c699b824a628:v0.20.0@sha256:a5fb2d24d5c455c62fda7ce80c36b39af1e50d482a4bfdd289f436287f3c21c9
  - name: IMAGE_TRIGGERS_ARG__EL_IMAGE
    image: ghcr.io/tektoncd/triggers/eventlistenersink-7ad1faa98cddbcb0c24990303b220bb8:v0.37.3@sha256:42ae10a226b05e7baaa7969bfb81e636bc0749177713efb178e61f91cc3f7442
  - name: IMAGE_TRIGGERS_TEKTON_TRIGGERS_CONTROLLER
    image: ghcr.io/tektoncd/triggers/controller-f656ca31de179ab913fa76abc255c315:v0.37.3@sha256:32ea1c4cda1374df997301e6b71acafad9e31db76026bc0b430c9a8ada98a8ba
  - name: IMAGE_TRIGGERS_TEKTON_TRIGGERS_CORE_INTERCEPTORS
    image: ghcr.io/tektoncd/triggers/interceptors-3176d6a3f314c3655b30bfd36e421dd5:v0.37.3@sha256:d6ae25666afc1df491c7d55995427b00def5777ad9a99e6a0b1a226d96c329d7
  - name: IMAGE_TRIGGERS_WEBHOOK
    image: ghcr.io/tektoncd/triggers/webhook-dd1edc925ee1772a9f76e2c1bc291ef6:v0.37.3@sha256:1d11bb20fda34b19816eb4c49961baa0c48479cac7289b227ee3f5e07bd8cf17
`

// tektonImages is imageTable parsed.
type tektonImages struct {
	OperatorRelease string        `yaml:"operatorRelease"`
	Images          []tektonImage `yaml:"images"`
}

// tektonImage is one operator variable and the upstream image it names.
type tektonImage struct {
	Name  string `yaml:"name"`
	Image string `yaml:"image"`
}

// loadImageTable parses imageTable and refuses a table built for another
// operator release: handing a new operator last release's component images
// would run a version split the operator never tested, silently.
func loadImageTable() (*tektonImages, error) {
	table := &tektonImages{}
	if err := yaml.Unmarshal([]byte(imageTable), table); err != nil {
		return nil, errors.Wrap(err, "reading the Tekton image table")
	}
	if table.OperatorRelease != vars.OperatorRelease {
		return nil, errors.Errorf(
			"image_registry cannot be honored: the module's Tekton image table was read from operator %s, but the module installs operator %s. "+
				"Rebuild the table from the component manifests bundled in the %s operator image (see images.go), or leave image_registry empty to pull from ghcr.io",
			table.OperatorRelease, vars.OperatorRelease, vars.OperatorRelease)
	}
	return table, nil
}

// mirroredImage moves an image Tekton publishes to registry at the same path,
// tag and digest; an empty registry, or an image on another host, is
// returned unchanged. The digest pin travels with the path, so a mirror can
// serve only the bytes the release names.
func mirroredImage(image string, registry string) string {
	if registry == "" || !strings.HasPrefix(image, upstreamRegistry+"/") {
		return image
	}
	return registry + strings.TrimPrefix(image, upstreamRegistry)
}
