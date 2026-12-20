variable "spec" {
  type = object({
    repo    = string
    chart   = string
    version = string
  })
}
