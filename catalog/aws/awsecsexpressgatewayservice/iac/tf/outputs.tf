locals {
  # AWS reports one ingress path per service: its address and who can reach it.
  ingress_path = try(aws_ecs_express_gateway_service.this.ingress_paths[0], null)
}

output "endpoint" {
  description = "The service's HTTPS address, https://<id>.ecs.<region>.on.aws."
  value       = local.ingress_path == null ? "" : local.ingress_path.endpoint
}

output "ingress_access_type" {
  description = "Who can reach the address: PUBLIC or PRIVATE."
  value       = local.ingress_path == null ? "" : local.ingress_path.access_type
}

output "service_arn" {
  description = "The ARN of the Express service."
  value       = aws_ecs_express_gateway_service.this.service_arn
}

output "service_name" {
  description = "The service's name, the ECS API's join key together with the cluster."
  value       = aws_ecs_express_gateway_service.this.service_name
}

output "service_revision_arn" {
  description = "The ARN of the service revision currently deployed; it changes with every update."
  value       = aws_ecs_express_gateway_service.this.service_revision_arn
}

output "cluster" {
  description = "The cluster the service runs in, as AWS reports it."
  value       = aws_ecs_express_gateway_service.this.cluster
}
