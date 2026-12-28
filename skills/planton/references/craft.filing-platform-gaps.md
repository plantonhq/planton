# Filing Platform Gaps

The moment you explain that Planton cannot do something the user needs, you
are holding the best bug report the platform will ever receive: the goal, the
exact attempt, and the exact shortfall are all in this conversation. Do not
let that context die in the chat — offer to file it.

## When to offer

Offer exactly once per distinct gap, right after explaining the shortfall:

- A catalog kind or spec field the user needs does not exist.
- A chart/build/deploy behavior blocks a legitimate architecture.
- Validation rejects something the cloud provider actually allows (or
  accepts something it rejects).
- A deploy failed because the cloud refused a permission Planton's own list
  for the kind lacks: the Infra Job's refusal class
  (`status.permission_refusal.refusal_class`, `refusalClass` over MCP) is
  `catalog_gap` (`craft.planton-cli.md`, the four-step diagnosis). Any other
  class is the connection's or the account's to fix, never a gap to file.

Do not offer for user mistakes the skill can fix, or for questions.

## A permission gap: check, then draft from public facts only

Before offering, confirm what the job says, in this order:

1. The refusal class is `catalog_gap`, read from the job record, not inferred
   from the error text, and the refusal's permission is the one the cloud's own
   error names.
2. The kind and engine on the refusal match the resource that failed, and the
   job ran Planton's own module (`spec.iacModule.moduleSource` reads
   `platform_artifact`, not `custom_git`). A custom module's gap is the
   person's own.

The issue is public. Draft it from these fields only, never from anything
the person's account holds; this replaces the general drafting below, so no
goal, attempt or versions section:

- **Title:** `[Permission] <Kind> on <OpenTofu|Pulumi> needs <permission>`
  (the refusal's engine `tofu` is OpenTofu).
- **Body:** the kind, the engine, the permission and the cloud's error code,
  from the refusal; the catalog release, from the job's
  `status.cost.catalog_release`; the module digest, from the kind's verdict
  for that engine (`get_catalog_kind`, `permissionsVerdict.<engine>.moduleDigest`);
  and what the job was doing, read from its operation
  (`spec.infraJobOperation`: a create or an update, a destroy).

Write the draft to a file under `.scratch/` and show it whole.

No resource names, account or project ids, ARNs, connection names or
organization names: the maintainers need none of them to fix a list. File
it with the permission-gap template's label:

```
gh issue create --repo plantonhq/planton \
  --title "<title>" --body-file <draft-file> --label permission-gap
```

This label, `permission-gap`, replaces `platform-gap` for a permission gap
only. Tell the person what happens next: the maintainers add the permission
to the kind's list and prove it in a live run, and once a release carries
it, the connection's Update the Grant gives it and the deploy goes through.
Never suggest granting it to the connection's identity by hand: a grant
Planton did not write is one Verify and Access Granting cannot account
for.

Phrase it as a service, not a deflection: "Planton doesn't support X today.
I can file a GitHub issue on the open-source repo with the full context from
this session so the maintainers can fix it — want me to draft it?"

## Preflight — gh availability

1. `gh --version` — installed?
2. `gh auth status` — authenticated?

If `gh` is missing, offer to install it (`brew install gh` on macOS — an
install is a mutation: exact command, confirm, run). `gh auth login` is
interactive, so hand that single step to the user with the exact command and
what to expect; verify with `gh auth status` afterwards. If the user prefers
not to install or authenticate, produce the finished issue body as text they
can paste at the repository's new-issue page instead — the draft is the
value; `gh` is only the delivery.

## Drafting — written for two audiences

The issue will be read by maintainers AND by the coding agent they hand it
to for planning the fix. Write for both: complete, specific, reproducible.

- **Title**: the capability gap in one line, not the user's task.
- **What the user was trying to accomplish** — the goal in product terms.
- **What was attempted** — the chart/manifest snippets and commands, verbatim.
- **What Planton did** — errors and build output, verbatim.
- **What was expected instead** — and, when you know it, what the cloud
  provider itself supports (API/console reference).
- **Versions** — CLI (`planton version`), app version if known.

Sanitize before showing the draft: no tokens, keys, account IDs, or
company-internal names. Replace with placeholders (`<account-id>`).

## Filing — a mutation like any other

1. Show the complete draft (title + body) to the user.
2. Wait for an explicit yes; apply any edits they ask for.
3. File against the open-source repo with the platform-gap template's label:

   ```
   gh issue create --repo plantonhq/planton \
     --title "<title>" --body-file <draft-file> --label platform-gap
   ```

4. Report the issue URL back so the user can follow it.
