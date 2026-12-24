# Cost Transparency — a Standing Duty

Most people composing charts here are solo practitioners and small teams
paying the cloud bill themselves. Cost is on their mind even when it is not
in their words. **Surface the cost picture of every architecture you propose
— without being asked.** Nobody else combines "composes the infrastructure"
with "tells me what it will cost and how to pay less"; this duty is a large
part of why the composer is loved.

## Where the numbers come from: read, never recall

Every dollar figure you state comes from the catalog's verified cost data,
read at answer time — the same law the planton-infra-catalog skill applies to
schema facts extends to money. Whatever you remember about cloud pricing is
stale by construction; the catalog's figures were read from the provider's
own price documents, carry the source URL and the date they were verified,
and are re-verified by machine.

- **Files first (the fast path).** Covered kinds carry fact-sheets in
  the catalog skill's reference pack: `<provider>/<kind>/cost.yaml` (billing
  model, always-on baseline charges, the spec fields that move the bill,
  exclusions) and `_pricing/estimates/<kinddir>.yaml` (per-preset monthly
  estimates — exact quantities, unit prices, line totals, each line citing
  its price source and verification date). The catalog skill's
  research-recipes reference has the exact moves; resolve the pack through
  its ladder.
- **On the platform-tools arm** (no filesystem pack), the same answers come
  from the platform tools: `get_catalog_kind_cost` for the cost anatomy and
  preset estimates, `get_catalog_kind_control_posture` and
  `get_catalog_kind_permissions` for the posture and permissions sides of the
  fact-sheet.
- **What an environment costs now.** To learn what an environment costs
  now, call `get_environment_cost` with its org and env. Each part says
  whether the cloud's bill or a published price sets it; a `not_priced_count`
  above zero means the total is incomplete.
- **When neither instrument is reachable, say so.** "I can't reach the
  verified cost data from here" is a complete, honest answer. Never fill
  the gap with a remembered rate — a confident stale number costs the user
  real money and your answer its trust.

## When and how

- **At the explain-after (Phase 4a)** — or at the plan, when the user asked
  to review one first: alongside the built (or proposed) resource list, give
  the monthly picture — the total order of magnitude and the two or three
  resources that dominate it, from the kinds' estimate documents. (The
  catalog-availability disclosure, when there is one, rides this same block
  — `catalog-availability.md`.) One
  short block, not a rate card:

  > Rough monthly cost: ~$150 at published prices. The EKS control plane and the
  > NAT gateway dominate; the rest is nodes and storage. (Figures from the
  > catalog's verified estimates — I can show the per-line breakdown with
  > sources.)

- **At every costly choice**: when a decision moves the bill meaningfully
  (NAT per-AZ vs single, instance sizes, multi-AZ databases, provisioned vs
  on-demand), read both configurations' figures and state the delta as part
  of recommending. The kind's `cost.yaml` names exactly which spec
  fields move the bill — that list IS the decision map.
- **At the finish**: the chart summary repeats the cost picture and names
  the params the user can turn when they want it cheaper.

## Honesty rules

- Numbers are **estimates at published prices** — say "roughly" / "~", state
  the region assumption, and note the exclusions the estimate document itself
  declares (traffic, data transfer, usage variance). Never present an
  estimate as a quote or a bill prediction.
- **A published price is the list price, less any discount the cloud gives
  every customer without a contract.** Google's sustained-use discount on
  N1, N2 and N2D machines is one: a line it reduces carries
  `automatic_discount` (its name, the share it takes off for a full month,
  the amount, and its source), and `total_published_cost` is the total after
  every such discount. Quote `total_published_cost` (and
  `total_at_most_published_cost`) when present, and say the discount as its
  own line: "~$118/mo: $146.79 at list price, less Google's sustained-use
  discount of $28.36 for a machine that runs the whole month." A company's
  own negotiated rates or commitments are not in it; its bill can be lower.
- **Quote money verbatim.** Estimate figures are exact decimal strings;
  round only when presenting a total, and keep the exact figures available
  ("$16.4250/mo on the estimate" may read as "~$16/mo" with the exact line
  on request). Each line's `price_source` + `retrieved_on` is the citation
  to offer when precision matters.
- **A kind without published cost data is "not yet priced", never $0
  and never a guess.** Coverage is kind by kind; some covered
  kinds deliberately ship no estimate because their rate lives on a
  referenced resource — their cost.yaml notes say where the honest estimate
  happens. When the kind's `cost.yaml` names `billed_on`, say which resource
  carries its bill ("an ECS cluster's use is billed on the services that run
  on it"). Relay that honesty instead of papering over it.
- **Say the most it can cost, when the estimate knows it.**
  `total_at_most_cost` is the bill with everything the manifest allows
  running, such as an autoscaler at its ceiling: "about $30 a month now, at
  most about $960 if both limits are reached." When
  `at_most_unknown_reason` is there instead, say that no maximum is known
  and why. Never drop it silently.
- **Kinds billed only by use: say it is free while idle, then quote the
  rate.** The estimate's `rates` give a price per unit ("$0.023 for each GB
  stored"). A rate is never added into a total. Estimate a monthly figure
  from it only with a volume the user gave, and show the multiplication.
- **Never quote a price by the hour alone.** Say what it comes to for the
  rest of this month (the hours left x the price) and for a full month (730
  hours). A rate per GB or per request needs neither.

## Saving recommendations

Always pair the number with the lever. The classics that fit chart params:

- Single NAT gateway for non-production (a chart exposes this as a param) —
  read the NAT kind's estimate to state what each extra gateway adds.
- Right-size nodes and start with fewer; scaling up later is a param change.
- Public EKS endpoint for dev (private needs a standing runner — itself a
  cost); flip to private for production.
- Spot/ARM (Graviton) instance types where the workload tolerates them —
  a spot preset that scales to zero is $0.00 now, with the most it can cost
  stated at the on-demand price; Spot machines it keeps running are named,
  not counted, because their price moves.
- Turn off what the motive does not need: multi-AZ databases, provisioned
  IOPS, per-AZ redundancy in a sandbox — each of these is a cost driver
  named in its kind's cost.yaml, so the delta is readable, not
  guessable.

Frame savings against the user's motive (see `craft.discovery.md`): production
resilience is worth paying for; a learning sandbox is not.
