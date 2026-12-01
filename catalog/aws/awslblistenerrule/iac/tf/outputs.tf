output "rule_arn" {
  description = "The ARN of the listener rule."
  value       = aws_lb_listener_rule.this.arn
}

output "priority" {
  description = "The priority AWS assigned to the rule (meaningful when the spec left it unset)."
  value       = tostring(aws_lb_listener_rule.this.priority)
}

output "load_balancer_arn" {
  description = "The ARN of the load balancer the rule's listener belongs to."
  value       = data.aws_lb.this.arn
}

output "load_balancer_dns_name" {
  description = "The load balancer's DNS name -- what an alias record or CNAME for the rule's hostname points at."
  value       = data.aws_lb.this.dns_name
}

output "load_balancer_hosted_zone_id" {
  description = "The Route 53 hosted zone ID of the load balancer's DNS name, for alias records."
  value       = data.aws_lb.this.zone_id
}

output "url" {
  description = "Where a plain browser GET reaches this rule, or empty when no such address exists."
  value       = local.route_url
}
