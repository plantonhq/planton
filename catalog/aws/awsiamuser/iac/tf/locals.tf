locals {
  # Resource-identity tags, matching the Pulumi module key-for-key.
  aws_tags = {
    "Name"             = var.spec.user_name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsIamUser"
    "planton.dev/id"   = var.metadata.id
  }

  # inline_policies is free-form JSON (map<string, google.protobuf.Struct>), typed `any` in
  # variables.tf because its entries have heterogeneous shapes. Encode each policy document to a
  # JSON string here so the result is a homogeneous map(string): aws_iam_user_policy.for_each
  # accepts a map/set, and converting a heterogeneous object to a map would otherwise fail with
  # "all map elements must have the same type".
  inline_policies_json = {
    for k, v in var.spec.inline_policies : k => jsonencode(v)
  }
}
