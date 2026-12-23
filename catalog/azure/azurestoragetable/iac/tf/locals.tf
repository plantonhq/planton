locals {
  # The account name, parsed from the resolved account ARM ID for the
  # output -- consumers frequently need the account/table name
  # pair, and this saves them a second reference. The named-group regex
  # fails the plan loudly if the ID is not a storage-account ARM ID.
  storage_account_name = regex("/storageAccounts/(?P<name>[^/]+)$", var.spec.storage_account_id)["name"]

  # Azure returns a policy's times with seven decimal places
  # ("2026-07-01T00:00:00.0000000Z") and the provider compares them as text,
  # so any other spelling of the same moment would show as a change on every
  # plan. Each time the spec carries is keyed to Azure's spelling of it; the
  # spec's rule guarantees UTC with an optional fraction.
  policy_times = {
    for time in distinct(flatten([
      for acl in var.spec.acls : [
        for policy in acl.access_policies : [policy.start, policy.expiry]
      ]
    ])) :
    time => format("%s.%sZ",
      substr(time, 0, 19),
      substr("${try(regex("\\.(\\d+)Z$", time)[0], "")}0000000", 0, 7)
    )
  }
}
