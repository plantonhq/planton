package module

import (
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/pkg/errors"
	cloudflareworkerv1alpha1 "github.com/plantonhq/planton/catalog/cloudflare/cloudflareworker/v1alpha1"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk"
	cfworker "github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/worker"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/workerscrontrigger"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/workerscustomdomain"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/workersroute"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/workersscript"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/workersscriptsubdomain"
	"github.com/plantonhq/planton/pkg/iac/stagedassets"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/s3"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// defaultCompatibilityDate is the spec's recommended compatibility_date
// (spec.proto); the tofu module's locals carry the same date.
const defaultCompatibilityDate = "2025-01-15"

// worker provisions the Worker script and its routing, schedules, and settings.
func worker(
	ctx *pulumi.Context,
	locals *Locals,
	cloudflareProvider *cloudflaresdk.Provider,
	r2Provider *aws.Provider,
) error {
	spec := locals.CloudflareWorker.Spec

	// The compatibility date defaults to the spec's recommended date when unset
	// (the tofu module defaults to the same one). It is fixed, never today: a
	// date that moves with the clock would plan a change on every run of an
	// unchanged Worker.
	compatibilityDate := spec.CompatibilityDate
	if compatibilityDate == "" {
		compatibilityDate = defaultCompatibilityDate
	}

	scriptArgs := &workersscript.WorkersScriptArgs{
		AccountId:         pulumi.String(spec.AccountId),
		ScriptName:        pulumi.String(spec.WorkerName),
		CompatibilityDate: pulumi.String(compatibilityDate),
		Bindings:          buildBindings(spec),
	}

	// Script source: inline content, else the R2 bundle body. A worker may instead
	// be a pure static site (assets only, no script) — main_module is then omitted.
	// body_part marks service-worker syntax and is mutually exclusive with main_module.
	// main_module defaults to "index.js" when unset (mirrors the tofu module):
	// an empty main_module makes Cloudflare treat the upload as a legacy
	// service-worker script, which rejects ES-module syntax at deploy with
	// "Uncaught SyntaxError: Unexpected token 'export'" (measured live).
	mainModule := spec.MainModule
	if mainModule == "" {
		mainModule = "index.js"
	}
	if spec.GetContent() != "" {
		scriptArgs.Content = pulumi.StringPtr(spec.GetContent())
		if spec.BodyPart != "" {
			scriptArgs.BodyPart = pulumi.String(spec.BodyPart)
		} else {
			scriptArgs.MainModule = pulumi.String(mainModule)
		}
	} else if bundle := spec.GetR2Bundle(); bundle != nil {
		scriptArgs.Content = bundleContent(ctx, r2Provider, fkValue(bundle.Bucket), bundle.Path)
		if spec.BodyPart != "" {
			scriptArgs.BodyPart = pulumi.String(spec.BodyPart)
		} else {
			scriptArgs.MainModule = pulumi.String(mainModule)
		}
	}

	if spec.ContentType != "" {
		scriptArgs.ContentType = pulumi.String(spec.ContentType)
	}

	// Workers Static Assets: upload a built site folder served from the edge.
	if a := spec.Assets; a != nil {
		assetsArgs := &workersscript.WorkersScriptAssetsArgs{
			Directory: pulumi.String(assetsDirectory(a)),
		}
		if c := a.Config; c != nil {
			cfgArgs := &workersscript.WorkersScriptAssetsConfigArgs{}
			if c.HtmlHandling != "" {
				cfgArgs.HtmlHandling = pulumi.String(c.HtmlHandling)
			}
			if c.NotFoundHandling != "" {
				cfgArgs.NotFoundHandling = pulumi.String(c.NotFoundHandling)
			}
			if c.Headers != "" {
				cfgArgs.Headers = pulumi.String(c.Headers)
			}
			if c.Redirects != "" {
				cfgArgs.Redirects = pulumi.String(c.Redirects)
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
		scriptArgs.Assets = assetsArgs
	}

	if len(spec.CompatibilityFlags) > 0 {
		flags := make(pulumi.StringArray, 0, len(spec.CompatibilityFlags))
		for _, f := range spec.CompatibilityFlags {
			flags = append(flags, pulumi.String(f))
		}
		scriptArgs.CompatibilityFlags = flags
	}

	if spec.KeepAssets {
		scriptArgs.KeepAssets = pulumi.Bool(true)
	}
	if len(spec.KeepBindings) > 0 {
		scriptArgs.KeepBindings = pulumi.ToStringArray(spec.KeepBindings)
	}
	if spec.UsageModel != "" {
		scriptArgs.UsageModel = pulumi.String(spec.UsageModel)
	}

	if m := spec.Migrations; m != nil {
		scriptArgs.Migrations = buildMigrations(m)
	}

	if o := spec.Observability; o != nil {
		obsArgs := &workersscript.WorkersScriptObservabilityArgs{Enabled: pulumi.Bool(o.Enabled)}
		if o.HeadSamplingRate > 0 {
			obsArgs.HeadSamplingRate = pulumi.Float64(o.HeadSamplingRate)
		}
		if l := o.Logs; l != nil {
			logsArgs := &workersscript.WorkersScriptObservabilityLogsArgs{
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
		}
		if t := o.Traces; t != nil {
			tracesArgs := &workersscript.WorkersScriptObservabilityTracesArgs{
				Enabled: pulumi.Bool(t.Enabled),
			}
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
			agentsArgs := &workersscript.WorkersScriptObservabilityAgentsArgs{
				Enabled: pulumi.Bool(a.Enabled),
			}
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
			obsArgs.Issues = &workersscript.WorkersScriptObservabilityIssuesArgs{
				Enabled: pulumi.Bool(i.GetEnabled()),
			}
		}
		// The provider resets redact_query_string to false whenever it is
		// left out, so it is always sent with the block.
		obsArgs.RedactQueryString = pulumi.Bool(o.RedactQueryString)
		scriptArgs.Observability = obsArgs
	}

	if p := spec.Placement; p != nil && p.Mode != "" {
		placementArgs := &workersscript.WorkersScriptPlacementArgs{Mode: pulumi.String(p.Mode)}
		// A targeted Worker carries its one target as the provider's one-item list.
		if t := p.Target; t != nil {
			targetArgs := workersscript.WorkersScriptPlacementTargetArgs{}
			if t.Region != "" {
				targetArgs.Region = pulumi.String(t.Region)
			}
			if t.Hostname != "" {
				targetArgs.Hostname = pulumi.String(t.Hostname)
			}
			if t.Host != "" {
				targetArgs.Host = pulumi.String(t.Host)
			}
			placementArgs.Targets = workersscript.WorkersScriptPlacementTargetArray{targetArgs}
		}
		scriptArgs.Placement = placementArgs
	}

	if l := spec.Limits; l != nil && (l.CpuMs > 0 || l.Subrequests > 0) {
		limitsArgs := &workersscript.WorkersScriptLimitsArgs{}
		if l.CpuMs > 0 {
			limitsArgs.CpuMs = pulumi.Int(int(l.CpuMs))
		}
		if l.Subrequests > 0 {
			limitsArgs.Subrequests = pulumi.Int(int(l.Subrequests))
		}
		scriptArgs.Limits = limitsArgs
	}

	if spec.Logpush {
		scriptArgs.Logpush = pulumi.Bool(true)
	}

	if len(spec.TailConsumers) > 0 {
		var tc workersscript.WorkersScriptTailConsumerArray
		for _, t := range spec.TailConsumers {
			a := workersscript.WorkersScriptTailConsumerArgs{Service: pulumi.String(fkValue(t.Service))}
			if t.Environment != "" {
				a.Environment = pulumi.String(t.Environment)
			}
			if t.Namespace != "" {
				a.Namespace = pulumi.String(t.Namespace)
			}
			tc = append(tc, a)
		}
		scriptArgs.TailConsumers = tc
	}

	if a := spec.Annotations; a != nil && (a.WorkersMessage != "" || a.WorkersTag != "") {
		ann := &workersscript.WorkersScriptAnnotationsArgs{}
		if a.WorkersMessage != "" {
			ann.WorkersMessage = pulumi.String(a.WorkersMessage)
		}
		if a.WorkersTag != "" {
			ann.WorkersTag = pulumi.String(a.WorkersTag)
		}
		scriptArgs.Annotations = ann
	}

	if c := spec.CacheOptions; c != nil {
		scriptArgs.CacheOptions = &workersscript.WorkersScriptCacheOptionsArgs{
			Enabled:           pulumi.Bool(c.Enabled),
			CrossVersionCache: pulumi.Bool(c.CrossVersionCache),
		}
	}
	if len(spec.Exports) > 0 {
		exports := workersscript.WorkersScriptExportsMap{}
		for name, e := range spec.Exports {
			export := workersscript.WorkersScriptExportsArgs{Type: pulumi.String(e.Type)}
			if e.Cache != nil {
				export.Cache = &workersscript.WorkersScriptExportsCacheArgs{Enabled: pulumi.Bool(e.Cache.Enabled)}
			}
			exports[name] = export
		}
		scriptArgs.Exports = exports
	}
	if len(spec.PackageDependencies) > 0 {
		var deps workersscript.WorkersScriptPackageDependencyArray
		for _, d := range spec.PackageDependencies {
			deps = append(deps, workersscript.WorkersScriptPackageDependencyArgs{
				Name:               pulumi.String(d.Name),
				InstalledVersion:   pulumi.String(d.InstalledVersion),
				PackageJsonVersion: pulumi.String(d.PackageJsonVersion),
			})
		}
		scriptArgs.PackageDependencies = deps
	}

	if c := spec.CodeUpdateStrategy; c != nil {
		strategy := &workersscript.WorkersScriptCodeUpdateStrategyArgs{Mode: pulumi.String(c.Mode)}
		if c.MaxDelay != nil {
			strategy.MaxDelay = pulumi.Float64Ptr(c.GetMaxDelay())
		}
		scriptArgs.CodeUpdateStrategy = strategy
	}

	// bindings_inherit and force are settings of the upload and of the
	// delete, never stored on the Worker: each is sent only when set.
	if spec.BindingsInherit != "" {
		scriptArgs.BindingsInherit = pulumi.String(spec.BindingsInherit)
	}
	if spec.Force != nil {
		scriptArgs.Force = pulumi.Bool(spec.GetForce())
	}

	if len(spec.Files) > 0 {
		scriptArgs.Files = buildFiles(ctx, r2Provider, spec.Files)
	}

	createdScript, err := workersscript.NewWorkersScript(ctx, "workers-script", scriptArgs, pulumi.Provider(cloudflareProvider))
	if err != nil {
		return errors.Wrap(err, "failed to create workers script")
	}

	// workers.dev subdomain, and the address it serves on ("" when off).
	workersDevUrl := pulumi.String("").ToStringOutput()
	if wd := spec.WorkersDev; wd != nil && wd.Enabled {
		subdomain, err := workersscriptsubdomain.NewWorkersScriptSubdomain(ctx, "workers-dev", &workersscriptsubdomain.WorkersScriptSubdomainArgs{
			AccountId:       pulumi.String(spec.AccountId),
			ScriptName:      createdScript.ScriptName,
			Enabled:         pulumi.Bool(true),
			PreviewsEnabled: pulumi.Bool(wd.PreviewsEnabled),
		}, pulumi.Provider(cloudflareProvider))
		if err != nil {
			return errors.Wrap(err, "failed to create workers.dev subdomain")
		}
		workersDevUrl = workersDevURL(ctx, spec.AccountId, createdScript.ScriptName, subdomain, cloudflareProvider)
	}

	// Managed custom domains. environment is deprecated on the provider and
	// is omitted — Cloudflare defaults the hostname to production.
	customDomainHostnames := make(pulumi.StringArray, 0, len(spec.CustomDomains))
	customDomainIds := pulumi.StringMap{}
	for i, cd := range spec.CustomDomains {
		cdArgs := &workerscustomdomain.WorkersCustomDomainArgs{
			AccountId: pulumi.String(spec.AccountId),
			Hostname:  pulumi.String(cd.Hostname),
			Service:   createdScript.ScriptName,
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
		created, err := workerscustomdomain.NewWorkersCustomDomain(ctx, fmt.Sprintf("custom-domain-%d", i), cdArgs, pulumi.Provider(cloudflareProvider))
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
			Script:  createdScript.ScriptName,
		}, pulumi.Provider(cloudflareProvider))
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
			ScriptName: createdScript.ScriptName,
			Schedules:  schedules,
		}, pulumi.Provider(cloudflareProvider)); err != nil {
			return errors.Wrap(err, "failed to create workers cron trigger")
		}
	}

	ctx.Export(OpScriptId, createdScript.ID())
	ctx.Export(OpScriptName, createdScript.ScriptName)
	ctx.Export(OpCustomDomainHostnames, customDomainHostnames)
	ctx.Export(OpRoutePatterns, routePatterns)
	ctx.Export(OpCustomDomainIds, customDomainIds)
	ctx.Export(OpRouteIds, routeIds)
	ctx.Export(OpRouteZoneIds, routeZoneIds)
	ctx.Export(OpWorkersDevUrl, workersDevUrl)

	return nil
}

// assetsDirectory is the folder the provider uploads the site from: the spec's
// directory as written, or, when the files come from an R2 folder, the folder
// Planton fills from that prefix before the engine runs (pkg/iac/stagedassets).
// That path is relative to the program's working directory, so it is the same
// string on every preview and update: only a change in the files themselves
// shows as an assets change. Mirrors the tofu module's assets_directory local.
func assetsDirectory(a *cloudflareworkerv1alpha1.CloudflareWorkerAssets) string {
	if a.GetR2() != nil {
		return stagedassets.ModuleDirectory
	}
	return a.GetDirectory()
}

// workersDevURL reads the Worker's workers.dev address from its own record
// (subdomain.url): https://<script_name>.<account subdomain>.workers.dev, as
// Cloudflare reports it. The provider offers no lookup of the account's
// workers.dev subdomain by itself, so the module never assembles the address.
// The read depends on the subdomain resource, so on a first deploy it waits for
// the Worker to exist instead of failing in preview. A bare host gains the
// https:// scheme, and an account with no workers.dev subdomain yet reports no
// url, which stays "". Mirrors the tofu module's workers_dev_url local.
func workersDevURL(ctx *pulumi.Context, accountID string, scriptName pulumi.StringOutput,
	subdomain *workersscriptsubdomain.WorkersScriptSubdomain, cloudflareProvider *cloudflaresdk.Provider) pulumi.StringOutput {
	worker := cfworker.LookupWorkerOutput(ctx, cfworker.LookupWorkerOutputArgs{
		AccountId: pulumi.String(accountID),
		WorkerId:  scriptName,
	}, pulumi.Provider(cloudflareProvider), pulumi.DependsOn([]pulumi.Resource{subdomain}))
	return worker.Subdomain().Url().ApplyT(normalizeWorkersDevURL).(pulumi.StringOutput)
}

// normalizeWorkersDevURL returns url with an https:// scheme, or "" for "".
func normalizeWorkersDevURL(url string) string {
	if url == "" || strings.HasPrefix(url, "https://") || strings.HasPrefix(url, "http://") {
		return url
	}
	return "https://" + url
}

// bundleContent reads the Worker's pre-built bundle from R2 and returns its text.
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
		content := string(decoded)
		return &content, nil
	}).(pulumi.StringPtrOutput)
}

