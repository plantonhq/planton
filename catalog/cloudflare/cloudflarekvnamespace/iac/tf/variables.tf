variable "metadata" {
  description = "Metadata for the resource, including name and labels"
  type = object({
    name    = string
    id      = optional(string)
    org     = optional(string)
    env     = optional(string)
    labels  = optional(map(string))
    tags    = optional(list(string))
    version = optional(object({ id = string, message = string }))
  })
}

variable "spec" {
  description = "Specification for the Cloudflare Workers KV namespace"
  type = object({
    # Human-readable name (title) for the KV namespace.
    namespace_name = string

    # Cloudflare account ID (32 hex characters) that owns the namespace.
    account_id = string

    # (Optional) Data-residency jurisdiction: "eu", "us" or "fedramp".
    # Fixed at creation; a change replaces the namespace.
    jurisdiction = optional(string)

    # (Optional) "instant" for a KV Instant namespace; empty for classic.
    # Fixed at creation; a change replaces the namespace.
    mode = optional(string)
  })
}
