# Azure Cognitive Deployment -- Operational Guide

Judgment that saves real time when running model deployments. The field reference lives in the API Explorer; this is the operational layer above it.

## Know which SKUs cost money while idle

`Standard`, `GlobalStandard`, `DataZoneStandard` and the Batch variants bill per token -- an idle deployment costs nothing and `capacity` is only a rate limit. The `ProvisionedManaged` variants are the opposite: reserved PTU capacity billed continuously from the moment the deployment exists, whether or not anything calls it. A forgotten provisioned deployment is a standing bill; a forgotten standard one is free.

## Quota errors are requests, not defects

Every deployment draws tokens-per-minute quota from a per-subscription, per-region pool. When ARM rejects a create or a capacity bump with an insufficient-quota error, the fix is a quota increase request (portal -> the account -> Quotas) or a smaller capacity -- nothing in the manifest is wrong. GlobalStandard usually has the most headroom.

## Model names age out before they retire

Azure closes models to NEW deployments while existing ones keep running: a model whose catalog lifecycle reads "Deprecating" is rejected at create with `ServiceModelDeprecating` -- months before its final retirement date. Presence in the model catalog is NOT deployability; the lifecycle field is the gate. When a create fails this way, nothing in your manifest is structurally wrong -- pick a current model:

```shell
az cognitiveservices model list -l <region> \
  --query "[?model.lifecycleStatus=='GenerallyAvailable'].model.name" -o tsv | sort -u
```

## The deployment name is your API contract

Applications pass the DEPLOYMENT name -- not the model name -- when calling the endpoint. Renaming a deployment replaces the ARM object and breaks every caller. Name deployments after their role ("chat", "embeddings"), keep the role stable, and change the model behind it freely (model version updates in place; model name is a new deployment by design).

## Decide the version policy explicitly

The version has one owner, Azure or your manifest.

- **Leave `model.version` unset and Azure owns it.** The model's current default deploys, and by default Azure upgrades it within two weeks of a new default. Plans never propose a change to the version, and the `model_version` output says which one runs. Right for staying current, wrong for reproducibility. After Azure upgrades the model, a drift check reports the new version until your next deploy, because the model really did change.
- **Set `model.version` and your manifest owns it.** Changing it upgrades the deployment in place. Then say what happens when Azure retires that version:
  - `ONCE_CURRENT_VERSION_EXPIRED` keeps your version until it retires, then moves to the current default and keeps serving. The next plan shows the difference, which is your signal to choose a new version.
  - `NO_AUTO_UPGRADE` never moves it. The deployment **stops working** on the retirement date, so watch Azure's retirement calendar.

A pinned version with `ONCE_NEW_DEFAULT_VERSION_AVAILABLE`, or with the option left out (which means the same), is refused: Azure would move the version and every later plan would propose the old one. Removing a pin keeps the version that is running.

## The content-filter policy is a name-coupled contract

`raiPolicyName` selects an account-level policy by NAME. Deleting or renaming that policy on the account strands the deployments that selected it. Define policies and deployments in specs that change together, and treat policy names as an interface.
