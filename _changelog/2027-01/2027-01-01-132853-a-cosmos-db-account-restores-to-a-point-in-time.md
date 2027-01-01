# A Cosmos DB account restores to a point in time

**Area:** the AzureCosmosdbAccount kind's permission manifest and its live lanes
**Who it is for:** anyone who recovers an Azure Cosmos DB account by declaring a new one with `create_mode: RESTORE`, the way the kind offers

An account declared as a restore of another account's continuous backup passed its preview and was refused by Azure five seconds into the apply (`LinkedAuthorizationFailed`). Azure checks the caller's right to restore on the source's restorable account, `/subscriptions/<id>/providers/Microsoft.DocumentDB/locations/<region>/restorableDatabaseAccounts/<instance id>`: a linked scope under the subscription, outside every resource group. The grant Planton renders held no action there.

- **The manifest gains RestoreFromContinuousBackup:** `Microsoft.DocumentDB/locations/restorableDatabaseAccounts/read` and `…/restore/action`, under the `restore` field's condition. A connection's grant renders every entry of the kinds it covers, conditional ones included, at the subscription, so no new scope was needed. It is the pair Azure's built-in CosmosRestoreOperator holds.
- **Proven** on both engines by a new live scenario (`e2e/scenarios/restore.yaml`), with an identity holding exactly the manifest:
  - a serverless, continuous-backup source with a database and a container deploys as the scenario's extra fixtures;
  - a setup script reads the source's restorable account id and waits for Azure's latest restorable moment to pass the container's creation;
  - the restore applies, then is destroyed with its source.

  OpenTofu by `make e2e-prove` (the group is now `proven`), Pulumi by its lane.
- **The kind's refresh check is armed:** a refresh right after each apply must find nothing changed. A restored account keeps the tags the module sends, Planton's identity tag among them, so it never reads as its source.

**What changes for an existing connection:** its grant already includes the two actions when it covers the kind; its role in Azure gains them when the connection's setup runs again.

A restore brings back the data, the containers' keys, indexing, time to live and throughput, and keeps the source's backup policy. It does not bring back the source's network rules, data-plane role assignments, extra regions, keys or identity: declare those on the new account.
