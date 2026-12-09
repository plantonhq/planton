variable "metadata" {
  description = "Catalog object metadata"
  type = object({
    name        = string
    id          = optional(string, "")
    org         = optional(string, "")
    env         = optional(string, "")
    labels      = optional(map(string), {})
    annotations = optional(map(string), {})
    tags        = optional(list(string), [])
  })
}

variable "spec" {
  description = "CloudflareSecretsStore specification"
  type = object({
    account_id = string
    name       = string

    # (Optional) Cascade-delete the store's secrets on destroy. Sent only
    # when set (null keeps the provider default, false). Create-only.
    force = optional(bool)
  })
}
