# Replica Set

The production MongoDB shape: three members with automated failover spread across zones, a disruption budget, required TLS and an application user. Applications connect at the `connection_uri` output, which carries `?replicaSet=rs0` so drivers follow failovers.

## When to Use

- Any MongoDB whose loss or downtime matters.
- Add a `backup` block (see the GKE keyless preset) before the database holds anything you cannot lose.

## Key Configuration Choices

- **`size: 3`.** A majority survives one member loss. With an arbiter instead of a fourth data member, use an even size of at least 4.
- **`affinity.antiAffinityTopologyKey: topology.kubernetes.io/zone`.** The operator's default spreads one member per node; spreading by zone means a zone outage costs one member.
- **`podDisruptionBudget.maxUnavailable: "1"`.** Node drains and upgrades never take two members at once.
- **Explicit resources.** WiredTiger sizes its cache from the memory limit.
- **`tls.mode: requireTLS`.** Every connection uses TLS. The operator issues the certificates through cert-manager, or name your own issuer in `tls.issuerConf`.
- **An application user.** The operator creates `app` with `readWrite` on `app`, and its password in the `prod-mongo-app` Secret when that Secret does not exist.

## Placeholders to Replace

None. The KubernetesPerconaMongoOperator must watch the `prod-mongo` namespace (its own, or cluster-wide).
