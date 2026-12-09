package module

import (
	"github.com/pkg/errors"
	cloudflarequeuev1alpha1 "github.com/plantonhq/planton/catalog/cloudflare/cloudflarequeue/v1alpha1"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk"
	cfqueue "github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/queue"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/queueconsumer"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/shared"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// queue provisions the Cloudflare Queue and (when configured) its single consumer.
func queue(
	ctx *pulumi.Context,
	locals *Locals,
	cloudflareProvider *cloudflaresdk.Provider,
) error {
	spec := locals.CloudflareQueue.Spec

	queueArgs := &cfqueue.QueueArgs{
		AccountId: pulumi.String(spec.AccountId),
		QueueName: pulumi.String(spec.QueueName),
	}

	// Create-only residency choice; empty means unset and is not sent.
	if spec.Jurisdiction != "" {
		queueArgs.Jurisdiction = pulumi.String(spec.Jurisdiction)
	}

	if s := spec.Settings; s != nil {
		settingsArgs := &cfqueue.QueueSettingsArgs{
			DeliveryPaused: pulumi.Bool(s.DeliveryPaused),
		}
		if s.DeliveryDelay > 0 {
			settingsArgs.DeliveryDelay = pulumi.Float64(float64(s.DeliveryDelay))
		}
		if s.MessageRetentionPeriod > 0 {
			settingsArgs.MessageRetentionPeriod = pulumi.Float64(float64(s.MessageRetentionPeriod))
		}
		queueArgs.Settings = settingsArgs
	}

	createdQueue, err := cfqueue.NewQueue(
		ctx,
		"queue",
		queueArgs,
		pulumi.Provider(cloudflareProvider),
	)
	if err != nil {
		return errors.Wrap(err, "failed to create cloudflare queue")
	}

	if c := spec.Consumer; c != nil {
		consumerType := c.Type.String()
		consumerArgs := &queueconsumer.QueueConsumerArgs{
			AccountId: pulumi.String(spec.AccountId),
			QueueId:   createdQueue.QueueId,
			Type:      pulumi.String(consumerType),
		}
		if consumerType == "worker" && c.ScriptName != nil && c.ScriptName.GetValue() != "" {
			consumerArgs.ScriptName = pulumi.String(c.ScriptName.GetValue())
		}
		if c.DeadLetterQueue != nil && c.DeadLetterQueue.GetValue() != "" {
			consumerArgs.DeadLetterQueue = pulumi.String(c.DeadLetterQueue.GetValue())
		}
		if cs := c.Settings; cs != nil {
			consumerArgs.Settings = buildConsumerSettings(cs, consumerType)
		}

		if _, err := queueconsumer.NewQueueConsumer(
			ctx,
			"queue-consumer",
			consumerArgs,
			pulumi.Provider(cloudflareProvider),
			pulumi.Parent(createdQueue),
		); err != nil {
			return errors.Wrap(err, "failed to create cloudflare queue consumer")
		}
	}

	ctx.Export(OpQueueId, createdQueue.QueueId)
	ctx.Export(OpQueueName, createdQueue.QueueName)
	ctx.Export(OpCreatedOn, createdQueue.CreatedOn)
	ctx.Export(OpModifiedOn, createdQueue.ModifiedOn)

	return nil
}

// buildConsumerSettings maps consumer settings, gating type-restricted fields:
// max_concurrency / max_wait_time_ms apply only to worker consumers, while
// visibility_timeout_ms applies only to http_pull consumers.
func buildConsumerSettings(
	cs *cloudflarequeuev1alpha1.CloudflareQueueConsumerSettings,
	consumerType string,
) *shared.QueueConsumerSettingsArgs {
	args := &shared.QueueConsumerSettingsArgs{}
	if cs.BatchSize > 0 {
		args.BatchSize = pulumi.Float64(float64(cs.BatchSize))
	}
	if cs.MaxRetries > 0 {
		args.MaxRetries = pulumi.Float64(float64(cs.MaxRetries))
	}
	if cs.RetryDelay > 0 {
		args.RetryDelay = pulumi.Float64(float64(cs.RetryDelay))
	}
	if consumerType == "worker" {
		if cs.MaxConcurrency > 0 {
			args.MaxConcurrency = pulumi.Float64(float64(cs.MaxConcurrency))
		}
		if cs.MaxWaitTimeMs > 0 {
			args.MaxWaitTimeMs = pulumi.Float64(float64(cs.MaxWaitTimeMs))
		}
	}
	if consumerType == "http_pull" && cs.VisibilityTimeoutMs > 0 {
		args.VisibilityTimeoutMs = pulumi.Float64(float64(cs.VisibilityTimeoutMs))
	}
	return args
}
