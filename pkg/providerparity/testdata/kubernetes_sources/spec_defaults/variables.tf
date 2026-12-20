variable "spec" {
  type = object({
    chart_version = optional(string)
    app_version   = optional(string, "2.0.0")
  })
}