// buildFiles maps the extra multipart parts. An inline part's base64 passes
// through as written; an R2 part is read as raw bytes and passed on still
// base64-encoded, never decoded to text, so binary parts such as Wasm reach
// Cloudflare intact. Mirrors the tofu module's files local.
func buildFiles(ctx *pulumi.Context, r2Provider *aws.Provider,
	files map[string]*cloudflareworkerv1alpha1.CloudflareWorkerFile) workersscript.WorkersScriptFilesMap {
	out := workersscript.WorkersScriptFilesMap{}
	for name, f := range files {
		args := workersscript.WorkersScriptFilesArgs{ContentType: pulumi.String(f.ContentType)}
		if r2 := f.GetR2(); r2 != nil {
			args.ContentBase64 = r2FileContent(ctx, r2Provider, name, fkValue(r2.Bucket), r2.Path)
		} else {
			args.ContentBase64 = pulumi.String(f.GetContentBase64())
		}
		out[name] = args
	}
	return out
}

// r2FileContent reads one extra part from R2 and returns its bytes base64-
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
			return nil, errors.Errorf("the Worker file part %q, r2://%s/%s, is empty: upload its content to that key, "+
				"or point spec.files[%q].r2.path at the object that holds it", part, bucket, key, part)
		}
		return &encoded, nil
	}).(pulumi.StringPtrOutput)
}

