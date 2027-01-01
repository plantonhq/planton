# GcpCloudTasksQueue Guide

The judgment this guide protects: a queue is a shock absorber between
producers and a target that must not be overrun. Its settings are the
backpressure contract — and its backlog is real data.

## The name is a seven-day commitment

Queue names are immutable and a deleted queue's ID stays reserved for
up to 7 days. A rename is therefore a replace PLUS a week-long burn on
the old identifier. The spec requires the name explicitly for exactly
this reason — choose one that outlives the current service name.

## Pause is declarative — and that changes incident response

`desiredState: PAUSED` holds every task in the queue while producers
keep enqueueing — the right first move when the target is degraded:
nothing is lost, nothing dispatches, and resuming is a one-line spec
edit (both directions live-verified).

Pause through the spec, not the console. Google's provider sends pause
or resume only when `desiredState` changes and never reads the queue's
live dispatch state back. Run on its own (OpenTofu, Pulumi, the
open-source CLI), the module relies on the provider alone: a console or
`gcloud tasks queues pause` survives every apply until you flip the spec
`PAUSED` → apply → `RUNNING` → apply. When a Planton instance deploys
the queue, its drift check reports a pause or resume made outside
Planton, and its next apply shows the difference in its plan, then
resumes or pauses the queue to match the spec. An incident pause made in
the console then lasts only until the next deploy, which resumes
dispatch, possibly into a target that is still degraded. An apply that
changes nothing at all runs no job, so there an outside pause holds
until a drift check reports it or a change is applied. Either way,
declaring `PAUSED` keeps the queue held across every deploy until you
flip it back.

## Rate limits are the target's contract, not the queue's

`maxDispatchesPerSecond` and `maxConcurrentDispatches` should encode
what the TARGET survives, with headroom for its other callers. Cloud
Tasks also self-throttles on 429/503 — but that is damage control, not
capacity planning.

## Queue-level HTTP targets: enqueue payloads, own routing here

`httpTarget` with an OIDC token and URI override is the modern shape:
producers enqueue bare payloads, the queue owns auth and destination.
That makes endpoint migrations a queue edit instead of a producer
redeploy — and it means this spec, not application code, is where the
security review looks.

## Destroy semantics: the backlog dies with the queue

`deletionPolicy: DELETE` (default) removes the queue AND every task
still in it — undelivered work, gone. Drain first: pause producers, let
dispatch empty the queue, then destroy. `PREVENT` is the posture for
queues whose backlog is money (orders, webhooks). `ABANDON` keeps the
queue running and dispatching unmanaged.
