package module

import (
	"encoding/base64"
	"fmt"
	"sort"
	"strings"

	"github.com/pkg/errors"
	cloudflareworkerv1alpha1 "github.com/plantonhq/planton/catalog/cloudflare/cloudflareworker/v1alpha1"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk"
	cfworker "github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/worker"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/workerscrontrigger"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/workerscustomdomain"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/workersdeployment"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/workersroute"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/workerversion"
	"github.com/plantonhq/planton/pkg/iac/stagedassets/stagedpath"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/s3"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// defaultCompatibilityDate is the spec's recommended compatibility_date
// (spec.proto); the tofu module's locals carry the same date.
const defaultCompatibilityDate = "2025-01-15"

// defaultMainModuleContentType is the main module's content type when
// spec.content_type is empty: an ES module. Mirrors the tofu module.
const defaultMainModuleContentType = "application/javascript+module"

// defaultDeploymentStrategy is Cloudflare's only deployment strategy.
const defaultDeploymentStrategy = "percentage"

// worker provisions the Worker, the version of its code, the deployment that
// serves it, and its routing and schedules.
func worker(
	ctx *pulumi.Context,
	locals *Locals,
	cloudflareProvider *cloudflaresdk.Provider,
	r2Provider *aws.Provider,
) error {
	spec := locals.CloudflareWorker.Spec

	adoption, err := adoptExistingWorker(ctx, spec, cloudflareProvider)
	if err != nil {
		return err
	}
	// force is fixed when the Worker is created: Cloudflare never stores it,
	// and the provider cannot apply a change to it alone (a force-only update
	// fails on updated_on, cloudflare 5.30.0). Mirrors the tofu module's
	// ignore_changes.
	createdWorker, err := cfworker.NewWorker(ctx, "worker", workerArgs(spec), pulumi.Provider(cloudflareProvider),
		pulumi.Import(adoption), pulumi.IgnoreChanges([]string{"force"}))
	if err != nil {
		return errors.Wrap(err, "failed to create worker")
	}

	// The version: an immutable snapshot of the code, bindings and runtime
	// settings. Any change to them replaces it, which uploads a new version;
	// the provider never deletes a version, so the old one stays at Cloudflare
	// for a rollback. Deploy is never set: it would deploy every upload at
	// 100%, and the deployment below decides what serves.
	createdVersion, err := workerversion.NewWorkerVersion(ctx, "worker-version",
		versionArgs(ctx, spec, createdWorker.ID().ToStringOutput(), r2Provider), pulumi.Provider(cloudflareProvider))
	if err != nil {
		return errors.Wrap(err, "failed to upload worker version")
	}

	// The deployment: which versions serve and their shares. Every argument
	// replaces it, so a new deployment is created exactly when the declared
	// deployment or the uploaded version changes; an update that changes
	// neither makes no call, and a split made in the dashboard or with
	// wrangler stays. force is never read back and applies to the deployment
	// an update creates, so on its own it changes nothing (as after an
	// import). Mirrors the tofu module's ignore_changes.
	createdDeployment, err := workersdeployment.NewWorkersDeployment(ctx, "workers-deployment",
		deploymentArgs(spec, createdWorker.Name, createdVersion.ID().ToStringOutput()),
		pulumi.Provider(cloudflareProvider), pulumi.IgnoreChanges([]string{"force", "codeUpdateStrategy"}))
	if err != nil {
		return errors.Wrap(err, "failed to create workers deployment")
	}
	afterDeployment := pulumi.DependsOn([]pulumi.Resource{createdDeployment})

	// The workers.dev address, read from the Worker's own record ("" when off).
	workersDevUrl := pulumi.String("").ToStringOutput()
	if wd := spec.WorkersDev; wd != nil && wd.Enabled {
		workersDevUrl = createdWorker.Subdomain.Url().ApplyT(func(url *string) string {
			if url == nil {
				return ""
			}
			return normalizeWorkersDevURL(*url)
		}).(pulumi.StringOutput)
	}

	// Managed custom domains, each created after the deployment so none points
	// at a Worker with nothing deployed. environment is deprecated on the
	// provider and is omitted — Cloudflare defaults the hostname to production.
	customDomainHostnames := make(pulumi.StringArray, 0, len(spec.CustomDomains))
	customDomainIds := pulumi.StringMap{}
	for i, cd := range spec.CustomDomains {
		cdArgs := &workerscustomdomain.WorkersCustomDomainArgs{
			AccountId: pulumi.String(spec.AccountId),
			Hostname:  pulumi.String(cd.Hostname),
			Service:   createdWorker.Name,
		}
		// Zone is optional — Cloudflare infers it from the hostname when omitted.
		if v := fkValue(cd.ZoneId); v != "" {
			cdArgs.ZoneId = pulumi.String(v)
		}
		// Unset toggles keep Cloudflare's defaults (hostname routed, previews
		// off); a set one is sent as written, and a change replaces the domain.
		if cd.Enabled != nil {
			cdArgs.Enabled = pulumi.Bool(cd.GetEnabled())
		}
		if cd.PreviewsEnabled != nil {
			cdArgs.PreviewsEnabled = pulumi.Bool(cd.GetPreviewsEnabled())
		}
		created, err := workerscustomdomain.NewWorkersCustomDomain(ctx, fmt.Sprintf("custom-domain-%d", i), cdArgs,
			pulumi.Provider(cloudflareProvider), afterDeployment)
		if err != nil {
			return errors.Wrap(err, "failed to create workers custom domain")
		}
		customDomainHostnames = append(customDomainHostnames, pulumi.String(cd.Hostname))
		customDomainIds[cd.Hostname] = created.ID()
	}

	// Pattern-based routes, keyed by list index so import can reassemble
	// {zone_id}/{route_id} from the two maps.
	routePatterns := make(pulumi.StringArray, 0, len(spec.Routes))
	routeIds := pulumi.StringMap{}
	routeZoneIds := pulumi.StringMap{}
	for i, r := range spec.Routes {
		zoneId := fkValue(r.ZoneId)
		created, err := workersroute.NewWorkersRoute(ctx, fmt.Sprintf("workers-route-%d", i), &workersroute.WorkersRouteArgs{
			ZoneId:  pulumi.String(zoneId),
			Pattern: pulumi.String(r.Pattern),
			Script:  createdWorker.Name,
		}, pulumi.Provider(cloudflareProvider), afterDeployment)
		if err != nil {
			return errors.Wrap(err, "failed to create workers route")
		}
		key := fmt.Sprintf("%d", i)
		routePatterns = append(routePatterns, pulumi.String(r.Pattern))
		routeIds[key] = created.ID()
		routeZoneIds[key] = pulumi.String(zoneId)
	}

	// Cron-triggered invocations.
	if len(spec.Schedules) > 0 {
		var schedules workerscrontrigger.WorkersCronTriggerScheduleArray
		for _, s := range spec.Schedules {
			schedules = append(schedules, workerscrontrigger.WorkersCronTriggerScheduleArgs{Cron: pulumi.String(s)})
		}
		if _, err := workerscrontrigger.NewWorkersCronTrigger(ctx, "cron-trigger", &workerscrontrigger.WorkersCronTriggerArgs{
			AccountId:  pulumi.String(spec.AccountId),
			ScriptName: createdWorker.Name,
			Schedules:  schedules,
		}, pulumi.Provider(cloudflareProvider), afterDeployment); err != nil {
			return errors.Wrap(err, "failed to create workers cron trigger")
		}
	}

	ctx.Export(OpScriptName, createdWorker.Name)
	ctx.Export(OpScriptId, createdWorker.Name)
	ctx.Export(OpAccountId, createdWorker.AccountId)
	ctx.Export(OpWorkerId, createdWorker.ID())
	ctx.Export(OpVersionId, createdVersion.ID())
	ctx.Export(OpVersionNumber, createdVersion.Number)
	ctx.Export(OpDeploymentId, createdDeployment.ID())
	ctx.Export(OpDeploymentVersions, createdDeployment.Versions.ApplyT(func(versions []workersdeployment.WorkersDeploymentVersion) []map[string]interface{} {
		out := make([]map[string]interface{}, 0, len(versions))
		for _, v := range versions {
			out = append(out, map[string]interface{}{"version_id": v.VersionId, "percentage": v.Percentage})
		}
		return out
	}))
	ctx.Export(OpCustomDomainHostnames, customDomainHostnames)
	ctx.Export(OpRoutePatterns, routePatterns)
	ctx.Export(OpCustomDomainIds, customDomainIds)
	ctx.Export(OpRouteIds, routeIds)
	ctx.Export(OpRouteZoneIds, routeZoneIds)
	ctx.Export(OpWorkersDevUrl, workersDevUrl)

	return nil
}

// adoptExistingWorker finds a Worker already named spec.worker_name in the
// account (uploaded with wrangler, in the dashboard, or by another tool) and
// returns the import id the Worker resource adopts it by,
// <account_id>/<worker_id>, or "" when there is none. A Worker is named
// uniquely in its account, so without this the update would fail to create a
// second one. Cloudflare lists up to 1000 Workers per read.
//
// The id is kept in a stash: the value stored on the stack's first update is
// the one every later update reads. A Worker this program created therefore
// stashes "" and is never imported, and an adoption whose update failed later
// on keeps its import id, which Pulumi recognises as already imported. Mirrors
// the tofu module's import block, which OpenTofu skips once the Worker is in
// the state.
func adoptExistingWorker(ctx *pulumi.Context, spec *cloudflareworkerv1alpha1.CloudflareWorkerSpec,
	cloudflareProvider *cloudflaresdk.Provider) (pulumi.IDOutput, error) {
	workers, err := cfworker.LookupWorkers(ctx, &cfworker.LookupWorkersArgs{AccountId: pulumi.StringRef(spec.AccountId)},
		pulumi.Provider(cloudflareProvider))
	if err != nil {
		return pulumi.IDOutput{}, errors.Wrap(err, "failed to list the account's Workers")
	}
	importID := ""
	for _, w := range workers.Results {
		if w.Name == spec.WorkerName {
			importID = spec.AccountId + "/" + w.Id
			break
		}
	}
	// Later updates find the Worker this stack now holds; the stash ignores
	// that answer, so an unchanged Worker previews no change.
	stash, err := pulumi.NewStash(ctx, "worker-adoption", &pulumi.StashArgs{Input: pulumi.String(importID)},
		pulumi.IgnoreChanges([]string{"input"}))
	if err != nil {
		return pulumi.IDOutput{}, errors.Wrap(err, "failed to record the Worker's adoption")
	}
	return stash.Output.ApplyT(func(v interface{}) pulumi.ID {
		id, _ := v.(string)
		return pulumi.ID(id)
	}).(pulumi.IDOutput), nil
}

// workerArgs maps the settings that belong to the Worker rather than to one
// version: its name, workers.dev exposure, logs, tags, tail consumers and the
// settings new Previews start from. Changing them uploads nothing.
func workerArgs(spec *cloudflareworkerv1alpha1.CloudflareWorkerSpec) *cfworker.WorkerArgs {
	args := &cfworker.WorkerArgs{
		AccountId: pulumi.String(spec.AccountId),
		Name:      pulumi.String(spec.WorkerName),
		Logpush:   pulumi.Bool(spec.Logpush),
		// workers.dev has one home: the Worker's subdomain block, written on
		// every update so a value set in the dashboard is reset.
		Subdomain: &cfworker.WorkerSubdomainArgs{
			Enabled:         pulumi.Bool(spec.GetWorkersDev().GetEnabled()),
			PreviewsEnabled: pulumi.Bool(spec.GetWorkersDev().GetPreviewsEnabled()),
		},
	}
	if o := spec.Observability; o != nil {
		args.Observability = workerObservability(o)
	}
	if len(spec.Tags) > 0 {
		args.Tags = pulumi.ToStringArray(spec.Tags)
	}
	if len(spec.TailConsumers) > 0 {
		var tc cfworker.WorkerTailConsumerArray
		for _, t := range spec.TailConsumers {
			tc = append(tc, cfworker.WorkerTailConsumerArgs{Name: pulumi.String(fkValue(t.Service))})
		}
		args.TailConsumers = tc
	}
	if p := spec.PreviewsBaseConfig; p != nil {
		args.PreviewsBaseConfig = previewsBaseConfig(p)
	}
	// A setting of the delete, never stored on the Worker: sent only when set.
	if spec.Force != nil {
		args.Force = pulumi.Bool(spec.GetForce())
	}
	return args
}

// workerObservability maps the Worker's observability block. Mirrors the tofu
// module's observability local.
func workerObservability(o *cloudflareworkerv1alpha1.CloudflareWorkerObservability) *cfworker.WorkerObservabilityArgs {
	obsArgs := &cfworker.WorkerObservabilityArgs{Enabled: pulumi.Bool(o.Enabled)}
	if o.HeadSamplingRate > 0 {
		obsArgs.HeadSamplingRate = pulumi.Float64(o.HeadSamplingRate)
	}
	if l := o.Logs; l != nil {
		logsArgs := &cfworker.WorkerObservabilityLogsArgs{
			Enabled:        pulumi.Bool(l.Enabled),
			InvocationLogs: pulumi.Bool(l.InvocationLogs),
		}
		if len(l.Destinations) > 0 {
			logsArgs.Destinations = pulumi.ToStringArray(l.Destinations)
		}
		if l.HeadSamplingRate > 0 {
			logsArgs.HeadSamplingRate = pulumi.Float64(l.HeadSamplingRate)
		}
		// persist is sent only when the manifest sets it: unset keeps
		// Cloudflare's default (true), and an explicit false is honored.
		if l.Persist != nil {
			logsArgs.Persist = pulumi.Bool(l.GetPersist())
		}
		obsArgs.Logs = logsArgs
	} else if o.Enabled {
		// Observability on with no logs block means Workers Logs on: the spec's
		// own word for enabled, and wrangler's `[observability] enabled = true`.
		// Left out, the provider sends the logs Cloudflare last held, and
		// Cloudflare keeps a Worker whose logs are off entirely off,
		// observability included, when only enabled flips (measured live: a PUT
		// of enabled true with logs.enabled false reads back both false).
		// Sending logs on says it.
		obsArgs.Logs = &cfworker.WorkerObservabilityLogsArgs{
			Enabled:        pulumi.Bool(true),
			InvocationLogs: pulumi.Bool(true),
		}
	}
	if t := o.Traces; t != nil {
		tracesArgs := &cfworker.WorkerObservabilityTracesArgs{Enabled: pulumi.Bool(t.Enabled)}
		if len(t.Destinations) > 0 {
			tracesArgs.Destinations = pulumi.ToStringArray(t.Destinations)
		}
		if t.HeadSamplingRate > 0 {
			tracesArgs.HeadSamplingRate = pulumi.Float64(t.HeadSamplingRate)
		}
		if t.Persist != nil {
			tracesArgs.Persist = pulumi.Bool(t.GetPersist())
		}
		if t.PropagationPolicy != "" {
			tracesArgs.PropagationPolicy = pulumi.String(t.PropagationPolicy)
		}
		obsArgs.Traces = tracesArgs
	}
	if a := o.Agents; a != nil {
		agentsArgs := &cfworker.WorkerObservabilityAgentsArgs{Enabled: pulumi.Bool(a.Enabled)}
		// 0 inherits the Worker's head_sampling_rate.
		if a.HeadSamplingRate > 0 {
			agentsArgs.HeadSamplingRate = pulumi.Float64(a.HeadSamplingRate)
		}
		if a.Persist != nil {
			agentsArgs.Persist = pulumi.Bool(a.GetPersist())
		}
		obsArgs.Agents = agentsArgs
	}
	if i := o.Issues; i != nil && i.Enabled != nil {
		obsArgs.Issues = &cfworker.WorkerObservabilityIssuesArgs{Enabled: pulumi.Bool(i.GetEnabled())}
	}
	// The provider resets redact_query_string to false whenever it is left
	// out, so it is always sent with the block.
	obsArgs.RedactQueryString = pulumi.Bool(o.RedactQueryString)
	return obsArgs
}

// previewsBaseConfig maps the settings new Previews start from. Each block is
// sent only when the manifest sets it, so an unset one keeps Cloudflare's
// value. Mirrors the tofu module's previews_base_config local.
func previewsBaseConfig(p *cloudflareworkerv1alpha1.CloudflareWorkerPreviewsBaseConfig) *cfworker.WorkerPreviewsBaseConfigArgs {
	args := &cfworker.WorkerPreviewsBaseConfigArgs{}
	if c := p.CacheOptions; c != nil {
		args.CacheOptions = &cfworker.WorkerPreviewsBaseConfigCacheOptionsArgs{
			Enabled:           pulumi.Bool(c.Enabled),
			CrossVersionCache: pulumi.Bool(c.CrossVersionCache),
		}
	}
	if len(p.Env) > 0 {
		env := cfworker.WorkerPreviewsBaseConfigEnvMap{}
		for name, e := range p.Env {
			env[name] = cfworker.WorkerPreviewsBaseConfigEnvArgs{Type: pulumi.String(e.Type)}
		}
		args.Env = env
	}
	if l := p.Limits; l != nil && (l.CpuMs > 0 || l.Subrequests > 0) {
		limits := &cfworker.WorkerPreviewsBaseConfigLimitsArgs{}
		if l.CpuMs > 0 {
			limits.CpuMs = pulumi.Int(int(l.CpuMs))
		}
		if l.Subrequests > 0 {
			limits.Subrequests = pulumi.Int(int(l.Subrequests))
		}
		args.Limits = limits
	}
	if p.Logpush != nil {
		args.Logpush = pulumi.Bool(p.GetLogpush())
	}
	if o := p.Observability; o != nil {
		obs := &cfworker.WorkerPreviewsBaseConfigObservabilityArgs{Enabled: pulumi.Bool(o.Enabled)}
		if o.HeadSamplingRate > 0 {
			obs.HeadSamplingRate = pulumi.Float64(o.HeadSamplingRate)
		}
		if l := o.Logs; l != nil {
			logs := &cfworker.WorkerPreviewsBaseConfigObservabilityLogsArgs{
				Enabled:        pulumi.Bool(l.Enabled),
				InvocationLogs: pulumi.Bool(l.InvocationLogs),
			}
			if len(l.Destinations) > 0 {
				logs.Destinations = pulumi.ToStringArray(l.Destinations)
			}
			if l.HeadSamplingRate > 0 {
				logs.HeadSamplingRate = pulumi.Float64(l.HeadSamplingRate)
			}
			if l.Persist != nil {
				logs.Persist = pulumi.Bool(l.GetPersist())
			}
			obs.Logs = logs
		}
		if t := o.Traces; t != nil {
			traces := &cfworker.WorkerPreviewsBaseConfigObservabilityTracesArgs{Enabled: pulumi.Bool(t.Enabled)}
			if len(t.Destinations) > 0 {
				traces.Destinations = pulumi.ToStringArray(t.Destinations)
			}
			if t.HeadSamplingRate > 0 {
				traces.HeadSamplingRate = pulumi.Float64(t.HeadSamplingRate)
			}
			if t.Persist != nil {
				traces.Persist = pulumi.Bool(t.GetPersist())
			}
			if t.PropagationPolicy != "" {
				traces.PropagationPolicy = pulumi.String(t.PropagationPolicy)
			}
			obs.Traces = traces
		}
		if a := o.Agents; a != nil {
			agents := &cfworker.WorkerPreviewsBaseConfigObservabilityAgentsArgs{Enabled: pulumi.Bool(a.Enabled)}
			if a.HeadSamplingRate > 0 {
				agents.HeadSamplingRate = pulumi.Float64(a.HeadSamplingRate)
			}
			if a.Persist != nil {
				agents.Persist = pulumi.Bool(a.GetPersist())
			}
			obs.Agents = agents
		}
		if i := o.Issues; i != nil && i.Enabled != nil {
			obs.Issues = &cfworker.WorkerPreviewsBaseConfigObservabilityIssuesArgs{Enabled: pulumi.Bool(i.GetEnabled())}
		}
		obs.RedactQueryString = pulumi.Bool(o.RedactQueryString)
		args.Observability = obs
	}
	if pl := p.Placement; pl != nil && pl.Mode != "" {
		placement := &cfworker.WorkerPreviewsBaseConfigPlacementArgs{Mode: pulumi.String(pl.Mode)}
		if t := pl.Target; t != nil {
			target := cfworker.WorkerPreviewsBaseConfigPlacementTargetArgs{}
			if t.Region != "" {
				target.Region = pulumi.String(t.Region)
			}
			if t.Hostname != "" {
				target.Hostname = pulumi.String(t.Hostname)
			}
			if t.Host != "" {
				target.Host = pulumi.String(t.Host)
			}
			placement.Targets = cfworker.WorkerPreviewsBaseConfigPlacementTargetArray{target}
		}
		args.Placement = placement
	}
	if len(p.TailConsumers) > 0 {
		var tc cfworker.WorkerPreviewsBaseConfigTailConsumerArray
		for _, t := range p.TailConsumers {
			tc = append(tc, cfworker.WorkerPreviewsBaseConfigTailConsumerArgs{Name: pulumi.String(fkValue(t.Service))})
		}
		args.TailConsumers = tc
	}
	return args
}

// versionArgs maps the version's settings. Every empty list is left unset
// (null), never sent as an empty list, so an unchanged Worker previews no new
// version. Mirrors the tofu module's cloudflare_worker_version.
func versionArgs(ctx *pulumi.Context, spec *cloudflareworkerv1alpha1.CloudflareWorkerSpec, workerID pulumi.StringOutput,
	r2Provider *aws.Provider) *workerversion.WorkerVersionArgs {
	// The compatibility date defaults to the spec's recommended date when unset
	// (the tofu module defaults to the same one). It is fixed, never today: a
	// date that moves with the clock would upload a new version on every run
	// of an unchanged Worker.
	compatibilityDate := spec.CompatibilityDate
	if compatibilityDate == "" {
		compatibilityDate = defaultCompatibilityDate
	}

	args := &workerversion.WorkerVersionArgs{
		AccountId:         pulumi.String(spec.AccountId),
		WorkerId:          workerID,
		CompatibilityDate: pulumi.String(compatibilityDate),
	}
	if bindings := buildBindings(spec); len(bindings) > 0 {
		args.Bindings = bindings
	}

	// The script is the module named main_module, "index.js" when unset. A
	// pure static site (assets only, no script) has no main module.
	mainModule := ""
	if spec.GetContent() != "" || spec.GetR2Bundle() != nil {
		mainModule = spec.MainModule
		if mainModule == "" {
			mainModule = "index.js"
		}
		args.MainModule = pulumi.String(mainModule)
	}
	if modules := buildModules(ctx, r2Provider, spec, mainModule); len(modules) > 0 {
		args.Modules = modules
	}

	// Workers Static Assets: upload a built site folder served from the edge.
	// The _headers and _redirects rules travel as modules (buildModules).
	if a := spec.Assets; a != nil {
		assetsArgs := &workerversion.WorkerVersionAssetsArgs{
			Directory: pulumi.String(assetsDirectory(a)),
		}
		if c := a.Config; c != nil {
			cfgArgs := &workerversion.WorkerVersionAssetsConfigArgs{}
			if c.HtmlHandling != "" {
				cfgArgs.HtmlHandling = pulumi.String(c.HtmlHandling)
			}
			if c.NotFoundHandling != "" {
				cfgArgs.NotFoundHandling = pulumi.String(c.NotFoundHandling)
			}
			// run_worker_first is the provider's dynamic field: a list of path
			// rules when provided, else a bool toggle.
			if len(c.RunWorkerFirstRules) > 0 {
				cfgArgs.RunWorkerFirst = pulumi.ToStringArray(c.RunWorkerFirstRules)
			} else if c.RunWorkerFirst {
				cfgArgs.RunWorkerFirst = pulumi.Bool(true)
			}
			// Empty leaves base_path to Cloudflare's default, "/".
			if c.BasePath != "" {
				cfgArgs.BasePath = pulumi.String(c.BasePath)
			}
			assetsArgs.Config = cfgArgs
		}
		args.Assets = assetsArgs
	}

	if len(spec.CompatibilityFlags) > 0 {
		args.CompatibilityFlags = pulumi.ToStringArray(spec.CompatibilityFlags)
	}
	if m := spec.Migrations; m != nil {
		args.Migrations = buildMigrations(m)
	}

	if p := spec.Placement; p != nil && p.Mode != "" {
		placementArgs := &workerversion.WorkerVersionPlacementArgs{Mode: pulumi.String(p.Mode)}
		// A targeted Worker carries its one target as the provider's one-item list.
		if t := p.Target; t != nil {
			targetArgs := workerversion.WorkerVersionPlacementTargetArgs{}
			if t.Region != "" {
				targetArgs.Region = pulumi.String(t.Region)
			}
			if t.Hostname != "" {
				targetArgs.Hostname = pulumi.String(t.Hostname)
			}
			if t.Host != "" {
				targetArgs.Host = pulumi.String(t.Host)
			}
			placementArgs.Targets = workerversion.WorkerVersionPlacementTargetArray{targetArgs}
		}
		args.Placement = placementArgs
	}

	if l := spec.Limits; l != nil && (l.CpuMs > 0 || l.Subrequests > 0) {
		limitsArgs := &workerversion.WorkerVersionLimitsArgs{}
		if l.CpuMs > 0 {
			limitsArgs.CpuMs = pulumi.Int(int(l.CpuMs))
		}
		if l.Subrequests > 0 {
			limitsArgs.Subrequests = pulumi.Int(int(l.Subrequests))
		}
		args.Limits = limitsArgs
	}

	if a := spec.Annotations; a != nil && (a.WorkersMessage != "" || a.WorkersTag != "") {
		ann := &workerversion.WorkerVersionAnnotationsArgs{}
		if a.WorkersMessage != "" {
			ann.WorkersMessage = pulumi.String(a.WorkersMessage)
		}
		if a.WorkersTag != "" {
			ann.WorkersTag = pulumi.String(a.WorkersTag)
		}
		args.Annotations = ann
	}

	if c := spec.CacheOptions; c != nil {
		args.CacheOptions = &workerversion.WorkerVersionCacheOptionsArgs{
			Enabled:           pulumi.Bool(c.Enabled),
			CrossVersionCache: pulumi.Bool(c.CrossVersionCache),
		}
	}
	if len(spec.Exports) > 0 {
		exports := workerversion.WorkerVersionExportsMap{}
		for name, e := range spec.Exports {
			export := workerversion.WorkerVersionExportsArgs{Type: pulumi.String(e.Type)}
			if e.Cache != nil {
				export.Cache = &workerversion.WorkerVersionExportsCacheArgs{Enabled: pulumi.Bool(e.Cache.Enabled)}
			}
			if e.Container != "" {
				export.Container = pulumi.String(e.Container)
			}
			if e.RenamedTo != "" {
				export.RenamedTo = pulumi.String(e.RenamedTo)
			}
			if e.State != "" {
				export.State = pulumi.String(e.State)
			}
			if e.Storage != "" {
				export.Storage = pulumi.String(e.Storage)
			}
			if e.TransferFrom != "" {
				export.TransferFrom = pulumi.String(e.TransferFrom)
			}
			if e.TransferredTo != "" {
				export.TransferredTo = pulumi.String(e.TransferredTo)
			}
			exports[name] = export
		}
		args.Exports = exports
	}
	if len(spec.PackageDependencies) > 0 {
		var deps workerversion.WorkerVersionPackageDependencyArray
		for _, d := range spec.PackageDependencies {
			deps = append(deps, workerversion.WorkerVersionPackageDependencyArgs{
				Name:               pulumi.String(d.Name),
				InstalledVersion:   pulumi.String(d.InstalledVersion),
				PackageJsonVersion: pulumi.String(d.PackageJsonVersion),
			})
		}
		args.PackageDependencies = deps
	}
	if len(spec.Containers) > 0 {
		var containers workerversion.WorkerVersionContainerArray
		for _, c := range spec.Containers {
			containers = append(containers, workerversion.WorkerVersionContainerArgs{ClassName: pulumi.String(c.ClassName)})
		}
		args.Containers = containers
	}
	return args
}

// deploymentArgs maps the declared deployment. Unset (or no versions) is the
// uploaded version at 100%; "current" is the uploaded version's id. Mirrors
// the tofu module's cloudflare_workers_deployment.
func deploymentArgs(spec *cloudflareworkerv1alpha1.CloudflareWorkerSpec, scriptName, versionID pulumi.StringOutput) *workersdeployment.WorkersDeploymentArgs {
	d := spec.GetDeployment()
	strategy := d.GetStrategy()
	if strategy == "" {
		strategy = defaultDeploymentStrategy
	}

	var versions workersdeployment.WorkersDeploymentVersionArray
	for _, v := range d.GetVersions() {
		entry := workersdeployment.WorkersDeploymentVersionArgs{Percentage: pulumi.Float64(v.GetPercentage())}
		if v.GetCurrent() {
			entry.VersionId = versionID
		} else {
			entry.VersionId = pulumi.String(v.GetVersionId())
		}
		versions = append(versions, entry)
	}
	if len(versions) == 0 {
		versions = workersdeployment.WorkersDeploymentVersionArray{
			workersdeployment.WorkersDeploymentVersionArgs{VersionId: versionID, Percentage: pulumi.Float64(100)},
		}
	}

	args := &workersdeployment.WorkersDeploymentArgs{
		AccountId:  pulumi.String(spec.AccountId),
		ScriptName: scriptName,
		Strategy:   pulumi.String(strategy),
		Versions:   versions,
	}
	if m := d.GetAnnotations().GetWorkersMessage(); m != "" {
		args.Annotations = &workersdeployment.WorkersDeploymentAnnotationsArgs{WorkersMessage: pulumi.String(m)}
	}
	if c := d.GetCodeUpdateStrategy(); c != nil {
		strategy := &workersdeployment.WorkersDeploymentCodeUpdateStrategyArgs{Mode: pulumi.String(c.Mode)}
		if c.MaxDelay != nil {
			strategy.MaxDelay = pulumi.Float64Ptr(c.GetMaxDelay())
		}
		args.CodeUpdateStrategy = strategy
	}
	if d != nil && d.Force != nil {
		args.Force = pulumi.Bool(d.GetForce())
	}
	return args
}

// assetsDirectory is the folder the provider uploads the site from: the spec's
// directory as written, or, when the files come from an R2 folder, the folder
// Planton fills from that prefix before the engine runs (pkg/iac/stagedassets).
// That path is relative to the program's working directory, so it is the same
// string on every preview and update: only a change in the files themselves
// shows as an assets change. Mirrors the tofu module's assets_directory local.
func assetsDirectory(a *cloudflareworkerv1alpha1.CloudflareWorkerAssets) string {
	if a.GetR2() != nil {
		return stagedpath.ModuleDirectory
	}
	return a.GetDirectory()
}

// normalizeWorkersDevURL returns url with an https:// scheme, or "" for "".
func normalizeWorkersDevURL(url string) string {
	if url == "" || strings.HasPrefix(url, "https://") || strings.HasPrefix(url, "http://") {
		return url
	}
	return "https://" + url
}

// bundleContent reads the Worker's pre-built bundle from R2 and returns its bytes
// base64-encoded, as the version's module takes them.
//
// DownloadBody returns the object's bytes as BodyBase64 whatever its Content-Type. The
// plain Body is filled only for a short list of "readable" types, which excludes
// application/javascript -- the type many upload tools give a .js file -- so a bundle
// read through it can come back empty. An empty bundle is refused here, naming the
// object, instead of reaching Cloudflare as a Worker with no code. Mirrors the tofu
// module's download_body read and its postcondition.
func bundleContent(ctx *pulumi.Context, r2Provider *aws.Provider, bucket, key string) pulumi.StringPtrOutput {
	obj := s3.GetObjectOutput(ctx, s3.GetObjectOutputArgs{
		Bucket:       pulumi.String(bucket),
		Key:          pulumi.String(key),
		DownloadBody: pulumi.String("true"),
	}, pulumi.Provider(r2Provider))

	return obj.BodyBase64().ApplyT(func(encoded string) (*string, error) {
		decoded, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to decode the Worker bundle r2://%s/%s", bucket, key)
		}
		if len(decoded) == 0 {
			return nil, errors.Errorf("the Worker bundle r2://%s/%s is empty: upload the built script to that key, "+
				"or point spec.r2_bundle.path at the object that holds it", bucket, key)
		}
		return &encoded, nil
	}).(pulumi.StringPtrOutput)
}

