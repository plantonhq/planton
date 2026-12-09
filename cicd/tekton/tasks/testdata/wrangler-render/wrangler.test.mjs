// Tests for the wrangler track's scripts: the bundle task's section
// resolution and module check, the render's mapping and refusals, its
// kustomize composition, and the upload's plan, write-once upload and
// record. Each script is extracted from its task YAML, so what runs here is
// exactly what a build runs; there is no second copy.
//
// Each fixture is a small Worker project with a real Wrangler config, and a
// wrangler-stub.json recording what wrangler 4.171.1's unstable_readConfig
// resolves for it (each section, with absolute paths written as
// <project>). The harness installs a stand-in wrangler package that serves
// those resolutions and, for `deploy --dry-run`, writes the files wrangler
// writes (index.js, index.js.map, README.md). kubectl and the AWS CLI are
// stand-ins too, recording what they were asked; the composition test runs
// the real `kubectl kustomize` when kubectl is installed.
//
// Run: node --test cicd/tekton/tasks/testdata/wrangler-render/wrangler.test.mjs
import { test } from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { spawnSync } from "node:child_process";
import { fileURLToPath } from "node:url";

const here = path.dirname(fileURLToPath(import.meta.url));
const tasksDir = path.resolve(here, "..", "..");
const ACCOUNT = "0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d";

// The script of one step, read from the task YAML: the block scalar under
// the step's `script: |`, de-indented.
function stepScript(taskFile, stepName) {
  const lines = fs.readFileSync(path.join(tasksDir, taskFile), "utf8").split("\n");
  const steps = lines.findIndex((l) => /^ {2}steps:\s*$/.test(l));
  const start = lines.findIndex((l, i) => i > steps && l.trim() === `- name: ${stepName}`);
  assert.ok(steps >= 0 && start > 0, `${taskFile} has no step ${stepName}`);
  const at = lines.findIndex((l, i) => i > start && /^\s*script: \|\s*$/.test(l));
  const keyIndent = lines[at].search(/\S/);
  const body = [];
  for (let i = at + 1; i < lines.length; i++) {
    const line = lines[i];
    if (line.trim() !== "" && line.search(/\S/) <= keyIndent) break;
    body.push(line);
  }
  while (body.length && body[body.length - 1].trim() === "") body.pop();
  const indent = Math.min(...body.filter((l) => l.trim()).map((l) => l.search(/\S/)));
  return body.map((l) => l.slice(indent)).join("\n") + "\n";
}

const scripts = {
  bundle: stepScript("wrangler-bundle.yaml", "bundle"),
  render: stepScript("wrangler-render.yaml", "render"),
  store: stepScript("wrangler-render.yaml", "store"),
  plan: stepScript("r2-upload.yaml", "plan"),
  upload: stepScript("r2-upload.yaml", "upload"),
  record: stepScript("r2-upload.yaml", "record"),
};

