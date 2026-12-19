# planton.ai — Website, docs, and blog

This is the source for the planton.ai website, living in the `site/` folder of the Planton open-source repository. It contains:

- All written content and visuals for the public website: product pages, docs, blog, case studies, tutorials, and marketing pages
- File system–based content for docs and blog (Markdown/MDX) alongside the components, templates, and logic used to render them
- All the components, styling, and configurations used to run the site as an application

## Table of contents

- [What this is](#what-this-is)
- [Quick start](#quick-start)
- [How the site is built](#how-the-site-is-built)
- [The laws](#the-laws)
- [Where things live](#where-things-live)
- [Guards that run in the build](#guards-that-run-in-the-build)
- [Analytics](#analytics)
- [Proving a change](#proving-a-change)
- [Rules for agents](#rules-for-agents)
- [Health ledger](#health-ledger)
- [Contributing](#contributing)
- [Media management](#media-management)

## What this is

The public website at planton.ai: a Next.js static export, deployed on every push to `main` that touches `site/` to the Cloudflare Worker `planton-website` (`wrangler.jsonc`; static assets only, no code). The push is the deploy, so the team's work lands on `main` and is pushed only after the founder has approved the page's after (its before/after); a contributor's pull request is merged the same way.

**Every pull request that changes `site/` gets a preview** at `https://review-<pull request number>.planton.dev`, the exact build production would serve. Every push updates it, the pull request's one "Website preview" comment links it, and it closes when the pull request is merged or closed. `.github/workflows/preview.site.yaml` builds it with no key, for every pull request including forks; `.github/workflows/publish.site-preview.yaml`, which runs from `main` only, uploads it. A contributor's pull request from a fork gets its preview once a maintainer approves the `website-preview-fork` deployment in its run, once per push; until then its comment says the preview is waiting. Previews carry `noindex`, and a link into the console (`/login`, `/signup`) shows the site's 404 there: the console is tested on planton.ai.

The site shares its domain with the console. A router at the edge (planton-platform's `apex-router`) hands a declared list of top-level path segments to this site; every other path goes to the console, which reads it as an organization's name. A page can build and deploy and still be unreachable at planton.ai if its top-level path is not on that list. The build has a guard for it (below).

The jobs that deploy hold a Cloudflare key, so they never install the website's dependencies: `site/deploy` holds only the pinned wrangler they run, and each key reaches its one Worker alone.

## Quick start

```bash
nvm use            # Node from .nvmrc
corepack enable    # Yarn from package.json's packageManager field
yarn install
yarn dev           # builds the website-shell package, generates the desktop release pointer, starts Next
```

`make build` is what CI runs: install, lint, typecheck, then the full build with every guard, then the asset-prefix copy. Run it before every push.

## How the site is built

The site is data first. Every sentence that states what Planton is or does lives in `src/data/`, and pages render it:

| File | Holds | Read by |
|------|-------|---------|
| `src/data/story.ts` | The thirteen chapters of the Planton story: claim, proof, never-say. Mirrors `company/marketing/positioning/the-planton-story.md` in the company repository. | the landing page, the Trust pages, `llms.txt` |
| `src/data/positioning.ts` | What Planton is in one sentence (never an analogy), the first action under it, and each hub's one plain line. | `story.ts`, the Product index, the 404, the hub pages |
| `src/data/trust.ts` | The five Trust pages: lede, proof points, the illustrated record, the honesty statements, the sibling pages. | `src/components/trust/TrustPage.tsx` |
| `src/data/product.ts` | The seven Product pages: lede, how it works, proof points, the record or the commands, the Trust pages that prove them, the siblings. | `src/components/product/ProductPage.tsx` |
| `src/data/distributions.ts` | The hosted and self-hosted pages: lede, proof points, the record or the install, what stays yours. | `src/components/distributions/DistributionPage.tsx` |
| `src/data/desktop.ts` | Planton Desktop's landing and download pages: every section's words, the measured figures with their provenance, the first-launch beats and follow-ons; each sentence names its chapter or document. | `src/components/desktop/`, `llms.txt` |
| `src/data/desktop-download.ts` | The one source for what can be downloaded: platforms, installers, install steps, one-command installs, verify commands, the CDN pointers, the platform detector, and the ways line derived from them. | `src/components/desktop/`, `doors.ts` |
| `src/data/desktop-screenshots.ts` | The desktop pages' screenshot slots: a real capture of the app or `null`, never a placeholder. | `src/components/desktop/` |
| `src/data/doors.ts` | Every call to action once: label and destination by key; Start Free leads every pair. | the `Doors` primitive; a record names its pair |
| `src/data/not-found.ts` | The 404's words and doors; the sentence read from `positioning.ts`. | `src/app/not-found.tsx` |
| `src/data/page-shapes.ts` | The shapes the page records share: a proof point, a record or commands artifact, a step; and the one footer vocabulary every illustrated record uses (`illustratedFooter`). | `trust.ts`, `product.ts`, `distributions.ts` |
| `src/data/site-pages.ts` | The route registry: every non-content page with its title, description, group, chapters, and index flag; and the heading each group gets in `llms.txt` (`PAGE_GROUP_HEADINGS`), so a new group cannot be forgotten by the index. | `sitemap.ts`, `robots.ts`, `lib/page-metadata.ts`, `generate-llms.mjs`, `check-apex-routing.mjs` |
| `src/data/pricing.ts` | Every price, cap, and free tier. | the pricing page and any sentence that names a price |
| `src/data/platform-stats.ts` | The counts a page prints, with how each was counted. | the proof strip, `llms.txt` |
| `src/data/testimonials.ts` | Customer quotes, verbatim, attributed, with approval on record; `testimonial(name)` throws on a name not on record. | the proof section |

Data files import each other with `.ts` extensions so Node can run them directly (the generators do); `tsconfig.json` allows it.

Components come from one library, `src/components/marketing/`, on the palette's role classes (`bg-canvas`, `bg-card`, `text-fg-secondary`, `border-edge`, `text-ok`). The library holds the primitives (card, badge, buttons, record window) and the page sections every story page composes (`PageHero`, `ProofList`, `PageCard`, `PageArtifact`, `Doors`, `CommandBlock`, `ProviderStrip`, `ChapterSection`, `PlatformCounts`, `QuestionCard`, `CommandTabs`); a page template is a thin composition of those in its reader's order and states nothing. The palette is defined once in `packages/website-shell/src/theme/tokens.ts` and projected into the MUI theme and Tailwind; a component never types a hex. The published law is `public/branding/design-system.md`.

The landing page is versioned: `src/components/landing-page/v<N>-<date>/` holds only that version's section composition, and `src/components/landing-page/index.ts` points at the active one. Only the active version stays in the tree; earlier ones live in git history. Nothing outside a versioned folder imports from inside one.

Decks run on one engine, `src/components/deck/` (hash navigation, keyboard, touch, presenter notes). Meeting decks are hand-written slides on the engine's slide kit, filed under `src/components/meetings/`.

## The laws

1. **A claim lives in `src/data/`, never in a component.** If you find yourself typing a sentence about the product into a component, stop and put it where the other claims live, naming its chapter.
2. **Public sentences are verified.** No dollar-savings figure. No component called compliant (a component enforces controls). No analogy for the umbrella; each hub has exactly one. Testimonials verbatim and attributed to a person. Competitors described, never named. Nothing unshipped presented as live; illustrated records say they are illustrations and mark example figures `est.`.
3. **Numbers come from `platform-stats.ts` and prices from `pricing.ts`.** A literal in prose is a defect.
4. **Colors come from the palette.** Role classes only; no hex in a component; semantic hues only where they carry meaning.
5. **Every page is registered.** A new route goes into `site-pages.ts` or the build fails; a removed page leaves the registry with it, and the site's 404 answers its address.
6. **Every new top-level path is three declarations**: the registry, the router's website list (`site_roots` in planton-platform's `infrastructure/desktop/Infra.foundation.InfraStack.foundation-apex-router.yaml`, applied before the page merges), and the platform's reserved handles. The apex guard names what is missing.
7. **Nothing merges without the founder.** Build, lint, typecheck, the guards, the screenshot compare for a zero-visual-change commit, and a design review that reads the page as the visitor and as a copywriter.

## Where things live

```
src/app/(site)/          pages inside the website shell (header, footer, theme)
src/app/(standalone)/    surfaces without the shell: meeting decks, book-demo, the desktop handoff, investor pages
src/app/not-found.tsx    the 404 every address without a page answers, inside the shell
src/app/sitemap.ts       generated from the registry and the content folders
src/app/robots.ts        generated
src/components/marketing/   the primitive library
src/components/landing-page/ the versioned landing compositions
src/components/trust/    the Trust template and index
src/components/product/  the Product template and index
src/components/desktop/  the Planton Desktop landing and download templates and their sections
src/components/distributions/ the Distributions template and index
src/components/deck/     the deck engine and the meeting decks' slide kit
src/components/meetings/ meeting decks and their registry
src/data/                every claim, price, count, route
src/lib/                 page-metadata, content-routes, assets, console-handoff, analytics
scripts/                 the guards and generators (below)
content/                 legal markdown, copywriting stage areas, design-review board and captures, the image inbox
public/docs, blog, changelog, tutorials   content pages, walked by the sitemap and llms generator
packages/website-shell/  the header, footer, navigation, palette, and theme the console also consumes
```

## Guards that run in the build

| Script | Proves |
|--------|--------|
| `scripts/check-displayed-vs-enforced.mjs` | every displayed plan limit and entitlement matches what the platform enforces |
| `scripts/check-sign-up-source.mjs` | the analytics `source` follows the platform's sign-up source rule, case for case (`scripts/testdata/sign-up-source.cases.json`, a copy of planton-platform's canonical table) |
| `scripts/check-apex-routing.mjs` | every top-level path is in the router's website list and reserved as a platform handle (reads the sibling `planton-platform` checkout; skips loudly without it) |
| `next build` with `tsc --noEmit` and `eslint --max-warnings 0` before it | types hold, and the accessibility, image, and no-`any` rules hold everywhere with zero warnings |
| `scripts/check-internal-links.mjs` | every internal link in `out/` resolves to a page or a static file, |
| `scripts/generate-llms.mjs` | `llms.txt`, `llms-full.txt`, and one Markdown per marketing page from the same data; fails when an exported route is unregistered |

## Analytics

The site's analytics are PostHog, and every event the site sends goes through one module, `src/lib/analytics/`. PostHog runs in cookieless mode with memory persistence: it writes no cookie and nothing to local or session storage, and counts visitors with a privacy-preserving hash computed on PostHog's servers (the `planton-prod` project's "Enable cookieless tracking" setting must stay on, or PostHog discards the events). It records a page view for the first page and each route change, and the named events the site's components send; no autocapture, heatmaps or session recording. It starts only in a production build served at planton.ai, so development, local previews and pull request previews send nothing. Events go to `planton.ai/ingest`, which the console relays to PostHog without the visitor's cookies.

Every event carries `surface: 'site'` (the site's visitors, counted apart from the console's) and `source`: the visit's first landing, kept by website-shell for the console's doors, named by the platform's sign-up source rule (`utm_source`, else the referring host without `www.`, else `direct`). The privacy policy (`content/legal/privacy.md`) describes this; change it in the same commit as any change here.

## Proving a change

- `make build` green.
- For a change that must not alter pixels: capture a before set from a `main` build (`node scripts/capture-pages.mjs --export /path/to/main/out --out /tmp/before`), then `make capture OUT=/tmp/after COMPARE=/tmp/before`. The harness renders under a virtual clock so two builds of the same page produce byte-identical PNGs; a difference is a change.
- For a new or rebuilt page: captures at 1280 and 1680 go to the independent design reviewer with the page's first-glance question and the named visitor. PASS means nothing above minor. The reference board it grades against is `content/design-review/reference-board/`.

## Rules for agents

Rule files live beside what they govern:

- `_rules/docs/` — writing and formatting documentation pages
- `content/copywriting/_rules/` — changing what the site says: a draft with every sentence beside its source and a handoff, then the data edit, the build, the captures, and the review
- `content/assets/_rules/` — images through the R2 pipeline
- `public/docs/_rules/` — docs content rules
- `src/app/(standalone)/meets/_rules/` — creating and updating a meeting deck

## Health ledger

What a day-one architect would not have done, and which work retires it. The build carries no warnings: lint runs with `--max-warnings 0` and there is no legacy allowlist, so a rule holds in every folder or the build fails. An image the build cannot size (a document's own picture, a record's avatar) is a plain `<img>` with a one-line exception at the site saying why; everything else here is debt the ledger names.

| Legacy | Where | Retired by |
|--------|-------|-----------|
| Hex literals in components; MUI icons beside lucide; `'use client'` on components with no hooks | `pricing`, `blog`, `docs`, `tutorials`, `changelog`, `common`, `book-demo`, `legal`, `branding`, `invest` | each of these page groups' own rebuild (pricing is data-driven and refreshed 2026-08-20; the content pages are the docs follow-up's; book-demo and legal are small standalone slices; invest is named below) |
| The investor deck and explainer on their own primitive set (including the deck's own button, which came from the retired tour's kit), and the one Tailwind color the pricing FAQ still reads (`text.secondary`) | `components/invest`, `tailwind.config.ts`, `components/pricing/faqs.tsx` | invest onto the deck engine, by the founder's decision a later slice; the color with pricing's rebuild |
| The meeting decks' slide kit types its own colors and gradients (`deck/primitives.tsx`, `meets/meets.css`) | `components/deck/primitives.tsx`, `app/(standalone)/meets/meets.css` | the meeting decks' convergence onto the marketing primitives |
| Images under `public/_site/` instead of the asset CDN; 87 literal `/_site/` paths, in the investor pages, the meeting decks, and the content pages | `public/_site/images`, `src/**` | invest and the meeting decks with their convergence slices; the content pages with the docs follow-up; the Open Graph posters and the logo stay under the prefix `lib/assets.ts` names once |
| The `/_site` asset prefix and the post-build copy of the bundle | `next.config.ts`, `Makefile` | the apex routing decision |
| MUI's styles ship in `@layer mui` and Tailwind v3's preflight ships unlayered, and an unlayered rule beats a layered one, so every border MUI declares (`sx` borders, `Divider`, outlined `Paper`) computes to zero on this site; the shell draws its edges with inline styles for that reason, and the footer's dividers and pricing's outlined panels are lost | `src/app/globals.css`, `src/providers/theme.tsx`, every MUI border on the site | Tailwind v4, whose border utilities carry their own style and whose layers order `theme, base, mui, components, utilities`; lowering the v3 preflight below MUI was tried and breaks every Tailwind border on a MUI button and every `all: unset` heading, so it is not the fix |
| The Windows install step that warns about SmartScreen is rendered as prose under the button it concerns; the download data's install-step shape has no warning kind | `src/data/desktop-download.ts`, `components/desktop/DownloadHero.tsx` | a `kind: 'warning'` on the step and a callout in the card, one small slice |

## Contributing

Contributions big and small are welcome. Follow the quick start to run the site locally; for a content edit, open the file on GitHub and use the edit icon; for bugs or content ideas, open an issue at `https://github.com/plantonhq/planton/issues/new`. Keep a change focused, say what it does in the PR description, and for docs and blog posts prefer copy-pastable examples with exact paths or commands. Commit and PR conventions follow the repository-wide rules under `_rules/git/` and `_rules/pull-requests/`.

## Homepage workflow explainers

The homepage, infrastructure, delivery, and coding-agent diagrams animate continuously while visible. The homepage, delivery, and coding-agent stories loop; five provider stories in `src/data/architecture-stories.ts` cycle AWS → GCP → Azure → Cloudflare → DigitalOcean after each complete story and four-second hold. Visitors can choose a provider or inspect a phase without stopping playback. Hidden/offscreen time is suspended, and reduced motion uses static diagrams; without JavaScript all five architectures remain readable. `workflow-explainers.ts` owns the sequence stories and shared copy. Public resource inventories describe illustrative composition, not deployed customer stacks. `ResourceGraph` accepts the selected story, while `SequenceScene` uses a folded six-stage path with generous curved handoffs.

`src/components/marketing/workflows/` separates three responsibilities:

- `WorkflowScene.tsx` selects the authored resource or delivery scene and renders desktop/mobile SVG layouts from a story and a time in seconds. It has no browser APIs, timers, random state, or video dependencies.
- `timeline.ts` samples deterministic phases. It is shared by browser playback, contract tests, and video exports. Editorial duration is not a product performance claim.
- `useWorkflowPlayback.ts` owns visibility, reduced motion, manual inspection, and the only animation clock. Hidden and offscreen time is excluded. `WorkflowExplainer.tsx` supplies accessible controls and a complete text transcript. All notes occupy the same grid cell so phase changes cannot shift the page.

The layouts are deliberately authored, not a generic graph engine. `InfrastructureScene.tsx` keeps resource cards, labeled output transfers, and deployment progress distinct; its precomputed arc-length samples give moving packets a steady speed around curves. Infrastructure runs for 24 seconds, delivery for 28 seconds. New stories should establish a real need before adding a new abstraction. Explain the ordering invariant in the content/evidence record; do not import platform execution code into the public client.

Run `yarn check:workflows` against a built export. The timeline contract also runs inside `make build`; CI runs browser acceptance after export. It checks ordering, continuous playback, keyboard phase inspection, visibility suspension, reduced motion, responsive captures, text exports, and the no-JavaScript fallback. The browser harness owns its clock; no test API ships in the application.

Export social video with `yarn export:workflow aws /tmp/planton-aws.mp4` (also `gcp`, `azure`, `cloudflare`, and `digitalocean`) , `yarn export:workflow delivery /tmp/planton-delivery.mp4`, or `yarn export:workflow agents /tmp/planton-agents.mp4`. `video/workflows.tsx` is the export-only Remotion adapter: 1080-square, 30 fps, H.264, with a PNG poster. The three Remotion packages are pinned together as development dependencies and are absent from the website import graph. The exporter uses Puppeteer's installed Chrome (or `PUPPETEER_EXECUTABLE_PATH`) and removes its temporary bundle.

Commit source, not generated videos. The existing R2 `site/` prefix is a deletion-enabled mirror: do not upload untracked generated exports there. Video publishing is a separate explicit step. Native web playback needs no CDN video download.

The explainers send two analytics events through `src/lib/analytics/`: `workflow_explainer_view` after one second of visible exposure and `workflow_explainer_cycle_complete` after a full timeline, each once per mounted story. Payloads contain only story id/version and motion mode. Seeking invalidates the current cycle for completion reporting; the next continuous cycle becomes eligible again. Static views never emit completion. These events measure exposure, not comprehension or attributable conversion lift.

## Media management

We store screenshots and image assets in Cloudflare R2, mirrored from the `content/` folder. This keeps the repo lean, provides CDN delivery, and ensures predictable URLs.

### Architecture

```
content/
├── assets/
│   ├── _inbox/           # Drop zone for raw images (gitignored)
│   ├── _rules/           # Cursor rules for asset management
│   └── images/           # Organized, processed images
└── ...

↓ syncs to ↓

assets.planton.ai/site/
├── assets/
│   └── images/           # Same structure as local
└── ...
```

**Mental model**: Everything in `content/assets/` is available at `https://assets.planton.ai/site/`.

### Adding images (recommended workflow)

1. **Drop images** in `content/assets/_inbox/`

2. **Invoke the cursor rule** with context:
   ```
   @process-planton-ai-images
   
   I've added screenshots of the deployment pipeline feature for Service Hub docs.
   ```

3. **The tool processes images**:
   - Compresses (jpegoptim for JPEG, pngquant for PNG)
   - Renames following convention: `YYYY-MM-DD-HHMMSS-context-description.ext`
   - Moves to appropriate folder
   - Uploads to R2

4. **Use the R2 URL** in docs/blog:
   ```md
   ![Pipeline overview](https://assets.planton.ai/site/images/service-hub/2025-12-31-103045-service-hub-pipeline-overview.png)
   ```

### One-time setup

```bash
# Install CLI tools
brew install jpegoptim pngquant awscli

# Create virtual environment and install Python dependencies
python3 -m venv .venv
source .venv/bin/activate
pip install -r tools/image_processor/requirements.txt

# Configure R2 access (get credentials from Cloudflare dashboard)
aws configure --profile r2
```

### Manual commands

```bash
# Activate virtual environment first
source .venv/bin/activate

# Check prerequisites
make check-images

# List inbox contents
make inbox

# Sync assets to R2
make sync-assets

# Process images with specific context
python -m tools.image_processor process -c "service-hub" -d "feature-name"
```

### Naming convention

```
YYYY-MM-DD-HHMMSS-context-description.ext
```

Examples:
- `2025-12-31-103045-service-hub-deployment-pipeline.png`
- `2025-12-31-143500-kubernetes-dashboard-pod-logs.png`

### Folder structure

| Local Path | R2 URL |
|------------|--------|
| `content/assets/images/service-hub/x.png` | `https://assets.planton.ai/site/images/service-hub/x.png` |

### Troubleshooting

- **Preflight check fails**: Run `make check-images` to see what's missing
- **R2 access denied**: Verify `aws configure list --profile r2` shows credentials
- **No images found**: Ensure images are in `content/assets/_inbox/` (not a subdirectory)

For detailed documentation, see `content/assets/_rules/README.md`.


## Homepage v6

The active homepage is `v6-2026-09-23`, with copy and internal source attribution in `src/data/homepage.ts`. Its source inventory, draft, handoff, and verification record live in `content/copywriting/_stage-area/2026-09-23-homepage/`. Homepage markdown and the llms.txt introduction render the same record; the older story remains the source for other story pages.

The hero is `HeroExperience` with a pure `HeroScene`; the product example is `ProductProof`, and controls and placement share `ControlOwnership`. Their copy lives in `src/data/homepage-experience.ts`, with its source and review record under `content/copywriting/_stage-area/2026-09-23-homepage-product-story/`. The supplied product capture is kept intact and explicitly distinguished from live deployment status. The symmetric hero uses the Planton mark without repeating its name; requests and results share the same connector lanes.

`ExperienceLink` renders Start Free, the primary door in every pair, and `DemoLink` the demo door beside it; each records a fixed placement label. All public website routes share the light appearance and one header: four plain links, Sign In, and Start Free, with an optional callback that attributes Start Free clicks on `/`. A signed-in visitor sees the way back to the console instead. The demo journey uses `LightMarketingSurface`. Resource icons retain their canonical colors; the AWS light-selector lettering is derived from the same provider paths.

The `/book-demo` payload and Cal.com destination are unchanged. The form now clearly hands off to scheduling; analytics (`src/lib/analytics/`) count a booking only on the SDK's accepted, non-payment-required booking event. No customer details or calendar event payloads enter analytics.

After `make build`, run `node scripts/check-homepage.mjs` for responsive captures and mocked conversion checks, and `node scripts/preview-homepage.mjs` for a local preview at port 4177. `HOMEPAGE_CAPTURES` changes the capture directory. Generate the social card with `node scripts/capture-homepage-og.mjs`; commit that PNG along with its editable source components. The browser checks mock all external traffic, including form submission and the scheduler.

Earlier landing versions are in git history, not in the tree. Other pages do not import version-specific components.

Canonical icons are selected from `catalog/<provider>/<kind>/logo.svg` and the existing provider marks. Run `node --experimental-strip-types scripts/generate-workflow-icons.mjs` after changing a story inventory; the build checks the generated `workflow-icons.ts` registry for drift. Embedded SVG bytes are shared with video exports; no runtime catalog or CDN request is needed. The layout module keeps authored positions separate from relationships. Any new relationship needs a source-backed explanation: typed output reference, explicit prerequisite, or grouped configuration dependency.

Run `node scripts/check-homepage-experience.mjs` for the hero, product proof, keyboard controls, responsive captures, zoom, and static fallbacks. `node scripts/measure-homepage.mjs /tmp/homepage-lab.json` records repeatable local LCP, CLS, sampled interaction timing, and JavaScript bytes; it is not field INP or a production-network benchmark. Export the hero with `yarn export:workflow hero /tmp/planton-hero.mp4`. Generated MP4s remain outside Git.
