# Auto-Tag and Auto-Release System

Per-skill pre-release tags and the release pipeline they trigger.

## Why it exists

A full release (`release.yaml` at a `vX.Y.Z` tag) ships everything at once. Between full releases, a skill sometimes needs to go out on its own: its consumer (Stigmer) reads a skill definition the same day it changes. The auto-tag system mints a semver-compliant pre-release tag for exactly that skill and triggers its build, so one skill can be released without cutting the world.

Modules have no lane here. The full release ships every module, and a platform runs a module only through its release's module manifest, which names each artifact by the checksum it is stored at (see `tools/ci/release/README.md`). A module released on its own would need a manifest of its own, so module releases go through `release.yaml`.

## How it works

```mermaid
flowchart LR
    Push[Push to main touching a skill artifact] --> B[auto-tag.yaml]
    B -->|skill artifact changed| S[Create skill tags]
    S --> N[auto-release.stigmer-skills]
```

- **`auto-tag.yaml`** - Creates skill tags on push and triggers their releases
- **`auto-release.stigmer-skills.yaml`** - Packages and publishes a Stigmer skill

## Tag format

Tags use semver pre-release format based on the _next_ patch version:

```
v{next_patch}-skill.{slug}.{YYYYMMDD}.{sequence}
```

For example, `v0.3.5-skill.multi-cloud-catalog.20260108.0` sorts above `v0.3.4`.

### Why next version?

Auto-release tags are based on the _next_ patch version so they appear **above** the current stable release in GitHub's tag list. If the latest release is `v0.3.4`, auto-releases become `v0.3.5-skill.*`. This provides immediate visibility into what's been built since the last official release.

### Why hyphen, not plus?

Semver supports two metadata formats:

- **Pre-release** (`-`): `v1.0.0-alpha.1` - affects version precedence
- **Build metadata** (`+`): `v1.0.0+build.123` - ignored for precedence

We use hyphen (`-`) because GitHub Actions tag patterns don't support the `+` character. The hyphen format is valid semver.

## Path detection

A skill is tagged when a push touches its published artifact:

| Skill                 | Trigger set                                                                                                                                                                              |
| --------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `planton`             | `skills/planton/**`                                                                                                                                                                      |
| `multi-cloud-catalog` | `skills/multi-cloud-catalog/**`, plus every file its embedded reference pack selects: `catalog/**/{reference,GUIDE,reference-index,reference-commons}.md`, `catalog/**/reference-graph.yaml`, `catalog/_patterns/**` (`_test` excluded) |

The catalog skill's trigger set mirrors `pkg/skills/defspack/catalogpack.go`; change the assembler and the trigger set together. The `_test` provider is skipped (`hack/guards/ensure_test_provider_stays_internal.sh` asserts this).

## Sequence numbers

Multiple releases on the same day increment a sequence number:

```
v0.3.5-skill.planton.20260108.0  # First release of this skill today
v0.3.5-skill.planton.20260108.1  # Second release of this skill today
```

The sequence resets when the base semver changes (after a new official release).

## Workflow details

### auto-tag.yaml

**Trigger:** push to `main` touching a skill's trigger set.

**Jobs:** `create-tags` (compute the next version, detect changed skills, create and push tags), then `trigger-releases` (dispatch `auto-release.stigmer-skills` for each tag), then `summary`.

**Permissions required:**

- `contents: write` - Create and push tags
- `actions: write` - Trigger auto-release.stigmer-skills

`auto-release.stigmer-skills.yaml` takes the inputs `tag` and `skill`.

## Why workflow_dispatch instead of tag push?

GitHub's `GITHUB_TOKEN` has a security feature: events triggered by it don't create new workflow runs. This prevents infinite loops but means tag pushes from `auto-tag` won't trigger release workflows.

We solve this by having `auto-tag` explicitly call the release workflow via `workflow_dispatch`. This provides:

- **Explicit control** - Clear which tags trigger which releases
- **No external tokens** - Uses built-in `GITHUB_TOKEN`
- **Visible chain** - Both workflows appear in Actions UI
- **Debuggable** - Easy to trace what triggered what

## Troubleshooting

### Tag created but no release

Check if `trigger-releases` job ran in `auto-tag`. If it failed, run `auto-release.stigmer-skills` by hand with the tag and the skill's slug.

### Skill not tagged after a push

Check the pushed files against the skill's trigger set in "Path detection". The `push.paths` filter in `auto-tag.yaml` and the `grep` in its skill section must agree; if you changed one, change the other.

### Sequence number collision

If you delete and recreate tags on the same day, sequence detection uses `git tag -l`. Make sure remote tags are fetched:

```bash
git fetch --tags
```

## Related files

- [`auto-tag.yaml`](../auto-tag.yaml) - Tag creation and release triggering
- [`auto-release.stigmer-skills.yaml`](../auto-release.stigmer-skills.yaml) - Stigmer skill packaging and publish
- [`release.yaml`](../release.yaml) - Full semver releases, the one path every module ships through