test("every tested script takes its inputs from the environment, never pasted Tekton references", () => {
  for (const [name, script] of Object.entries(scripts)) {
    assert.doesNotMatch(script, /\$\((params|workspaces|results|context)\./, `the ${name} script pastes a Tekton reference`);
  }
});

const STUB_API = `"use strict";
const fs = require("node:fs");
const path = require("node:path");
const project = path.resolve(__dirname, "..", "..");
const stub = JSON.parse(fs.readFileSync(path.join(project, "wrangler-stub.json"), "utf8"));
exports.unstable_readConfig = (args) => {
  const env = args.env ?? "";
  if (env && !stub.definedEnvironments.includes(env)) throw new Error(\`No environment found in configuration with name "\${env}".\`);
  return JSON.parse(JSON.stringify(stub.configs[env]).split("<project>").join(project));
};
`;

const STUB_CLI = `#!/usr/bin/env node
"use strict";
const fs = require("node:fs");
const path = require("node:path");
const project = path.resolve(__dirname, "..", "..", "..");
const args = process.argv.slice(2);
const env = (args.find((a) => a.startsWith("--env=")) || "--env=").slice("--env=".length);
const outdir = args[args.indexOf("--outdir") + 1];
const emitFile = path.join(project, "wrangler-emit.json");
const emit = fs.existsSync(emitFile) ? JSON.parse(fs.readFileSync(emitFile, "utf8")) : {};
fs.appendFileSync(path.join(project, "wrangler-calls.log"), args.join(" ") + "\\n");
for (const file of emit[env] || ["index.js", "index.js.map", "README.md"]) {
  fs.mkdirSync(path.dirname(path.join(outdir, file)), { recursive: true });
  fs.writeFileSync(path.join(outdir, file), "// " + file + " for --env=" + env + "\\n");
}
`;

// A copy of the fixture as the cloned workspace, with the stand-in wrangler
// installed the way the project's lockfile would. `resolve` edits the
// recorded top-level resolution, for a case that differs from the fixture by
// one key.
function workspace(fixture, { emit, resolve } = {}) {
  const dir = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), `wrangler-${fixture}-`)));
  fs.cpSync(path.join(here, fixture), dir, { recursive: true });
  const stub = JSON.parse(fs.readFileSync(path.join(dir, "wrangler-stub.json"), "utf8"));
  if (resolve) {
    resolve(stub.configs[""]);
    fs.writeFileSync(path.join(dir, "wrangler-stub.json"), JSON.stringify(stub));
  }
  const pkg = path.join(dir, "node_modules", "wrangler");
  fs.mkdirSync(path.join(pkg, "bin"), { recursive: true });
  fs.writeFileSync(path.join(pkg, "package.json"), JSON.stringify({
    name: "wrangler", version: stub.version, main: "index.js", bin: { wrangler: "bin/wrangler.js" },
    exports: { ".": "./index.js", "./package.json": "./package.json" },
  }));
  fs.writeFileSync(path.join(pkg, "index.js"), STUB_API);
  fs.writeFileSync(path.join(pkg, "bin", "wrangler.js"), STUB_CLI);
  if (emit) fs.writeFileSync(path.join(dir, "wrangler-emit.json"), JSON.stringify(emit));
  return dir;
}

function run(name, interpreter, env) {
  const file = path.join(fs.mkdtempSync(path.join(os.tmpdir(), "wrangler-step-")), name);
  fs.writeFileSync(file, scripts[name], { mode: 0o755 });
  const result = spawnSync(interpreter, [file], {
    encoding: "utf8",
    env: { PATH: process.env.PATH, HOME: os.tmpdir(), ...env },
  });
  return { status: result.status, stdout: result.stdout, stderr: result.stderr, output: result.stdout + result.stderr };
}

const node = (name, env) => run(name, process.execPath, env);
const bash = (name, env) => run(name, "bash", env);

function bundleAndRender(fixture, { environments, sections = "", account = ACCOUNT, emit, resolve } = {}) {
  const dir = workspace(fixture, { emit, resolve });
  const env = { SOURCE_PATH: dir, PROJECT_ROOT: ".", WRANGLER_ENVIRONMENTS: environments };
  const bundle = node("bundle", { ...env, WRANGLER_ENVIRONMENT_SECTIONS: sections, WRANGLER_CONFIG_PATH: "" });
  const render = bundle.status === 0 ? node("render", { ...env, WRANGLER_ACCOUNT_ID: account }) : null;
  const out = path.join(dir, ".wrangler-out");
  return {
    dir, bundle, render,
    manifest: (e) => JSON.parse(fs.readFileSync(path.join(out, e, "worker", "cloudflare-worker.yaml"), "utf8")),
    resolved: (e) => JSON.parse(fs.readFileSync(path.join(out, e, "resolved.json"), "utf8")),
    calls: () => (fs.existsSync(path.join(dir, "wrangler-calls.log")) ? fs.readFileSync(path.join(dir, "wrangler-calls.log"), "utf8") : ""),
  };
}

const succeeded = (step) => assert.equal(step.status, 0, step.output);
function refused(step, ...phrases) {
  assert.notEqual(step.status, 0, `the step passed, want a refusal:\n${step.output}`);
  for (const phrase of phrases) assert.ok(step.stderr.includes(phrase), `the refusal does not say ${JSON.stringify(phrase)}:\n${step.stderr}`);
}

