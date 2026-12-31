---
title: Agents -- Machine Teammates That Each Do One Job, Reaching Only What a Person Grants
description: How a coding agent makes, changes, tests and runs a Planton agent for the person it works with: what an agent is (its own account, born reaching nothing, a sponsor who answers for it), the check that agents are offered, `create_agent`/`update_agent` or an Agent manifest, why the role and turning it on are always the person's, a test run that delivers nothing, where its work goes (email, feed, Slack), its skills and remote tools, reading its runs (`get_agent_run`, `planton agent runs`, `planton agent run follow`), every refusal and what to do, and the person's worries answered with facts. Read when someone asks for an agent ("make us an agent that posts what shipped every morning"), to change, test, run or stop one, or what an agent did.
---

# Agents

Read this when someone says "make us an agent that emails me what shipped every weekday", "test the digest agent", "run deploy-watch now", "why didn't the agent post", or "what did it do last night". The person's own steps are the console's **Agents** page; this file is the agent's version, with the reasons.

## The doctrine in one sentence

An agent is a teammate an organization defines in Planton to do one job on its own; it is born reaching nothing, a person decides what it may read and when it wakes, and Planton delivers its work and keeps a receipt of every run.

## What it is

- **An agent** (`Agent`, `agentic.planton.ai/v1alpha1`) is its description, the instructions it works from, and its **sponsor**, the person who answers for it (whoever made it, unless they name someone).
- **It has its own service account,** `agent-<slug>`, made with it and removed with it. The account holds no role when it is born, so the agent reads nothing until a person grants it one, the same grant a person receives. Nobody can mint a key on that account from outside: an agent's keys come only from its own runs, each revoked when the run ends.
- **What it never does, whatever role it holds:** change who has access (roles, grants, keys, invitations), make, change or run another agent, or approve anyone's change. The platform refuses each in its own words.
- **A run** (`AgentRun`) is one time it does its job: started by a person, its schedule, an event in Planton, or a test. Each run is capped by the agent's spend limit (default $1, at most $10), and its receipt keeps what it wrote, where its work went, every tool it called, what it cost, and that its key was revoked.

## Check first: does this Planton offer agents?

Once, before anything else:

- **Your tools list `create_agent`** (or `planton agent --help` runs). If neither is there, this Planton doesn't offer agents yet: say so in a sentence and stop. Never fake one with a script or a scheduled job.
- **A refusal reading "Agents aren't available to this organization yet."** means the organization doesn't have agents yet. Say so and stop: only Planton turns them on for an organization.

## Before you act: what to tell the person

Say what will happen, then ask for the yes; narrate as you go; say the result after.

- **What you will make:** an agent with its own account that can read nothing yet, a schedule and events written **off**, and work that goes nowhere until a run succeeds.
- **What it will be able to do:** only what the role they grant allows, never more. It acts as its own account, so every act it takes is recorded as the agent with its sponsor.
- **What stays theirs:** choosing and granting its role, and turning its schedule or events on. You prepare both; they do both.
- **How to undo it:** switch it off on its page (every run is refused until switched back on), or delete it, which removes its account, its keys and every role it held.

## Making an agent: the loop

1. **Understand the job.** What it should produce, for whom, how often, and from what. Read the names you will need, never guess them: a person's account id for an email or feed delivery (`planton whoami` prints your person's own, `ida_...`), the environments, a Slack connection and its channel. Ask the hour and the time zone when the person didn't say them. A weekday job that reads "yesterday" should cover Friday to Sunday on Mondays; say so in its instructions.
2. **Make it.** `create_agent` with `org`, `slug` (lower-case words joined by hyphens; it never changes), `description` (one line), `instructions` (the brief, in plain words), and `deliveries`, `skills`, `schedule` and `events` as the job needs. The person's ask for an agent is their yes to make it this way; their client still asks before the call, because making an agent makes an identity. On the CLI, write the manifest and apply it:

```yaml
apiVersion: agentic.planton.ai/v1alpha1
kind: Agent
metadata:
  org: acme
  name: digest-bot
spec:
  description: Posts what shipped yesterday
  instructions: |
    Every weekday, read what shipped to production yesterday and write a short digest.
  deliveries:
    - email: { identityAccountIds: [ida_01kpriya] }
    - slack: { connection: acme-slack, channelId: C0123ABCD, channelName: delivery }
  maxCostUsd: 1                 # the most one run may spend; 1 when left out, at most 10
  schedule:
    cron: "0 9 * * 1-5"
    timeZone: Asia/Kolkata
    note: cover the last 24 hours (Friday to Sunday on Mondays)
    enabled: false
  events:
    - moment: service_run_failed  # also infra_job_failed, stack_run_failed, and the waits for approval
      environments: [production]  # none: every environment
      enabled: false
```

`planton apply -f agent.yaml`, then `planton agent get digest-bot` for its standing (Holds No Role) and its page: `apply` prints only that it applied, while `create_agent`'s answer says both. A sponsor left out of a manifest keeps the stored one, even where `planton diff` shows the line going. A read in YAML leaves out a switch that is off (`enabled: false`); `planton agent get` says "· on" or "· off".

