output "job_definition_arn" {
  description = "The full ARN of the registered revision (name:revision) -- changes on every revision, rolling referencing consumers."
  value       = local.registered_arn
}

output "arn_without_revision" {
  description = "The ARN without the revision suffix, for consumers that track the name's latest ACTIVE revision."
  value       = aws_batch_job_definition.this.arn_prefix
}

output "job_definition_name" {
  description = "The job definition name (metadata.name) revisions register under."
  value       = aws_batch_job_definition.this.name
}

output "revision" {
  description = "The revision number this deployment registered."
  # Read from the ARN, so it waits for the same lookup (registered_revision.tf).
  value = local.registered_arn == null ? null : tonumber(regex("[0-9]+$", local.registered_arn))
}