test("a staging section and the top level each render their own Worker", () => {
  const r = bundleAndRender("staging-and-top-level", { environments: "staging production" });
  succeeded(r.bundle);
  succeeded(r.render);
  assert.match(r.calls(), /--env=staging --outdir \S+\/staging\n/);
  assert.match(r.calls(), /--env= --outdir \S+\/production\n/);

  const staging = r.manifest("staging");
  assert.equal(staging.apiVersion, "cloudflare.planton.dev/v1alpha1");
  assert.equal(staging.kind, "CloudflareWorker");
  assert.deepEqual(staging.metadata, { name: "shop-staging", env: "staging" });
  assert.deepEqual(staging.spec, {
    accountId: ACCOUNT,
    workerName: "shop-staging",
    compatibilityDate: "2025-06-01",
    compatibilityFlags: ["nodejs_compat"],
    mainModule: "index.js",
    // vars are not inherited: the section's own, and only those.
    vars: { LOG_LEVEL: "debug" },
    kvNamespaces: [{ name: "CACHE", namespaceId: { value: "7c3b1f0e2d4a4b6c8e9f0a1b2c3d4e5f" } }],
    workersDev: { enabled: true },
    assets: {
      bindingName: "ASSETS",
      config: { notFoundHandling: "single-page-application", headers: "/*\n  X-Frame-Options: DENY\n" },
    },
    keepBindings: ["secret_text"],
  });

  const production = r.manifest("production");
  assert.deepEqual(production.metadata, { name: "shop", env: "production" });
  assert.deepEqual(production.spec.vars, { LOG_LEVEL: "info" });
  assert.deepEqual(production.spec.jsonBindings, [{ name: "FEATURES", json: '{"checkout":true}' }]);
  assert.deepEqual(production.spec.kvNamespaces, [{ name: "CACHE", namespaceId: { value: "0f2ac74b498b48028cb68387c421e279" } }]);
  assert.deepEqual(production.spec.workersDev, { enabled: true });

  assert.deepEqual(r.resolved("production"), {
    worker_name: "shop",
    main_module: "index.js",
    assets_dir: path.join(r.dir, "public"),
    assets_from: "./public",
    // .assetsignore keeps *.map and drafts/ out; _headers is a setting.
    assets_files: ["app.js", "index.html"],
    required_secrets: [],
  });
});

test("Planton's prod renders the config's mapped [env.production], found as wrangler.jsonc", () => {
  const r = bundleAndRender("mapped-prod", { environments: "prod", sections: "prod=production" });
  succeeded(r.bundle);
  succeeded(r.render);
  assert.match(r.calls(), /wrangler\.jsonc --env=production /);
  const prod = r.manifest("prod");
  assert.deepEqual(prod.metadata, { name: "api-production", env: "prod" });
  assert.deepEqual(prod.spec.routes, [{ zoneId: { value: "9d2b6f4c1a7e4c3b8f5a6d7e8c9b0a1f" }, pattern: "api.example.com/*" }]);
  assert.deepEqual(prod.spec.vars, { MODE: "production" });
  // A routed Worker keeps workers.dev off unless the config turns it on.
  assert.deepEqual(prod.spec.workersDev, { enabled: false });
});

test("two environments left without a section are refused before anything bundles", () => {
  const r = bundleAndRender("two-top-level", { environments: "staging prod" });
  refused(r.bundle, 'Planton environments "staging", "prod" have no [env.<name>] section', "deploy.wrangler.environments");
  assert.equal(r.calls(), "");
});

test("a pair that claims the top level leaves the other sectionless environments out", () => {
  const r = bundleAndRender("staging-and-top-level", { environments: "dev staging production", sections: "production=" });
  succeeded(r.bundle);
  succeeded(r.render);
  assert.match(r.bundle.stdout, /dev: no section of wrangler\.toml deploys to it, so it is skipped\./);
  assert.doesNotMatch(r.calls(), /\/dev\n/);
  assert.match(r.calls(), /--env= --outdir \S+\/production\n/);
  assert.equal(fs.existsSync(path.join(r.dir, ".wrangler-out", "dev")), false);
});

test("a mapped section the config does not define is refused", () => {
  const r = bundleAndRender("staging-and-top-level", { environments: "staging production", sections: "production=prod" });
  refused(r.bundle, 'maps "production" to [env.prod]', "it defines: staging");
});