// buildModules lists every module of the version: the script (under
// mainModule), the extra modules in files, and the assets' _headers and
// _redirects rules, which Cloudflare takes as text/plain modules of those
// names. An inline module's base64 passes through as written; an R2 module is
// read as raw bytes and passed on still base64-encoded, never decoded to text,
// so binary modules such as Wasm reach Cloudflare intact. Modules are listed
// in name order, so the program is the same on every run. Mirrors the tofu
// module's modules local.
func buildModules(ctx *pulumi.Context, r2Provider *aws.Provider, spec *cloudflareworkerv1alpha1.CloudflareWorkerSpec,
	mainModule string) workerversion.WorkerVersionModuleArray {
	var out workerversion.WorkerVersionModuleArray

	if mainModule != "" {
		contentType := spec.GetContentType()
		if contentType == "" {
			contentType = defaultMainModuleContentType
		}
		var content pulumi.StringPtrInput
		if spec.GetContent() != "" {
			content = pulumi.String(base64.StdEncoding.EncodeToString([]byte(spec.GetContent())))
		} else if bundle := spec.GetR2Bundle(); bundle != nil {
			content = bundleContent(ctx, r2Provider, fkValue(bundle.Bucket), bundle.Path)
		}
		out = append(out, workerversion.WorkerVersionModuleArgs{
			Name:          pulumi.String(mainModule),
			ContentType:   pulumi.String(contentType),
			ContentBase64: content,
		})
	}

	names := make([]string, 0, len(spec.GetFiles()))
	for name := range spec.GetFiles() {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		f := spec.GetFiles()[name]
		args := workerversion.WorkerVersionModuleArgs{
			Name:        pulumi.String(name),
			ContentType: pulumi.String(f.ContentType),
		}
		if r2 := f.GetR2(); r2 != nil {
			args.ContentBase64 = r2FileContent(ctx, r2Provider, name, fkValue(r2.Bucket), r2.Path)
		} else {
			args.ContentBase64 = pulumi.String(f.GetContentBase64())
		}
		out = append(out, args)
	}

	if c := spec.GetAssets().GetConfig(); c != nil {
		for _, rules := range []struct{ name, text string }{{"_headers", c.Headers}, {"_redirects", c.Redirects}} {
			if rules.text == "" {
				continue
			}
			out = append(out, workerversion.WorkerVersionModuleArgs{
				Name:          pulumi.String(rules.name),
				ContentType:   pulumi.String("text/plain"),
				ContentBase64: pulumi.String(base64.StdEncoding.EncodeToString([]byte(rules.text))),
			})
		}
	}
	return out
}

