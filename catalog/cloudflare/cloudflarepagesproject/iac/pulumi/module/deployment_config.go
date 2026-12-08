package module

import (
	cloudflarepagesprojectv1alpha1 "github.com/plantonhq/planton/catalog/cloudflare/cloudflarepagesproject/v1alpha1"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/pagesproject"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// deploymentConfigs builds the preview + production deployment configs. Preview
// and production share the same proto shape but are distinct Pulumi types, so we
// build each side explicitly.
func deploymentConfigs(dc *cloudflarepagesprojectv1alpha1.CloudflarePagesDeploymentConfigs) pagesproject.PagesProjectDeploymentConfigsPtrInput {
	if dc == nil {
		return nil
	}
	// Cloudflare treats preview and production as a paired configuration and
	// rejects inconsistent environments (e.g. fail_open must match). When only one
	// environment is supplied we mirror it to both so a single config "just works".
	previewSrc, productionSrc := dc.Preview, dc.Production
	if previewSrc == nil {
		previewSrc = productionSrc
	}
	if productionSrc == nil {
		productionSrc = previewSrc
	}
	if previewSrc == nil && productionSrc == nil {
		return nil
	}
	return &pagesproject.PagesProjectDeploymentConfigsArgs{
		Preview:    previewConfig(previewSrc),
		Production: productionConfig(productionSrc),
	}
}

func productionConfig(c *cloudflarepagesprojectv1alpha1.CloudflarePagesDeploymentConfig) pagesproject.PagesProjectDeploymentConfigsProductionPtrInput {
	args := &pagesproject.PagesProjectDeploymentConfigsProductionArgs{}
	if c.CompatibilityDate != "" {
		args.CompatibilityDate = pulumi.String(c.CompatibilityDate)
	}
	if len(c.CompatibilityFlags) > 0 {
		args.CompatibilityFlags = pulumi.ToStringArray(c.CompatibilityFlags)
	}
	if c.AlwaysUseLatestCompatibilityDate {
		args.AlwaysUseLatestCompatibilityDate = pulumi.Bool(true)
	}
	if c.BuildImageMajorVersion > 0 {
		args.BuildImageMajorVersion = pulumi.Int(int(c.BuildImageMajorVersion))
	}
	if c.FailOpen {
		args.FailOpen = pulumi.Bool(true)
	}
	if c.UsageModel != "" {
		args.UsageModel = pulumi.String(c.UsageModel)
	}
	if c.Limits != nil && c.Limits.CpuMs > 0 {
		args.Limits = &pagesproject.PagesProjectDeploymentConfigsProductionLimitsArgs{CpuMs: pulumi.Int(int(c.Limits.CpuMs))}
	}
	if c.Placement != nil && c.Placement.Mode != "" {
		args.Placement = &pagesproject.PagesProjectDeploymentConfigsProductionPlacementArgs{Mode: pulumi.String(c.Placement.Mode)}
	}
	if env := productionEnvVars(c); len(env) > 0 {
		args.EnvVars = env
	}
	if len(c.KvNamespaces) > 0 {
		m := pagesproject.PagesProjectDeploymentConfigsProductionKvNamespacesMap{}
		for _, b := range c.KvNamespaces {
			m[b.Name] = pagesproject.PagesProjectDeploymentConfigsProductionKvNamespacesArgs{NamespaceId: pulumi.String(b.NamespaceId.GetValue())}
		}
		args.KvNamespaces = m
	}
	if len(c.D1Databases) > 0 {
		m := pagesproject.PagesProjectDeploymentConfigsProductionD1DatabasesMap{}
		for _, b := range c.D1Databases {
			m[b.Name] = pagesproject.PagesProjectDeploymentConfigsProductionD1DatabasesArgs{Id: pulumi.String(b.DatabaseId.GetValue())}
		}
		args.D1Databases = m
	}
	if len(c.R2Buckets) > 0 {
		m := pagesproject.PagesProjectDeploymentConfigsProductionR2BucketsMap{}
		for _, b := range c.R2Buckets {
			r2 := pagesproject.PagesProjectDeploymentConfigsProductionR2BucketsArgs{Name: pulumi.String(b.BucketName.GetValue())}
			if b.Jurisdiction != "" {
				r2.Jurisdiction = pulumi.String(b.Jurisdiction)
			}
			m[b.Name] = r2
		}
		args.R2Buckets = m
	}
	if len(c.QueueProducers) > 0 {
		m := pagesproject.PagesProjectDeploymentConfigsProductionQueueProducersMap{}
		for _, b := range c.QueueProducers {
			m[b.Name] = pagesproject.PagesProjectDeploymentConfigsProductionQueueProducersArgs{Name: pulumi.String(b.QueueName.GetValue())}
		}
		args.QueueProducers = m
	}
	if len(c.HyperdriveBindings) > 0 {
		m := pagesproject.PagesProjectDeploymentConfigsProductionHyperdriveBindingsMap{}
		for _, b := range c.HyperdriveBindings {
			m[b.Name] = pagesproject.PagesProjectDeploymentConfigsProductionHyperdriveBindingsArgs{Id: pulumi.String(b.ConfigId.GetValue())}
		}
		args.HyperdriveBindings = m
	}
	if len(c.Services) > 0 {
		m := pagesproject.PagesProjectDeploymentConfigsProductionServicesMap{}
		for _, b := range c.Services {
			svc := pagesproject.PagesProjectDeploymentConfigsProductionServicesArgs{Service: pulumi.String(b.Service.GetValue())}
			if b.Entrypoint != "" {
				svc.Entrypoint = pulumi.String(b.Entrypoint)
			}
			if b.Environment != "" {
				svc.Environment = pulumi.String(b.Environment)
			}
			m[b.Name] = svc
		}
		args.Services = m
	}
	if len(c.DurableObjectNamespaces) > 0 {
		m := pagesproject.PagesProjectDeploymentConfigsProductionDurableObjectNamespacesMap{}
		for _, b := range c.DurableObjectNamespaces {
			m[b.Name] = pagesproject.PagesProjectDeploymentConfigsProductionDurableObjectNamespacesArgs{NamespaceId: pulumi.String(b.NamespaceId)}
		}
		args.DurableObjectNamespaces = m
	}
	if len(c.AnalyticsEngineDatasets) > 0 {
		m := pagesproject.PagesProjectDeploymentConfigsProductionAnalyticsEngineDatasetsMap{}
		for _, b := range c.AnalyticsEngineDatasets {
			m[b.Name] = pagesproject.PagesProjectDeploymentConfigsProductionAnalyticsEngineDatasetsArgs{Dataset: pulumi.String(b.Dataset)}
		}
		args.AnalyticsEngineDatasets = m
	}
	if len(c.VectorizeBindings) > 0 {
		m := pagesproject.PagesProjectDeploymentConfigsProductionVectorizeBindingsMap{}
		for _, b := range c.VectorizeBindings {
			m[b.Name] = pagesproject.PagesProjectDeploymentConfigsProductionVectorizeBindingsArgs{IndexName: pulumi.String(b.IndexName)}
		}
		args.VectorizeBindings = m
	}
	if len(c.AiBindings) > 0 {
		m := pagesproject.PagesProjectDeploymentConfigsProductionAiBindingsMap{}
		for _, b := range c.AiBindings {
			m[b.Name] = pagesproject.PagesProjectDeploymentConfigsProductionAiBindingsArgs{ProjectId: pulumi.String(b.ProjectId)}
		}
		args.AiBindings = m
	}
	if len(c.MtlsCertificates) > 0 {
		m := pagesproject.PagesProjectDeploymentConfigsProductionMtlsCertificatesMap{}
		for _, b := range c.MtlsCertificates {
			m[b.Name] = pagesproject.PagesProjectDeploymentConfigsProductionMtlsCertificatesArgs{CertificateId: pulumi.String(b.CertificateId)}
		}
		args.MtlsCertificates = m
	}
	if len(c.Browsers) > 0 {
		m := pagesproject.PagesProjectDeploymentConfigsProductionBrowsersMap{}
		for _, b := range c.Browsers {
			m[b.Name] = pagesproject.PagesProjectDeploymentConfigsProductionBrowsersArgs{}
		}
		args.Browsers = m
	}
	return args
}

func productionEnvVars(c *cloudflarepagesprojectv1alpha1.CloudflarePagesDeploymentConfig) pagesproject.PagesProjectDeploymentConfigsProductionEnvVarsMap {
	m := pagesproject.PagesProjectDeploymentConfigsProductionEnvVarsMap{}
	for k, v := range c.Vars {
		m[k] = pagesproject.PagesProjectDeploymentConfigsProductionEnvVarsArgs{Type: pulumi.String("plain_text"), Value: pulumi.String(v)}
	}
	for _, s := range c.Secrets {
		m[s.Name] = pagesproject.PagesProjectDeploymentConfigsProductionEnvVarsArgs{Type: pulumi.String("secret_text"), Value: pulumi.String(s.Value.GetValue())}
	}
	return m
}

func previewConfig(c *cloudflarepagesprojectv1alpha1.CloudflarePagesDeploymentConfig) pagesproject.PagesProjectDeploymentConfigsPreviewPtrInput {
	args := &pagesproject.PagesProjectDeploymentConfigsPreviewArgs{}
	if c.CompatibilityDate != "" {
		args.CompatibilityDate = pulumi.String(c.CompatibilityDate)
	}
	if len(c.CompatibilityFlags) > 0 {
		args.CompatibilityFlags = pulumi.ToStringArray(c.CompatibilityFlags)
	}
	if c.AlwaysUseLatestCompatibilityDate {
		args.AlwaysUseLatestCompatibilityDate = pulumi.Bool(true)
	}
	if c.BuildImageMajorVersion > 0 {
		args.BuildImageMajorVersion = pulumi.Int(int(c.BuildImageMajorVersion))
	}
	if c.FailOpen {
		args.FailOpen = pulumi.Bool(true)
	}
	if c.UsageModel != "" {
		args.UsageModel = pulumi.String(c.UsageModel)
	}
	if c.Limits != nil && c.Limits.CpuMs > 0 {
		args.Limits = &pagesproject.PagesProjectDeploymentConfigsPreviewLimitsArgs{CpuMs: pulumi.Int(int(c.Limits.CpuMs))}
	}
	if c.Placement != nil && c.Placement.Mode != "" {
		args.Placement = &pagesproject.PagesProjectDeploymentConfigsPreviewPlacementArgs{Mode: pulumi.String(c.Placement.Mode)}
	}
	if env := previewEnvVars(c); len(env) > 0 {
		args.EnvVars = env
	}
	if len(c.KvNamespaces) > 0 {
		m := pagesproject.PagesProjectDeploymentConfigsPreviewKvNamespacesMap{}
		for _, b := range c.KvNamespaces {
			m[b.Name] = pagesproject.PagesProjectDeploymentConfigsPreviewKvNamespacesArgs{NamespaceId: pulumi.String(b.NamespaceId.GetValue())}
		}
		args.KvNamespaces = m
	}
	if len(c.D1Databases) > 0 {
		m := pagesproject.PagesProjectDeploymentConfigsPreviewD1DatabasesMap{}
		for _, b := range c.D1Databases {
			m[b.Name] = pagesproject.PagesProjectDeploymentConfigsPreviewD1DatabasesArgs{Id: pulumi.String(b.DatabaseId.GetValue())}
		}
		args.D1Databases = m
	}
	if len(c.R2Buckets) > 0 {
		m := pagesproject.PagesProjectDeploymentConfigsPreviewR2BucketsMap{}
		for _, b := range c.R2Buckets {
			r2 := pagesproject.PagesProjectDeploymentConfigsPreviewR2BucketsArgs{Name: pulumi.String(b.BucketName.GetValue())}
			if b.Jurisdiction != "" {
				r2.Jurisdiction = pulumi.String(b.Jurisdiction)
			}
			m[b.Name] = r2
		}
		args.R2Buckets = m
	}
	if len(c.QueueProducers) > 0 {
		m := pagesproject.PagesProjectDeploymentConfigsPreviewQueueProducersMap{}
		for _, b := range c.QueueProducers {
			m[b.Name] = pagesproject.PagesProjectDeploymentConfigsPreviewQueueProducersArgs{Name: pulumi.String(b.QueueName.GetValue())}
		}
		args.QueueProducers = m
	}
	if len(c.HyperdriveBindings) > 0 {
		m := pagesproject.PagesProjectDeploymentConfigsPreviewHyperdriveBindingsMap{}
		for _, b := range c.HyperdriveBindings {
			m[b.Name] = pagesproject.PagesProjectDeploymentConfigsPreviewHyperdriveBindingsArgs{Id: pulumi.String(b.ConfigId.GetValue())}
		}
		args.HyperdriveBindings = m
	}
	if len(c.Services) > 0 {
		m := pagesproject.PagesProjectDeploymentConfigsPreviewServicesMap{}
		for _, b := range c.Services {
			svc := pagesproject.PagesProjectDeploymentConfigsPreviewServicesArgs{Service: pulumi.String(b.Service.GetValue())}
			if b.Entrypoint != "" {
				svc.Entrypoint = pulumi.String(b.Entrypoint)
			}
			if b.Environment != "" {
				svc.Environment = pulumi.String(b.Environment)
			}
			m[b.Name] = svc
		}
		args.Services = m
	}
	if len(c.DurableObjectNamespaces) > 0 {
		m := pagesproject.PagesProjectDeploymentConfigsPreviewDurableObjectNamespacesMap{}
		for _, b := range c.DurableObjectNamespaces {
			m[b.Name] = pagesproject.PagesProjectDeploymentConfigsPreviewDurableObjectNamespacesArgs{NamespaceId: pulumi.String(b.NamespaceId)}
		}
		args.DurableObjectNamespaces = m
	}
	if len(c.AnalyticsEngineDatasets) > 0 {
		m := pagesproject.PagesProjectDeploymentConfigsPreviewAnalyticsEngineDatasetsMap{}
		for _, b := range c.AnalyticsEngineDatasets {
			m[b.Name] = pagesproject.PagesProjectDeploymentConfigsPreviewAnalyticsEngineDatasetsArgs{Dataset: pulumi.String(b.Dataset)}
		}
		args.AnalyticsEngineDatasets = m
	}
	if len(c.VectorizeBindings) > 0 {
		m := pagesproject.PagesProjectDeploymentConfigsPreviewVectorizeBindingsMap{}
		for _, b := range c.VectorizeBindings {
			m[b.Name] = pagesproject.PagesProjectDeploymentConfigsPreviewVectorizeBindingsArgs{IndexName: pulumi.String(b.IndexName)}
		}
		args.VectorizeBindings = m
	}
	if len(c.AiBindings) > 0 {
		m := pagesproject.PagesProjectDeploymentConfigsPreviewAiBindingsMap{}
		for _, b := range c.AiBindings {
			m[b.Name] = pagesproject.PagesProjectDeploymentConfigsPreviewAiBindingsArgs{ProjectId: pulumi.String(b.ProjectId)}
		}
		args.AiBindings = m
	}
	if len(c.MtlsCertificates) > 0 {
		m := pagesproject.PagesProjectDeploymentConfigsPreviewMtlsCertificatesMap{}
		for _, b := range c.MtlsCertificates {
			m[b.Name] = pagesproject.PagesProjectDeploymentConfigsPreviewMtlsCertificatesArgs{CertificateId: pulumi.String(b.CertificateId)}
		}
		args.MtlsCertificates = m
	}
	if len(c.Browsers) > 0 {
		m := pagesproject.PagesProjectDeploymentConfigsPreviewBrowsersMap{}
		for _, b := range c.Browsers {
			m[b.Name] = pagesproject.PagesProjectDeploymentConfigsPreviewBrowsersArgs{}
		}
		args.Browsers = m
	}
	return args
}

func previewEnvVars(c *cloudflarepagesprojectv1alpha1.CloudflarePagesDeploymentConfig) pagesproject.PagesProjectDeploymentConfigsPreviewEnvVarsMap {
	m := pagesproject.PagesProjectDeploymentConfigsPreviewEnvVarsMap{}
	for k, v := range c.Vars {
		m[k] = pagesproject.PagesProjectDeploymentConfigsPreviewEnvVarsArgs{Type: pulumi.String("plain_text"), Value: pulumi.String(v)}
	}
	for _, s := range c.Secrets {
		m[s.Name] = pagesproject.PagesProjectDeploymentConfigsPreviewEnvVarsArgs{Type: pulumi.String("secret_text"), Value: pulumi.String(s.Value.GetValue())}
	}
	return m
}