test("a bundle of more than one module is refused, naming the files", () => {
  const r = bundleAndRender("multi-module", { environments: "prod", emit: { "": ["index.js", "index.js.map", "chunk-1a2b.js", "README.md"] } });
  refused(r.bundle, 'Planton environment "prod" bundles to more than one module', "chunk-1a2b.js");
});

test("a resolved key the spec cannot express stops the build, naming the key and the environment", () => {
  const r = bundleAndRender("unexpressible-key", { environments: "prod" });
  succeeded(r.bundle);
  refused(r.render, 'Planton environment "prod"', "queues.consumers");
});

test("a var that looks like a Planton secret reference is refused, without echoing it", () => {
  const r = bundleAndRender("secret-var", { environments: "prod" });
  succeeded(r.bundle);
  refused(r.render, "vars.STRIPE_KEY looks like a Planton secret reference", "secrets.required");
  assert.ok(!r.render.output.includes("stripe-key"), "the refusal echoes the var's value");
});

test("a config naming another account than the service's is refused", () => {
  const r = bundleAndRender("account-mismatch", { environments: "prod" });
  succeeded(r.bundle);
  refused(r.render, "names account ffffffffffffffffffffffffffffffff", `deploys to account ${ACCOUNT}`);
});

test("every binding kind, routes and runtime settings map field for field", () => {
  const r = bundleAndRender("bindings-and-routes", { environments: "prod" });
  succeeded(r.bundle);
  succeeded(r.render);
  // UPDATE_GOLDEN=1 rewrites the expected manifest; review its diff.
  const golden = path.join(here, "bindings-and-routes", "expected.prod.json");
  if (process.env.UPDATE_GOLDEN) fs.writeFileSync(golden, JSON.stringify(r.manifest("prod"), null, 2) + "\n");
  assert.deepEqual(r.manifest("prod"), JSON.parse(fs.readFileSync(golden, "utf8")));
  assert.deepEqual(r.resolved("prod").required_secrets, ["STRIPE_KEY"]);
});

test("the Worker settings beside the bindings map field for field, every false carried as written", () => {
  const r = bundleAndRender("worker-settings", { environments: "prod" });
  succeeded(r.bundle);
  succeeded(r.render);
  assert.deepEqual(r.manifest("prod").spec, {
    accountId: ACCOUNT,
    workerName: "settings",
    compatibilityDate: "2025-06-01",
    mainModule: "index.js",
    durableObjects: [{ name: "ROOMS", className: "Room", scriptName: { value: "rooms" } }],
    r2Buckets: [{ name: "ARCHIVE", bucketName: { value: "archive" }, jurisdiction: "us" }],
    k2: [{ name: "EVENTS", stream: "5f0c7e2a9b8d4c1e" }],
    artifacts: [{ name: "BUILDS", namespace: "build-artifacts" }],
    flagship: [{ name: "FLAGS", appId: "app-checkout" }],
    workerLoaders: [{ name: "LOADER" }],
    codeUpdateStrategy: { mode: "deferred", maxDelay: 30 },
    observability: {
      enabled: true,
      redactQueryString: false,
      issues: { enabled: false },
      logs: { enabled: true, invocationLogs: true, persist: false },
    },
    // A custom domain's toggles are carried when the config writes them,
    // false included; one it leaves out keeps Cloudflare's default.
    customDomains: [
      { hostname: "app.example.com", enabled: false, previewsEnabled: true },
      { hostname: "www.example.com", previewsEnabled: false },
    ],
    workersDev: { enabled: false },
    assets: { config: { basePath: "/docs/" } },
    keepBindings: ["secret_text"],
  });
});

test("a pattern route naming a custom-domain toggle is refused, naming it", () => {
  const r = bundleAndRender("worker-settings", {
    environments: "prod",
    resolve: (config) => { config.routes = [{ pattern: "api.example.com/*", zone_id: "9d2b6f4c1a7e4c3b8f5a6d7e8c9b0a1f", enabled: false }]; },
  });
  succeeded(r.bundle);
  refused(r.render, "routes[0].enabled applies only to a custom domain");
});