// r2FileContent reads one extra module from R2 and returns its bytes base64-
// encoded, as the provider's content_base64 takes them. DownloadBody returns
// the bytes as BodyBase64 whatever the object's Content-Type. An empty object
// is refused, naming it, as the script bundle is. Mirrors the tofu module's
// aws_s3_object.files read and its postcondition.
func r2FileContent(ctx *pulumi.Context, r2Provider *aws.Provider, part, bucket, key string) pulumi.StringPtrOutput {
	obj := s3.GetObjectOutput(ctx, s3.GetObjectOutputArgs{
		Bucket:       pulumi.String(bucket),
		Key:          pulumi.String(key),
		DownloadBody: pulumi.String("true"),
	}, pulumi.Provider(r2Provider))

	return obj.BodyBase64().ApplyT(func(encoded string) (*string, error) {
		if encoded == "" {
			return nil, errors.Errorf("the Worker module %q, r2://%s/%s, is empty: upload its content to that key, "+
				"or point spec.files[%q].r2.path at the object that holds it", part, bucket, key, part)
		}
		return &encoded, nil
	}).(pulumi.StringPtrOutput)
}

func buildMigrations(m *cloudflareworkerv1alpha1.CloudflareWorkerMigrations) *workerversion.WorkerVersionMigrationsArgs {
	args := &workerversion.WorkerVersionMigrationsArgs{}
	if len(m.DeletedClasses) > 0 {
		args.DeletedClasses = pulumi.ToStringArray(m.DeletedClasses)
	}
	if len(m.NewClasses) > 0 {
		args.NewClasses = pulumi.ToStringArray(m.NewClasses)
	}
	if len(m.NewSqliteClasses) > 0 {
		args.NewSqliteClasses = pulumi.ToStringArray(m.NewSqliteClasses)
	}
	if m.NewTag != "" {
		args.NewTag = pulumi.String(m.NewTag)
	}
	if m.OldTag != "" {
		args.OldTag = pulumi.String(m.OldTag)
	}
	if len(m.RenamedClasses) > 0 {
		var renamed workerversion.WorkerVersionMigrationsRenamedClassArray
		for _, r := range m.RenamedClasses {
			renamed = append(renamed, workerversion.WorkerVersionMigrationsRenamedClassArgs{
				From: pulumi.String(r.From),
				To:   pulumi.String(r.To),
			})
		}
		args.RenamedClasses = renamed
	}
	if len(m.TransferredClasses) > 0 {
		args.TransferredClasses = buildTransferred(m.TransferredClasses)
	}
	if len(m.Steps) > 0 {
		var steps workerversion.WorkerVersionMigrationsStepArray
		for _, s := range m.Steps {
			step := workerversion.WorkerVersionMigrationsStepArgs{}
			if len(s.DeletedClasses) > 0 {
				step.DeletedClasses = pulumi.ToStringArray(s.DeletedClasses)
			}
			if len(s.NewClasses) > 0 {
				step.NewClasses = pulumi.ToStringArray(s.NewClasses)
			}
			if len(s.NewSqliteClasses) > 0 {
				step.NewSqliteClasses = pulumi.ToStringArray(s.NewSqliteClasses)
			}
			if len(s.RenamedClasses) > 0 {
				var renamed workerversion.WorkerVersionMigrationsStepRenamedClassArray
				for _, r := range s.RenamedClasses {
					renamed = append(renamed, workerversion.WorkerVersionMigrationsStepRenamedClassArgs{
						From: pulumi.String(r.From),
						To:   pulumi.String(r.To),
					})
				}
				step.RenamedClasses = renamed
			}
			if len(s.TransferredClasses) > 0 {
				var transferred workerversion.WorkerVersionMigrationsStepTransferredClassArray
				for _, t := range s.TransferredClasses {
					ta := workerversion.WorkerVersionMigrationsStepTransferredClassArgs{
						From: pulumi.String(t.From),
						To:   pulumi.String(t.To),
					}
					if v := fkValue(t.FromScript); v != "" {
						ta.FromScript = pulumi.String(v)
					}
					transferred = append(transferred, ta)
				}
				step.TransferredClasses = transferred
			}
			steps = append(steps, step)
		}
		args.Steps = steps
	}
	return args
}

func buildTransferred(in []*cloudflareworkerv1alpha1.CloudflareWorkerTransferredClass) workerversion.WorkerVersionMigrationsTransferredClassArray {
	var out workerversion.WorkerVersionMigrationsTransferredClassArray
	for _, t := range in {
		ta := workerversion.WorkerVersionMigrationsTransferredClassArgs{
			From: pulumi.String(t.From),
			To:   pulumi.String(t.To),
		}
		if v := fkValue(t.FromScript); v != "" {
			ta.FromScript = pulumi.String(v)
		}
		out = append(out, ta)
	}
	return out
}
