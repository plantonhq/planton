package module

import (
	"github.com/pkg/errors"
	"github.com/pulumi/pulumi-gcp/sdk/v9/go/gcp"
	"github.com/pulumi/pulumi-gcp/sdk/v9/go/gcp/cloudscheduler"
	"github.com/pulumi/pulumi-gcp/sdk/v9/go/gcp/projects"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func cloudSchedulerJob(ctx *pulumi.Context, locals *Locals, gcpProvider *gcp.Provider) error {
	spec := locals.GcpCloudSchedulerJob.Spec

	// Enable the Cloud Scheduler API — the control plane that owns jobs.
	// DisableOnDestroy stays false: tearing down one job must never disable
	// the API for everything else in the project (other jobs keep firing).
	cloudschedulerApiArgs := &projects.ServiceArgs{
		Service:                  pulumi.String("cloudscheduler.googleapis.com"),
		DisableDependentServices: pulumi.BoolPtr(true),
		DisableOnDestroy:         pulumi.BoolPtr(false),
	}
	if spec.ProjectId.GetValue() != "" {
		cloudschedulerApiArgs.Project = pulumi.String(spec.ProjectId.GetValue())
	}
	createdCloudschedulerApi, err := projects.NewService(ctx,
		"gcpcsj-cloudscheduler.googleapis.com", cloudschedulerApiArgs, pulumi.Provider(gcpProvider))
	if err != nil {
		return errors.Wrap(err, "failed to enable cloudscheduler.googleapis.com api")
	}

	// Spec contract: an empty job_name falls back to metadata.name — the
	// same resolution the Terraform module performs in its locals.
	jobName := spec.JobName
	if jobName == "" {
		jobName = locals.GcpCloudSchedulerJob.Metadata.Name
	}

	args := &cloudscheduler.JobArgs{
		Name:     pulumi.StringPtr(jobName),
		Region:   pulumi.StringPtr(spec.Location),
		Schedule: pulumi.StringPtr(spec.Schedule),
	}

	// DELETE (provider default) removes the job on destroy; PREVENT fails
	// the destroy; ABANDON leaves the job firing on schedule. Sent only
	// when set — mirrors the Terraform module.
	if spec.DeletionPolicy != "" {
		args.DeletionPolicy = pulumi.StringPtr(spec.DeletionPolicy)
	}

	// Honor the spec contract: an empty project_id falls back to the
	// provider's default project.
	if spec.ProjectId.GetValue() != "" {
		args.Project = pulumi.StringPtr(spec.ProjectId.GetValue())
	}

	// time_zone defaults to Etc/UTC and attempt_deadline to 180s on the
	// provider — both are only sent when the manifest sets them, so the
	// provider defaults apply identically on both engines.
	if spec.TimeZone != "" {
		args.TimeZone = pulumi.StringPtr(spec.TimeZone)
	}

	if spec.Description != "" {
		args.Description = pulumi.StringPtr(spec.Description)
	}

	if spec.AttemptDeadline != "" {
		args.AttemptDeadline = pulumi.StringPtr(spec.AttemptDeadline)
	}

	// paused=true creates the job without firing it; false is the provider
	// default, so it is only sent when set — matching the Terraform module.
	if spec.Paused {
		args.Paused = pulumi.BoolPtr(true)
	}

	// HTTP target: the most common shape — trigger a Cloud Run service,
	// Cloud Function, or any HTTP endpoint, with OAuth (for
	// *.googleapis.com) XOR OIDC (for Cloud Run/Functions/custom) auth
	// enforced pre-deploy by the spec's CEL rule.
	if spec.HttpTarget != nil {
		httpArgs := &cloudscheduler.JobHttpTargetArgs{
			Uri: pulumi.String(spec.HttpTarget.Uri.GetValue()),
		}

		if spec.HttpTarget.HttpMethod != "" {
			httpArgs.HttpMethod = pulumi.StringPtr(spec.HttpTarget.HttpMethod)
		}

		if spec.HttpTarget.Body != "" {
			httpArgs.Body = pulumi.StringPtr(spec.HttpTarget.Body)
		}

		if len(spec.HttpTarget.Headers) > 0 {
			headers := pulumi.StringMap{}
			for k, v := range spec.HttpTarget.Headers {
				headers[k] = pulumi.String(v)
			}
			httpArgs.Headers = headers
		}

		// OAuth token (mutually exclusive with OIDC).
		if spec.HttpTarget.OauthToken != nil {
			oauthArgs := &cloudscheduler.JobHttpTargetOauthTokenArgs{
				ServiceAccountEmail: pulumi.String(spec.HttpTarget.OauthToken.ServiceAccountEmail.GetValue()),
			}
			if spec.HttpTarget.OauthToken.Scope != "" {
				oauthArgs.Scope = pulumi.StringPtr(spec.HttpTarget.OauthToken.Scope)
			}
			httpArgs.OauthToken = oauthArgs
		}

		// OIDC token (mutually exclusive with OAuth). An unset audience is
		// sent as the target's URI: Google fills the same default in itself
		// and stores it, so sending nothing would read as a change on every
		// update after the create.
		if spec.HttpTarget.OidcToken != nil {
			audience := spec.HttpTarget.OidcToken.Audience
			if audience == "" {
				audience = spec.HttpTarget.Uri.GetValue()
			}
			httpArgs.OidcToken = &cloudscheduler.JobHttpTargetOidcTokenArgs{
				ServiceAccountEmail: pulumi.String(spec.HttpTarget.OidcToken.ServiceAccountEmail.GetValue()),
				Audience:            pulumi.StringPtr(audience),
			}
		}

		args.HttpTarget = httpArgs
	}

	// Pub/Sub target: publishes a message on schedule. topic_name arrives
	// resolved to the fully qualified projects/{project}/topics/{name} path
	// (the GcpPubSubTopic reference's topic_id output).
	if spec.PubsubTarget != nil {
		pubsubArgs := &cloudscheduler.JobPubsubTargetArgs{
			TopicName: pulumi.String(spec.PubsubTarget.TopicName.GetValue()),
		}

		if spec.PubsubTarget.Data != "" {
			pubsubArgs.Data = pulumi.StringPtr(spec.PubsubTarget.Data)
		}

		if len(spec.PubsubTarget.Attributes) > 0 {
			attrs := pulumi.StringMap{}
			for k, v := range spec.PubsubTarget.Attributes {
				attrs[k] = pulumi.String(v)
			}
			pubsubArgs.Attributes = attrs
		}

		args.PubsubTarget = pubsubArgs
	}

	// App Engine HTTP target.
	if spec.AppEngineHttpTarget != nil {
		aeArgs := &cloudscheduler.JobAppEngineHttpTargetArgs{
			RelativeUri: pulumi.String(spec.AppEngineHttpTarget.RelativeUri),
		}

		if spec.AppEngineHttpTarget.HttpMethod != "" {
			aeArgs.HttpMethod = pulumi.StringPtr(spec.AppEngineHttpTarget.HttpMethod)
		}

		if spec.AppEngineHttpTarget.Body != "" {
			aeArgs.Body = pulumi.StringPtr(spec.AppEngineHttpTarget.Body)
		}

		if len(spec.AppEngineHttpTarget.Headers) > 0 {
			headers := pulumi.StringMap{}
			for k, v := range spec.AppEngineHttpTarget.Headers {
				headers[k] = pulumi.String(v)
			}
			aeArgs.Headers = headers
		}

		if spec.AppEngineHttpTarget.AppEngineRouting != nil {
			routingArgs := &cloudscheduler.JobAppEngineHttpTargetAppEngineRoutingArgs{}
			if spec.AppEngineHttpTarget.AppEngineRouting.Service != "" {
				routingArgs.Service = pulumi.StringPtr(spec.AppEngineHttpTarget.AppEngineRouting.Service)
			}
			if spec.AppEngineHttpTarget.AppEngineRouting.Version != "" {
				routingArgs.Version = pulumi.StringPtr(spec.AppEngineHttpTarget.AppEngineRouting.Version)
			}
			if spec.AppEngineHttpTarget.AppEngineRouting.Instance != "" {
				routingArgs.Instance = pulumi.StringPtr(spec.AppEngineHttpTarget.AppEngineRouting.Instance)
			}
			aeArgs.AppEngineRouting = routingArgs
		}

		args.AppEngineHttpTarget = aeArgs
	}

	// Retry config.
	if spec.RetryConfig != nil {
		retryArgs := &cloudscheduler.JobRetryConfigArgs{}
		if spec.RetryConfig.RetryCount != 0 {
			retryArgs.RetryCount = pulumi.IntPtr(int(spec.RetryConfig.RetryCount))
		}
		if spec.RetryConfig.MaxRetryDuration != "" {
			retryArgs.MaxRetryDuration = pulumi.StringPtr(spec.RetryConfig.MaxRetryDuration)
		}
		if spec.RetryConfig.MinBackoffDuration != "" {
			retryArgs.MinBackoffDuration = pulumi.StringPtr(spec.RetryConfig.MinBackoffDuration)
		}
		if spec.RetryConfig.MaxBackoffDuration != "" {
			retryArgs.MaxBackoffDuration = pulumi.StringPtr(spec.RetryConfig.MaxBackoffDuration)
		}
		if spec.RetryConfig.MaxDoublings != 0 {
			retryArgs.MaxDoublings = pulumi.IntPtr(int(spec.RetryConfig.MaxDoublings))
		}
		args.RetryConfig = retryArgs
	}

	createdJob, err := cloudscheduler.NewJob(ctx, "cloud-scheduler-job", args,
		pulumi.Provider(gcpProvider),
		pulumi.DependsOn([]pulumi.Resource{createdCloudschedulerApi}))
	if err != nil {
		return errors.Wrap(err, "failed to create cloud scheduler job")
	}

	ctx.Export(OpJobId, createdJob.ID())
	ctx.Export(OpJobName, createdJob.Name)
	ctx.Export(OpState, createdJob.State)

	return nil
}