test("a custom domain that routes neither its hostname nor its previews is refused", () => {
  const r = bundleAndRender("worker-settings", {
    environments: "prod",
    resolve: (config) => { config.routes = [{ pattern: "app.example.com", custom_domain: true, enabled: false }]; },
  });
  succeeded(r.bundle);
  refused(r.render, 'turns off routing for "app.example.com" without turning on its previews');
});

test("a Flagship binding with no app id, and a code update strategy with no mode, are refused", () => {
  const flagship = bundleAndRender("worker-settings", {
    environments: "prod",
    resolve: (config) => { config.flagship = [{ binding: "FLAGS" }]; },
  });
  succeeded(flagship.bundle);
  refused(flagship.render, "flagship[0].app_id is missing", "set the Flagship app's id");

  const strategy = bundleAndRender("worker-settings", {
    environments: "prod",
    resolve: (config) => { config.durable_objects.code_update_strategy = { max_delay: 30 }; },
  });
  succeeded(strategy.bundle);
  refused(strategy.render, "durable_objects.code_update_strategy.mode is missing");
});

test("a Cloudflare Stream video binding is still refused: a Worker has no such binding", () => {
  const r = bundleAndRender("worker-settings", {
    environments: "prod",
    resolve: (config) => { config.stream = { binding: "VIDEO" }; },
  });
  succeeded(r.bundle);
  refused(r.render, 'Planton environment "prod"', "stream is set, and a CloudflareWorker has no field for it");
});

// A kubectl that records what it was asked, running the real kustomize.
function stubKubectl(dir) {
  const bin = path.join(dir, "stub-bin");
  fs.mkdirSync(bin, { recursive: true });
  fs.writeFileSync(path.join(bin, "kubectl"), `#!/usr/bin/env node
const fs = require("node:fs");
const { spawnSync } = require("node:child_process");
const args = process.argv.slice(2);
if (args[0] === "kustomize") {
  const r = spawnSync(process.env.REAL_KUBECTL || "false", args, { stdio: "inherit" });
  process.exit(r.status === null ? 1 : r.status);
}
if (args[0] === "create") process.stdout.write(JSON.stringify(args));
if (args[0] === "apply") fs.writeFileSync(process.env.STUB_APPLIED, fs.readFileSync(0, "utf8"));
if (args[0] === "label") fs.appendFileSync(process.env.STUB_LABELS, args.join(" ") + "\\n");
`, { mode: 0o755 });
  return { PATH: `${bin}${path.delimiter}${process.env.PATH}`, STUB_APPLIED: path.join(dir, "applied.json"), STUB_LABELS: path.join(dir, "labels.log") };
}

const realKubectl = (() => {
  const r = spawnSync("sh", ["-c", "command -v kubectl"], { encoding: "utf8" });
  return r.status === 0 ? r.stdout.trim() : "";
})();

test("the store step composes the Worker through the team's overlay, and stores it alone where there is none", { skip: !realKubectl && "kubectl is not installed" }, () => {
  const r = bundleAndRender("kustomize-overlay", { environments: "prod dev" });
  succeeded(r.bundle);
  succeeded(r.render);
  const kubectl = stubKubectl(r.dir);
  const store = bash("store", {
    ...kubectl, REAL_KUBECTL: realKubectl, SOURCE_PATH: r.dir, PROJECT_ROOT: ".", KUSTOMIZE_BASE_DIRECTORY: "_kustomize",
    WRANGLER_ENVIRONMENTS: "prod dev", CONFIG_MAP_NAME: "site-manifests", CONFIG_MAP_NAMESPACE: "run-ns",
    OWNER_LABEL_KEY: "planton.ai/owner", OWNER_LABEL_VALUE: "site",
  });
  succeeded(store);
  const args = JSON.parse(fs.readFileSync(kubectl.STUB_APPLIED, "utf8"));
  assert.deepEqual(args.slice(0, 8), ["create", "configmap", "site-manifests", "--namespace", "run-ns", "--dry-run=client", "-o", "yaml"]);
  const keys = Object.fromEntries(args.slice(8).map((a) => {
    const [, key, value] = a.match(/^--from-literal=([^=]+)=(.*)$/);
    return [key, Buffer.from(value, "base64").toString("utf8")];
  }));
  assert.deepEqual(Object.keys(keys), ["prod", "dev"]);
  // prod: the team's base and the Worker, patched by the overlay.
  assert.match(keys.prod, /kind: CloudflareDnsRecord/);
  assert.match(keys.prod, /kind: CloudflareWorker/);
  assert.match(keys.prod, /workerName: site\n/);
  assert.match(keys.prod, /usageModel: standard/);
  // dev: the Worker alone.
  assert.doesNotMatch(keys.dev, /CloudflareDnsRecord|usageModel/);
  assert.match(keys.dev, /workerName: site-dev\n/);
  assert.match(fs.readFileSync(kubectl.STUB_LABELS, "utf8"), /planton\.ai\/owner=site --overwrite/);
});

