# The connection's permissions boundary: the managed policy every IAM role a
# deployment creates must carry when its connection's Access Granting names
# roles. The connection's identity may then create a role only with this
# boundary, and the boundary caps the role at what the allowed managed
# policies grant.
#
# Planton delivers it from the AWS provider config's permissions_boundary_arn
# as TF_VAR_permissions_boundary_arn -- the same value the Pulumi module reads
# from the provider config. Empty (the default) when the connection names no
# roles: the role then carries only the boundary its own spec chooses, if any.
# A spec that chooses its own boundary under a connection that names one is
# refused at plan (main.tf): the module never picks one over the other --
# unless the spec's boundary is one this deployment accepts (below).
variable "permissions_boundary_arn" {
  description = "The connection's permissions boundary every role this deployment creates must carry; empty when the connection's Access Granting names no roles"
  type        = string
  default     = ""
  nullable    = false
}

# The other managed policies a role may carry as its own permissions boundary
# under this deployment: the cluster add-on boundary, set when the connection
# turns on Cluster add-on permissions. A spec whose permissions_boundary is one
# of them keeps it, matched exactly; any other spec boundary follows the rule
# above.
#
# Planton delivers it from the AWS provider config's
# accepted_permissions_boundary_arns as TF_VAR_accepted_permissions_boundary_arns
# (a JSON list) -- the same list the Pulumi module reads from the provider
# config. Empty (the default) otherwise.
variable "accepted_permissions_boundary_arns" {
  description = "Other boundaries a role may carry as its own permissions_boundary under this deployment (the cluster add-on boundary); empty unless the connection turns on Cluster add-on permissions"
  type        = list(string)
  default     = []
  nullable    = false
}
