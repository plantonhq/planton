# The ElastiCache RBAC user is a leaf of the RBAC graph: user groups
# reference it by id, and caches reference the groups -- so credential
# material lives here, membership lives on the group, and the cache
# itself never changes when access is granted or revoked.
#
# Create-only in AWS: user_id (metadata.name), user_name, and engine.
# The access string and the authentication mode update in place.
resource "aws_elasticache_user" "this" {
  user_id = local.user_id

  # user_name is what clients present in AUTH; it is NOT unique per user
  # (AWS unions credentials of same-named users), which is why it is a
  # spec field instead of reusing metadata.name.
  user_name     = var.spec.user_name
  engine        = var.spec.engine
  access_string = local.stored_access_string

  # A user without a password travels on the flat no_password_required
  # argument, never on the authentication_mode block: AWS reports the type
  # back as "no-password", which the block's own input vocabulary does not
  # contain, so the block would show a change on every plan. The argument is
  # never read back. The price is that a password added outside Planton to
  # such a user does not show as a change.
  no_password_required = local.no_password_required

  # Passwords are only present for the "password" type; CEL guarantees the
  # other types carry none, so an empty list becomes null and AWS sees no
  # password material at all.
  dynamic "authentication_mode" {
    for_each = local.no_password_required ? [] : [var.spec.authentication_mode]
    content {
      type      = authentication_mode.value.type
      passwords = length(authentication_mode.value.passwords) > 0 ? authentication_mode.value.passwords : null
    }
  }

  tags = local.aws_tags
}