// An AWS CLI that keeps objects in a folder, honouring head-object's
// --query Metadata.sha256 and put-object's --if-none-match the way R2 does.
function stubAws(dir) {
  const bin = path.join(dir, "aws-bin");
  fs.mkdirSync(bin, { recursive: true });
  fs.writeFileSync(path.join(bin, "aws"), `#!/usr/bin/env node
const fs = require("node:fs");
const path = require("node:path");
const args = process.argv.slice(2);
const opt = (name) => { const i = args.indexOf(name); return i < 0 ? undefined : args[i + 1]; };
if (process.env.AWS_ACCESS_KEY_ID !== "test-access-key" || process.env.AWS_SECRET_ACCESS_KEY !== "test-secret-key") { console.error("bad credentials"); process.exit(255); }
fs.appendFileSync(process.env.STUB_AWS_LOG, args.join(" ") + "\\n");
const object = path.join(process.env.STUB_R2, opt("--bucket"), opt("--key"));
const meta = object + ".meta.json";
if (args[1] === "head-object") {
  if (!fs.existsSync(meta)) { console.error("An error occurred (404) when calling the HeadObject operation: Not Found"); process.exit(254); }
  process.stdout.write((JSON.parse(fs.readFileSync(meta, "utf8")).sha256 || "None") + "\\n");
} else if (args[1] === "put-object") {
  if (fs.existsSync(meta)) { console.error("An error occurred (PreconditionFailed) when calling the PutObject operation"); process.exit(254); }
  fs.mkdirSync(path.dirname(object), { recursive: true });
  fs.copyFileSync(opt("--body"), object);
  fs.writeFileSync(meta, JSON.stringify({ sha256: (opt("--metadata") || "").replace(/^sha256=/, "") }));
}
`, { mode: 0o755 });
  const creds = path.join(dir, "r2-credentials");
  fs.mkdirSync(creds);
  fs.writeFileSync(path.join(creds, "access-key-id"), "test-access-key\n");
  fs.writeFileSync(path.join(creds, "secret-access-key"), "test-secret-key\n");
  fs.writeFileSync(path.join(creds, "endpoint"), "");
  return {
    PATH: `${bin}${path.delimiter}${process.env.PATH}`, R2_CREDENTIALS_PATH: creds, STUB_R2: path.join(dir, "r2"),
    STUB_AWS_LOG: path.join(dir, "aws.log"), CLOUDFLARE_ACCOUNT_ID: ACCOUNT, R2_BUCKET: "acme-builds",
  };
}

