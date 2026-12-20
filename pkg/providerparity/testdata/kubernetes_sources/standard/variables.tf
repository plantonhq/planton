variable "metadata" {
  type = object({
    name = string
    id   = optional(string, "")
  })
}

variable "spec" {
  type = object({
    namespace     = string
    chart_version = optional(string)
  })
}
