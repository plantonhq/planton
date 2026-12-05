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
# refused at plan (main.tf): the module never picks one over the other.
variable "permissions_boundary_arn" {
  description = "The connection's permissions boundary every role this deployment creates must carry; empty when the connection's Access Granting names no roles"
  type        = string
  default     = ""
  nullable    = false
}