test("the upload plans, uploads write-once, skips on rerun, refuses changed content, and records each environment", () => {
  const r = bundleAndRender("staging-and-top-level", { environments: "staging production" });
  succeeded(r.render);
  const envs = { SOURCE_PATH: r.dir, WRANGLER_ENVIRONMENTS: "staging production" };
  succeeded(node("plan", { ...envs, R2_PREFIX: "acme/shop/abc123/" }));
  const record = JSON.parse(fs.readFileSync(path.join(r.dir, ".wrangler-out", "production", "bundle.json"), "utf8"));
  assert.deepEqual({ ...record, bundle_sha256: undefined }, {
    worker_name: "shop", main_module: "index.js", bundle_key: "acme/shop/abc123/production/index.js", bundle_sha256: undefined,
    asset_count: 2, assets_prefix: "acme/shop/abc123/production/assets/", assets_from: "./public", required_secrets: [],
  });
  assert.match(record.bundle_sha256, /^[0-9a-f]{64}$/);

  const aws = stubAws(r.dir);
  const first = bash("upload", { ...envs, ...aws });
  succeeded(first);
  assert.match(first.stdout, /production: 3 objects uploaded, 0 already in R2/);
  assert.ok(fs.existsSync(path.join(aws.STUB_R2, "acme-builds", "acme/shop/abc123/production/assets/index.html")));
  assert.match(fs.readFileSync(aws.STUB_AWS_LOG, "utf8"), new RegExp(`--endpoint-url https://${ACCOUNT}\\.r2\\.cloudflarestorage\\.com`));
  assert.ok(!first.output.includes("test-secret-key") && !first.output.includes("test-access-key"), "the upload echoed the key");

  const rerun = bash("upload", { ...envs, ...aws });
  succeeded(rerun);
  assert.match(rerun.stdout, /production: 0 objects uploaded, 3 already in R2/);

  const meta = path.join(aws.STUB_R2, "acme-builds", "acme/shop/abc123/staging/index.js.meta.json");
  fs.writeFileSync(meta, JSON.stringify({ sha256: "0".repeat(64) }));
  refused(bash("upload", { ...envs, ...aws }), "R2 already holds acme-builds/acme/shop/abc123/staging/index.js with other content");

  const kubectl = stubKubectl(r.dir);
  succeeded(bash("record", { ...envs, ...kubectl, CONFIG_MAP_NAME: "shop-bundles", CONFIG_MAP_NAMESPACE: "run-ns", OWNER_LABEL_KEY: "", OWNER_LABEL_VALUE: "" }));
  const args = JSON.parse(fs.readFileSync(kubectl.STUB_APPLIED, "utf8"));
  assert.deepEqual(args.slice(8), [
    `--from-file=staging=${r.dir}/.wrangler-out/staging/bundle.json`,
    `--from-file=production=${r.dir}/.wrangler-out/production/bundle.json`,
  ]);
});

test("the plan refuses an asset path out of the assets folder, and a link to a file outside the repository", () => {
  const r = bundleAndRender("staging-and-top-level", { environments: "production" });
  succeeded(r.render);
  const resolvedFile = path.join(r.dir, ".wrangler-out", "production", "resolved.json");
  const resolved = JSON.parse(fs.readFileSync(resolvedFile, "utf8"));
  const envs = { SOURCE_PATH: r.dir, WRANGLER_ENVIRONMENTS: "production", R2_PREFIX: "acme/shop/abc123/" };

  fs.writeFileSync(resolvedFile, JSON.stringify({ ...resolved, assets_files: ["../wrangler.toml"] }));
  refused(node("plan", envs), 'the asset path "../wrangler.toml" is not a plain relative path');

  // A link to a file in the repository is uploaded as that file, as wrangler does.
  fs.symlinkSync(path.join(r.dir, "wrangler.toml"), path.join(r.dir, "public", "linked.txt"));
  fs.writeFileSync(resolvedFile, JSON.stringify({ ...resolved, assets_files: ["linked.txt"] }));
  succeeded(node("plan", envs));
  assert.match(fs.readFileSync(path.join(r.dir, ".wrangler-out", "production", "upload.tsv"), "utf8"), new RegExp(`assets/linked\\.txt\t${r.dir}/wrangler\\.toml\t`));

  const outside = path.join(fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), "outside-"))), "key");
  fs.writeFileSync(outside, "not the team's to read\n");
  fs.symlinkSync(outside, path.join(r.dir, "public", "escape.txt"));
  fs.writeFileSync(resolvedFile, JSON.stringify({ ...resolved, assets_files: ["escape.txt"] }));
  refused(node("plan", envs), "the asset escape.txt is not a regular file inside the repository");

  fs.writeFileSync(resolvedFile, JSON.stringify({ ...resolved, assets_dir: os.tmpdir() }));
  refused(node("plan", envs), "is outside the repository");

  refused(node("plan", { ...envs, R2_PREFIX: "acme/shop" }), "must be a relative key prefix ending in '/'");
});