3. **Say what the job reads, never which role.** In plain words: "it needs to read production's deployments and infra jobs." Never name a role as its minimum: the obvious read role (Auditor) reads everything, the Access Log included, and no role reads only a job's slice. The person picks on the agent's page, **Access → Add Role**, where the picker shows what each role unlocks. Never grant it yourself.
4. **Test it, once the person has granted a role.** `start_agent_run` with `agent_id` and `test: true` (`planton agent run digest-bot --test`). A test does the whole job with the roles its account holds, spends like any run (up to its limit, so say the limit before the first one), and delivers nothing: its receipt shows where each piece of work **would** have gone. Show the person what it wrote. A run is the agent's act, not yours: it shows in `planton agent runs`, never in your session's activity.
5. **Hand over the switch.** Only a person turns a schedule or an event on. Tell them where: the test's receipt (**Turn On Schedule**), or the agent's page (**When It Runs → Edit**). A write from you that turns one on, wakes it more often or in more environments, or switches it back on while it wakes on its own is refused: "Only a person widens when digest-bot wakes on its own". You may turn one off, or narrow it, any time.

## Changing an agent

- **Read it first** (`get_agent` by org and slug, or `planton agent get digest-bot`), then `update_agent` with the whole definition: an update writes over the version you read, and a list (`deliveries`, `skills`, `events`) replaces the stored one whole.
- **Its slug and its account never change.** A sponsor changes in the console or a manifest, never through `update_agent`.
- **Deleting one** (`delete_agent`, with `confirm`) removes its account, its keys, every role it held and its runs' place on its page. Do it only on the person's word.

## Where its work goes, what it knows, and its tools

- **Planton's own tools:** every run has Planton's tools under a key made for that run, reaching what its role allows, so its instructions may name them (`get_delivery_facts` for what shipped, in the person's time zone).
- **Deliveries:** after each successful run, Planton (never the agent) sends the work to each destination: `email` or `feed` for named people who read the organization's work (by identity account id), or `slack` through one of the organization's Slack connections and a channel (`references/organization.notifications-in-slack.md` connects Slack). At most ten. Each receipt line reads as Sent, Shown (a test) or Failed with Slack's or the mail's own reason.
- **Skills:** `skills` names the organization's skills by name (`planton skill list`, `list_skills`), each pinned to its newest version unless the entry names a `version` or sets `follow_latest`; `planton` is Planton's own and always runs at Planton's release. A run records the exact version it worked with.
- **Remote tools:** `tool_connections` names the organization's MCP server connections and the tools it may call there (the names `planton connect mcp-server verify <slug>` lists), or `every_tool`. Giving one takes `use` on the connection, so it is the person's when your key lacks it.

## Reading its runs

- **The list:** `list_agent_runs` (`planton agent runs digest-bot`), newest first, each with its kind (Test, Schedule, Event, or asked by someone), how it ended, what it cost and when its key was revoked.
- **One run:** `get_agent_run` by id or by agent and number (`planton agent run follow digest-bot 4` follows one still working, then prints what it wrote). Its receipt is on the agent's page under **Runs**.
- **Stop one:** `cancel_agent_run` (`planton agent run cancel digest-bot 4`), only on the person's word. What it wrote so far stays on the run.
- **Explain from the receipt,** never a guess: a failed run carries its own sentence, a skipped run says why it didn't run (its last scheduled run was still working, or a skill it was given can no longer be had), and each tool step names its server and tool.

## Every refusal, and what to do

| The platform says | It means | Do |
|---|---|---|
| "Agents aren't available to this organization yet." | The organization doesn't have agents. | Say so and stop. |
| "Only a person widens when digest-bot wakes on its own..." | You tried to turn on, widen or re-enable when it wakes. The CLI may title it "Access Needed" and suggest a grant: no grant changes it. | Leave it off; send the person to **Turn On Schedule** or **When It Runs → Edit**. |
| "digest-bot is an agent: it reads who has access and never changes it..." | The agent's own run tried to change access. | Nothing to work around: a person makes that change in the console. |
| A run refused because the agent is switched off | Someone switched it off, with a reason on its page. | Tell the person the reason; switching it back on is theirs. |
| "No skill named deploy-chek in acme..." | The skill name is wrong or not the organization's. | `planton skill list`, then use a listed name. |
| A run that read nothing useful | Its account holds no role, or one too narrow. | Say what the job reads; the person changes its role on **Access**. |

## Who may do what

- **Make and change agents:** the organization's owners and access admins, as for service accounts, since making one makes an identity. Members read them.
- **Run one** (now, or a test) and change it: whoever may update the agent.
- **Grant its role, turn on when it wakes, give it remote tools:** a person. Planton's own assistant is refused every one of these; you never do the first two.

## Objections, answered with facts

- **"Can it touch anything I didn't give it?"** No. Its account reads nothing until you grant a role, and it can only ever do what that role allows. It can never change who has access, approve a change, or direct another agent, whatever role it holds.
- **"Does it keep keys?"** No. Each run gets a key made for that run alone, revoked when the run ends; the receipt says when. Nobody can mint a lasting key on its account.
- **"Will it email people while we try it?"** Not a test: a test delivers nothing and shows where its work would have gone. Its schedule stays off until you turn it on.
- **"Where does what it reads go?"** Into that run alone: its receipt keeps what it wrote and every tool it called, and Planton sends its work only to the destinations named on the agent.
- **"What does it cost?"** Each run's cost is on its receipt, capped by the agent's spend limit ($1 a run unless you set it, at most $10).
- **"How do I stop it?"** Switch it off on its page and nothing runs; delete it and its account and roles go with it.