func buildMigrations(m *cloudflareworkerv1alpha1.CloudflareWorkerMigrations) *workersscript.WorkersScriptMigrationsArgs {
	args := &workersscript.WorkersScriptMigrationsArgs{}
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
		var renamed workersscript.WorkersScriptMigrationsRenamedClassArray
		for _, r := range m.RenamedClasses {
			renamed = append(renamed, workersscript.WorkersScriptMigrationsRenamedClassArgs{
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
		var steps workersscript.WorkersScriptMigrationsStepArray
		for _, s := range m.Steps {
			step := workersscript.WorkersScriptMigrationsStepArgs{}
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
				var renamed workersscript.WorkersScriptMigrationsStepRenamedClassArray
				for _, r := range s.RenamedClasses {
					renamed = append(renamed, workersscript.WorkersScriptMigrationsStepRenamedClassArgs{
						From: pulumi.String(r.From),
						To:   pulumi.String(r.To),
					})
				}
				step.RenamedClasses = renamed
			}
			if len(s.TransferredClasses) > 0 {
				var transferred workersscript.WorkersScriptMigrationsStepTransferredClassArray
				for _, t := range s.TransferredClasses {
					ta := workersscript.WorkersScriptMigrationsStepTransferredClassArgs{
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

func buildTransferred(in []*cloudflareworkerv1alpha1.CloudflareWorkerTransferredClass) workersscript.WorkersScriptMigrationsTransferredClassArray {
	var out workersscript.WorkersScriptMigrationsTransferredClassArray
	for _, t := range in {
		ta := workersscript.WorkersScriptMigrationsTransferredClassArgs{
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
