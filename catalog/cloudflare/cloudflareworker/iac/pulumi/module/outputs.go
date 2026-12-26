package module

const (
	// OpScriptName is the exported output containing the Worker's name.
	OpScriptName = "script_name"
	// OpScriptId is the Worker script's id, which in Cloudflare's v5 API equals its name.
	OpScriptId = "script_id"
	// OpAccountId is the Cloudflare account the Worker lives in.
	OpAccountId = "account_id"
	// OpWorkerId is the Worker's immutable Cloudflare id.
	OpWorkerId = "worker_id"
	// OpVersionId is the id of the version the update uploaded.
	OpVersionId = "version_id"
	// OpVersionNumber is the uploaded version's number.
	OpVersionNumber = "version_number"
	// OpDeploymentId is the id of the deployment the update made.
	OpDeploymentId = "deployment_id"
	// OpDeploymentVersions lists that deployment's {version_id, percentage}.
	OpDeploymentVersions = "deployment_versions"
	// OpCustomDomainHostnames lists the custom-domain hostnames attached to the Worker.
	OpCustomDomainHostnames = "custom_domain_hostnames"
	// OpRoutePatterns lists the route patterns mapped to the Worker.
	OpRoutePatterns = "route_patterns"
	// OpCustomDomainIds is hostname → Cloudflare domain id (import half).
	OpCustomDomainIds = "custom_domain_ids"
	// OpRouteIds is list-index → Cloudflare route id (import half).
	OpRouteIds = "route_ids"
	// OpRouteZoneIds is list-index → zone id (the other import half).
	OpRouteZoneIds = "route_zone_ids"
	// OpWorkersDevUrl is the Worker's https://<script>.<subdomain>.workers.dev
	// address, "" when workers.dev is off.
	OpWorkersDevUrl = "workers_dev_url"
)
