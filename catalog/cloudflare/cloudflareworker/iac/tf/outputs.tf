output "script_id" {
  description = "The Worker script's id, which in Cloudflare's v5 API equals its name (the same value as script_name)"
  value       = cloudflare_worker.main.name
}

output "script_name" {
  description = "The Worker's name (the target a service binding, route or custom domain references)"
  value       = cloudflare_worker.main.name
}

output "account_id" {
  description = "The Cloudflare account the Worker lives in"
  value       = cloudflare_worker.main.account_id
}

output "worker_id" {
  description = "The Worker's immutable Cloudflare id"
  value       = cloudflare_worker.main.id
}

output "version_id" {
  description = "The id of the version this apply uploaded"
  value       = cloudflare_worker_version.main.id
}

output "version_number" {
  description = "The uploaded version's number, counting up from 1 per Worker"
  value       = cloudflare_worker_version.main.number
}

output "deployment_id" {
  description = "The id of the deployment this apply made"
  value       = cloudflare_workers_deployment.main.id
}

# "current" is already resolved to the uploaded version's id in the
# deployment's own versions.
output "deployment_versions" {
  description = "The versions the deployment serves and their shares"
  value = [for v in cloudflare_workers_deployment.main.versions : {
    version_id = v.version_id
    percentage = v.percentage
  }]
}

output "custom_domain_hostnames" {
  description = "The custom-domain hostnames attached to this Worker"
  value       = [for cd in cloudflare_workers_custom_domain.main : cd.hostname]
}

output "route_patterns" {
  description = "The route patterns mapped to this Worker"
  value       = [for r in cloudflare_workers_route.main : r.pattern]
}

# Keyed by hostname (the for_each key) so import can address
# cloudflare_workers_custom_domain as {account_id}/{domain_id}.
output "custom_domain_ids" {
  description = "Cloudflare-assigned custom-domain ids, keyed by hostname"
  value       = { for k, cd in cloudflare_workers_custom_domain.main : k => cd.id }
}

# Keyed by the same index string the module uses for for_each so import can
# address cloudflare_workers_route as {zone_id}/{route_id}.
output "route_ids" {
  description = "Cloudflare-assigned route ids, keyed by list index"
  value       = { for k, r in cloudflare_workers_route.main : k => r.id }
}

output "route_zone_ids" {
  description = "Zone id of each route, keyed the same way as route_ids"
  value       = { for k, r in cloudflare_workers_route.main : k => r.zone_id }
}

# "" when workers.dev is off (spec.workers_dev.enabled false) or the account has
# no workers.dev subdomain yet.
output "workers_dev_url" {
  description = "The Worker's https://<script_name>.<account subdomain>.workers.dev address; empty when workers.dev is off"
  value       = local.workers_dev_url
}
