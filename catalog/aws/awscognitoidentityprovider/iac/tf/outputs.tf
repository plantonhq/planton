output "provider_name" {
  description = "The name of the identity provider as registered in the User Pool."
  value       = local.identity_provider.provider_name
}

output "provider_type" {
  description = "The type of the identity provider."
  value       = local.identity_provider.provider_type
}

output "user_pool_id" {
  description = "The user pool this provider is attached to (resolved from the spec reference) -- AWS keys providers by the (pool id, provider name) pair"
  value       = local.identity_provider.user_pool_id
}
