locals {
  # Resource-identity tags, matching the Pulumi module key-for-key.
  aws_tags = {
    "Name"                     = var.metadata.name
    "planton.ai/resource"      = "true"
    "planton.ai/organization"  = var.metadata.org
    "planton.ai/environment"   = var.metadata.env
    "planton.ai/resource-kind" = "AwsLbListenerRule"
    "planton.ai/resource-id"   = var.metadata.id
  }
}

# route_url: where a plain browser GET reaches this rule, or "" when no such
# address exists -- an address that does not reach the rule is never
# written. Rule-for-rule identical to the Pulumi module's routeAddress
# (iac/pulumi/module/route_address.go), whose table test is the contract
# both engines are held to.
locals {
  route_listener_protocol = data.aws_lb_listener.this.protocol
  route_listener_port     = data.aws_lb_listener.this.port
  route_lb_dns_name       = data.aws_lb.this.dns_name

  # Only host and path conditions can be carried by an address; a header,
  # method, query-string or source-IP condition cannot be counted on.
  route_expressible  = alltrue([for c in var.spec.conditions : c.host_header != null || c.path_pattern != null])
  route_host_header  = try([for c in var.spec.conditions : c.host_header if c.host_header != null][0], null)
  route_path_pattern = try([for c in var.spec.conditions : c.path_pattern if c.path_pattern != null][0], null)

  route_scheme       = lookup({ HTTP = "http", HTTPS = "https" }, upper(local.route_listener_protocol), "")
  route_default_port = local.route_scheme == "https" ? 443 : 80

  # The first host without a wildcard; with no host condition, the load
  # balancer's own name on HTTP only (no certificate covers that name).
  route_host = (
    local.route_host_header != null
    ? try([for v in local.route_host_header.values : v if v != "" && length(regexall("[*?]", v)) == 0][0], "")
    : (local.route_scheme == "http" ? local.route_lb_dns_name : "")
  )

  # The first path pattern as [literal prefix, the rest from the first
  # wildcard]. Reachable only when the rest is nothing or only "*" and the
  # prefix is empty or starts with "/"; a root prefix writes no path.
  route_path_parts = (
    local.route_path_pattern == null ? null
    : (length(local.route_path_pattern.values) == 0 ? null : regex("^([^*?]*)(.*)$", local.route_path_pattern.values[0]))
  )
  route_path_reachable = (
    local.route_path_pattern == null
    || (
      local.route_path_parts != null
      && length(regexall("^\\**$", try(local.route_path_parts[1], "x"))) > 0
      && (try(local.route_path_parts[0], "") == "" || startswith(try(local.route_path_parts[0], ""), "/"))
    )
  )
  route_path = local.route_path_parts == null || contains(["", "/"], try(local.route_path_parts[0], "")) ? "" : local.route_path_parts[0]

  route_port_suffix = local.route_listener_port != local.route_default_port ? ":${local.route_listener_port}" : ""

  route_url = (
    local.route_expressible && local.route_scheme != "" && local.route_host != "" && local.route_path_reachable
    ? "${local.route_scheme}://${local.route_host}${local.route_port_suffix}${local.route_path}"
    : ""
  )
}
