// Tests for the android track's scripts: the build's plan (the project's
// shape, the Gradle task, the Flutter version, the lockfile, the throwaway
// signing files), the build step around a stand-in Gradle, the Gradle init
// script, the signing with a real keytool and jarsigner, the check's
// refusals, and the upload's plan, write-once upload and record. Each script
// is extracted from its task YAML, so what runs here is exactly what a build
// runs; there is no second copy.
//
// The fixtures are real projects: flutter-kts (Flutter's Kotlin template
// with its documented key.properties signing and one plugin), flutter-groovy
// (the Groovy DSL, Flutter pinned in .fvmrc), gradle-native (AGP 8, two
// flavors, a CI-style release key) and react-native (enough of one to be
// detected). As in a real repository, no fixture commits a Gradle wrapper
// (Flutter's template ignores it; Flutter writes one): the tests give each
// copy a stand-in gradlew, and the Docker proof generates a real one.
//
// Stand-ins: bundletool (a `java` on PATH that prints a recorded manifest),
// Gradle, kubectl, and Cloud Storage (fetch, replaced before the upload
// script runs). keytool, jarsigner, zip and unzip are the real ones, so the
// signing and the signature checks are real.
//
// Run: node --test cicd/tekton/tasks/testdata/android/android.test.mjs
import { test } from "node:test";
import assert from "node:assert/strict";
import crypto from "node:crypto";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { spawnSync } from "node:child_process";
import { fileURLToPath } from "node:url";

const here = path.dirname(fileURLToPath(import.meta.url));
const tasksDir = path.resolve(here, "..", "..");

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

// A stepTemplate env value of a task, as the YAML sets it.
function templateEnv(taskFile, name) {
  const text = fs.readFileSync(path.join(tasksDir, taskFile), "utf8");
  const m = text.match(new RegExp(`- name: ${name}\\n\\s+value: "?([^"\\n]+)"?`));
  assert.ok(m, `${taskFile} sets no ${name}`);
  return m[1];
}

const scripts = {
  plan: stepScript("android-build.yaml", "plan"),
  flutterSdk: stepScript("android-build.yaml", "flutter-sdk"),
  build: stepScript("android-build.yaml", "build"),
  sign: stepScript("android-sign.yaml", "sign"),
  bundletool: stepScript("android-check.yaml", "bundletool"),
  check: stepScript("android-check.yaml", "check"),
  uploadPlan: stepScript("app-upload.yaml", "plan"),
  upload: stepScript("app-upload.yaml", "upload"),
  record: stepScript("app-upload.yaml", "record"),
};
const FLUTTER_DEFAULT = templateEnv("android-build.yaml", "FLUTTER_DEFAULT_VERSION");

test("every tested script takes its inputs from the environment, never pasted Tekton references", () => {
  for (const [name, script] of Object.entries(scripts)) {
    assert.doesNotMatch(script, /\$\((params|workspaces|results|context|tasks)\./, `the ${name} script pastes a Tekton reference`);
  }
});

const tmp = (prefix) => fs.mkdtempSync(path.join(os.tmpdir(), `android-${prefix}-`));

// A fresh repository holding a copy of a fixture at rel (the project root),
// with a stand-in gradlew where a Gradle project would commit one.
function repoWith(fixture, { rel = ".", gradlew = true, extra = {} } = {}) {
  const repo = tmp("repo");
  const project = path.join(repo, rel);
  fs.cpSync(path.join(here, fixture), project, { recursive: true });
  if (gradlew) {
    const root = fs.existsSync(path.join(project, "android")) ? path.join(project, "android") : project;
    fs.writeFileSync(path.join(root, "gradlew"), "#!/bin/sh\necho stand-in gradlew\n", { mode: 0o755 });
  }
  for (const [file, content] of Object.entries(extra)) {
    fs.mkdirSync(path.dirname(path.join(repo, file)), { recursive: true });
    fs.writeFileSync(path.join(repo, file), content);
  }
  return repo;
}

function runScript(script, { interpreter = "node", env = {}, args = [], cwd } = {}) {
  const dir = tmp("script");
  const file = path.join(dir, interpreter === "node" ? "script.cjs" : "script.sh");
  fs.writeFileSync(file, script);
  const run = spawnSync(interpreter, [...args, file], {
    cwd: cwd || dir,
    encoding: "utf8",
    env: { PATH: process.env.PATH, HOME: dir, ...env },
  });
  return { status: run.status, out: (run.stdout || "") + (run.stderr || ""), stdout: run.stdout, stderr: run.stderr };
}

function plan(repo, env = {}) {
  const result = tmp("results");
  const run = runScript(scripts.plan, {
    env: {
      SOURCE_PATH: repo,
      PROJECT_ROOT: ".",
      ANDROID_PROJECT: "",
      ANDROID_MODULE: "app",
      ANDROID_FLAVOR: "",
      ANDROID_VERSION_CODE: "212",
      FLUTTER_DEFAULT_VERSION: FLUTTER_DEFAULT,
      PROJECT_RESULT: path.join(result, "project"),
      ...env,
    },
  });
  const planFile = path.join(repo, ".android-out", "plan.json");
  return {
    ...run,
    plan: run.status === 0 ? JSON.parse(fs.readFileSync(planFile, "utf8")) : null,
    projectResult: fs.existsSync(path.join(result, "project")) ? fs.readFileSync(path.join(result, "project"), "utf8") : null,
  };
}

const readProperties = (file) => Object.fromEntries(
  fs.readFileSync(file, "utf8").split("\n").filter((l) => l && !l.startsWith("#")).map((l) => [l.slice(0, l.indexOf("=")), l.slice(l.indexOf("=") + 1)]),
);

test("a Flutter app with the Kotlin DSL: the track's Flutter, and a throwaway key.properties its configuration reads", () => {
  const repo = repoWith("flutter-kts", { gradlew: false });
  const run = plan(repo);
  assert.equal(run.status, 0, run.out);
  assert.equal(run.projectResult, "flutter");
  assert.equal(run.plan.project, "flutter");
  assert.deepEqual(run.plan.flutter, { version: FLUTTER_DEFAULT, source: "the track's default" });
  assert.equal(run.plan.android_root, path.join(fs.realpathSync(repo), "android"));
  assert.equal(path.basename(run.plan.module_build_file), "build.gradle.kts");
  assert.equal(run.plan.variant, "release");
  assert.deepEqual(run.plan.throwaway, ["android/key.properties"]);
  const props = readProperties(path.join(repo, "android", "key.properties"));
  assert.deepEqual(Object.keys(props).sort(), ["keyAlias", "keyPassword", "storeFile", "storePassword"]);
  assert.ok(fs.existsSync(props.storeFile), "the throwaway keystore it names exists");
  const list = spawnSync("keytool", ["-list", "-keystore", props.storeFile, "-storepass", props.storePassword], { encoding: "utf8" });
  assert.equal(list.status, 0, list.stderr);
  assert.match(list.stdout, new RegExp(`${props.keyAlias}, .*PrivateKeyEntry`));
  assert.match(run.out, /Wrote a throwaway android\/key.properties/);
  assert.match(run.out, /flutter build appbundle --release --build-number 212/);
});

test("a Flutter app with the Groovy DSL builds the Flutter its .fvmrc pins, over pubspec's range", () => {
  const repo = repoWith("flutter-groovy", { gradlew: false });
  const run = plan(repo);
  assert.equal(run.status, 0, run.out);
  assert.deepEqual(run.plan.flutter, { version: "3.50.3", source: ".fvmrc" });
  assert.equal(path.basename(run.plan.module_build_file), "build.gradle");
  assert.deepEqual(run.plan.throwaway, ["android/key.properties"]);
});

test("the Flutter version: pubspec's one exact version, else the default for a range; .fvmrc found up to the repository root; a channel refused", () => {
  const exact = repoWith("flutter-kts", { gradlew: false });
  fs.writeFileSync(path.join(exact, "pubspec.yaml"), fs.readFileSync(path.join(exact, "pubspec.yaml"), "utf8").replace("  sdk: ^3.14.0\n", "  sdk: ^3.14.0\n  flutter: \"3.50.2\" # pinned\n"));
  assert.deepEqual(plan(exact).plan.flutter, { version: "3.50.2", source: "pubspec.yaml" });

  const range = repoWith("flutter-kts", { gradlew: false });
  fs.writeFileSync(path.join(range, "pubspec.yaml"), fs.readFileSync(path.join(range, "pubspec.yaml"), "utf8").replace("  sdk: ^3.14.0\n", "  sdk: ^3.14.0\n  flutter: '>=3.40.0 <4.0.0'\n"));
  assert.deepEqual(plan(range).plan.flutter, { version: FLUTTER_DEFAULT, source: "the track's default" });

  const monorepo = repoWith("flutter-kts", { rel: "apps/store", gradlew: false, extra: { ".fvmrc": '{"flutter": "3.47.9@stable"}' } });
  const inMonorepo = plan(monorepo, { PROJECT_ROOT: "apps/store" });
  assert.equal(inMonorepo.status, 0, inMonorepo.out);
  assert.deepEqual(inMonorepo.plan.flutter, { version: "3.47.9", source: ".fvmrc" });
  assert.deepEqual(inMonorepo.plan.throwaway, ["apps/store/android/key.properties"]);

  const channel = repoWith("flutter-kts", { gradlew: false, extra: { ".fvmrc": '{"flutter": "stable"}' } });
  const refused = plan(channel);
  assert.equal(refused.status, 1);
  assert.match(refused.out, /\.fvmrc names "stable", which is not one Flutter release/);
});

test("a native Gradle app builds the flavor's release task, with no throwaway file when it reads none", () => {
  const repo = repoWith("gradle-native");
  const run = plan(repo, { ANDROID_FLAVOR: "paid" });
  assert.equal(run.status, 0, run.out);
  assert.equal(run.plan.project, "gradle");
  assert.equal(run.plan.gradle_task, ":app:bundlePaidRelease");
  assert.equal(run.plan.variant, "paidRelease");
  assert.equal(run.plan.gradle_version, "8.14.9");
  assert.deepEqual(run.plan.throwaway, []);
  assert.equal(run.plan.flutter, null);
  assert.match(run.out, /Builds :app:bundlePaidRelease, version code 212 \(PLANTON_VERSION_CODE\)/);
});

test("a React Native app is detected from package.json and installs from its lockfile", () => {
  const repo = repoWith("react-native");
  const run = plan(repo);
  assert.equal(run.status, 0, run.out);
  assert.equal(run.plan.project, "react_native");
  assert.equal(run.plan.gradle_task, ":app:bundleRelease");
  assert.deepEqual(run.plan.lockfile, { dir: fs.realpathSync(repo), file: "package-lock.json" });
  assert.deepEqual(run.plan.throwaway, []);
});

test("the plan refuses, by name, what no build could honour", () => {
  const cases = [
    [repoWith("gradle-native"), { ANDROID_VERSION_CODE: "0" }, /"0" is not a version code Google Play takes/],
    [repoWith("gradle-native"), { ANDROID_VERSION_CODE: "2100000001" }, /"2100000001" is not a version code/],
    [repoWith("gradle-native"), { ANDROID_PROJECT: "ionic" }, /"ionic" is not an Android project shape/],
    [repoWith("gradle-native"), { ANDROID_PROJECT: "flutter" }, /builds a Flutter project, but there is no pubspec.yaml/],
    [repoWith("gradle-native", { gradlew: false }), {}, /There is no Gradle wrapper \(gradlew\) in \./],
    [repoWith("gradle-native"), { ANDROID_MODULE: "phone" }, /The module 'phone' has no build.gradle/],
    [repoWith("gradle-native"), { ANDROID_FLAVOR: "paid-tier" }, /"paid-tier" is not a product flavor name/],
    [repoWith("gradle-native"), { PROJECT_ROOT: "../.." }, /resolves outside the repository/],
    [repoWith("flutter-kts", { rel: "app", gradlew: false }), {}, /There is no settings.gradle or settings.gradle.kts in \., so there is no Android project there to build\. If this is a Flutter or React Native app, set the project root/],
  ];
  for (const [repo, env, want] of cases) {
    const run = plan(repo, env);
    assert.equal(run.status, 1, `${JSON.stringify(env)} passed:\n${run.out}`);
    assert.match(run.out, want);
    assert.doesNotMatch(run.out, /at .*script\.cjs/, "a refusal is a sentence, not a stack trace");
  }
  const rnNoLock = repoWith("react-native");
  fs.rmSync(path.join(rnNoLock, "package-lock.json"));
  assert.match(plan(rnNoLock).out, /No lockfile \(package-lock.json, yarn.lock or pnpm-lock.yaml\)/);
});

test("the init script clears every signing config through AGP's public finalizeDsl, for every application project", () => {
  const m = scripts.build.match(/<<'GRADLE'\n([\s\S]*?)\nGRADLE\n/);
  assert.ok(m, "the build step writes no init script");
  const init = m[1];
  assert.match(init, /allprojects \{ p ->/);
  assert.match(init, /plugins\.withId\("com\.android\.application"\)/);
  assert.match(init, /extensions\.findByName\("androidComponents"\)/);
  assert.match(init, /finalizeDsl\(\{ android ->[\s\S]*\} as Action\)/);
  for (const clear of ["clearSigning(android.defaultConfig)", "android.productFlavors.each { clearSigning(it) }", "android.buildTypes.each { clearSigning(it) }"]) {
    assert.ok(init.includes(clear), `the init script does not say ${clear}`);
  }
  assert.match(scripts.build, /cat > "\$GRADLE_USER_HOME\/init\.d\/planton-unsigned-release\.gradle"/);
});

// The build step around a stand-in Gradle: the wrapper checks it was handed
// Planton's version code and the init script, and leaves a bundle and a
// mapping file where AGP leaves them.
test("the build runs the planned Gradle task with Planton's version code and the init script, and leaves one bundle and its mapping", () => {
  const repo = repoWith("gradle-native");
  assert.equal(plan(repo, { ANDROID_FLAVOR: "paid" }).status, 0);
  fs.writeFileSync(path.join(repo, "gradlew"), `#!/usr/bin/env bash
set -eu
[[ "$*" == "--no-daemon :app:bundlePaidRelease" ]] || { echo "gradlew got: $*" >&2; exit 3; }
[[ "$PLANTON_VERSION_CODE" == 212 ]] || { echo "no PLANTON_VERSION_CODE" >&2; exit 4; }
grep -q finalizeDsl "$GRADLE_USER_HOME/init.d/planton-unsigned-release.gradle" || { echo "no init script" >&2; exit 5; }
mkdir -p app/build/outputs/bundle/paidRelease app/build/outputs/mapping/paidRelease app/build/outputs/bundle/freeRelease
echo paid > app/build/outputs/bundle/paidRelease/app-paid-release.aab
echo free > app/build/outputs/bundle/freeRelease/app-free-release.aab
echo "a.b -> c" > app/build/outputs/mapping/paidRelease/mapping.txt
`, { mode: 0o755 });
  const tools = tmp("tools");
  const results = tmp("results");
  const run = runScript(scripts.build, {
    interpreter: "bash",
    env: { SOURCE_PATH: repo, PLANTON_VERSION_CODE: "212", BUILDER_RESULT: path.join(results, "builder"), HOME: path.join(tools, "home"), GRADLE_USER_HOME: path.join(tools, "gradle") },
  });
  assert.equal(run.status, 0, run.out);
  assert.equal(fs.readFileSync(path.join(repo, ".android-out", "unsigned.aab"), "utf8"), "paid\n");
  assert.equal(fs.readFileSync(path.join(repo, ".android-out", "mapping.txt"), "utf8"), "a.b -> c\n");
  assert.equal(fs.readFileSync(path.join(results, "builder"), "utf8"), "Gradle 8.14.9");
  assert.match(run.out, /with Gradle 8\.14\.9, version code 212, with its R8 mapping file/);

  // Two bundles for one variant is not a build Planton can name.
  fs.writeFileSync(path.join(repo, "gradlew"), "#!/usr/bin/env bash\nmkdir -p app/build/outputs/bundle/paidRelease\necho x > app/build/outputs/bundle/paidRelease/other.aab\n", { mode: 0o755 });
  const two = runScript(scripts.build, {
    interpreter: "bash",
    env: { SOURCE_PATH: repo, PLANTON_VERSION_CODE: "212", BUILDER_RESULT: path.join(results, "builder"), HOME: path.join(tools, "home"), GRADLE_USER_HOME: path.join(tools, "gradle") },
  });
  assert.equal(two.status, 1);
  assert.match(two.out, /left 2 release bundles for the paidRelease variant/);
});

// ---- signing, with the real keytool and jarsigner ----

function keystore(dir, { alias = "upload", password = "store-pass-1", type = "PKCS12", dname = "CN=Acme Upload" } = {}) {
  const file = path.join(dir, `${alias}-${type}.keystore`);
  const run = spawnSync("keytool", ["-genkeypair", "-keystore", file, "-storetype", type, "-storepass", password, "-keypass", password,
    "-alias", alias, "-keyalg", "RSA", "-keysize", "2048", "-validity", "10000", "-dname", dname], { encoding: "utf8" });
  assert.equal(run.status, 0, run.stderr);
  return file;
}

function certSha256(file, alias, password) {
  const der = path.join(tmp("cert"), "cert.der");
  assert.equal(spawnSync("keytool", ["-exportcert", "-alias", alias, "-keystore", file, "-storepass", password, "-file", der]).status, 0);
  return crypto.createHash("sha256").update(fs.readFileSync(der)).digest("hex").toUpperCase().match(/../g).join(":");
}

// A zip standing in for an unsigned bundle: a manifest entry, a dex holding
// (or not) Flutter's plugin registrant, and a signature another key left.
function fakeBundle(file, { registrant = true, oldSignature = true } = {}) {
  const dir = tmp("bundle");
  fs.mkdirSync(path.join(dir, "base", "manifest"), { recursive: true });
  fs.mkdirSync(path.join(dir, "base", "dex"), { recursive: true });
  fs.writeFileSync(path.join(dir, "base", "manifest", "AndroidManifest.xml"), "proto manifest");
  fs.writeFileSync(path.join(dir, "base", "dex", "classes.dex"), `dex\n035\0${registrant ? "Lio/flutter/plugins/GeneratedPluginRegistrant;" : "Lai/acme/Main;"}\0`);
  if (oldSignature) {
    fs.mkdirSync(path.join(dir, "META-INF"));
    fs.writeFileSync(path.join(dir, "META-INF", "OLDKEY.SF"), "old");
    fs.writeFileSync(path.join(dir, "META-INF", "OLDKEY.RSA"), "old");
  }
  const zip = spawnSync("zip", ["-qr", file, "."], { cwd: dir, encoding: "utf8" });
  assert.equal(zip.status, 0, zip.stderr);
}

function uploadKey({ alias = "upload", password = "store-pass-1", keyPassword = null, type = "PKCS12" } = {}) {
  const dir = tmp("upload-key");
  fs.copyFileSync(keystore(tmp("ks"), { alias, password, type }), path.join(dir, "keystore"));
  fs.writeFileSync(path.join(dir, "store-password"), password + "\n");
  if (keyPassword !== null) fs.writeFileSync(path.join(dir, "key-password"), keyPassword);
  return dir;
}

function sign(repo, key, alias = "upload") {
  const results = tmp("results");
  const run = runScript(scripts.sign, {
    interpreter: "bash",
    env: { SOURCE_PATH: repo, UPLOAD_KEY_PATH: key, KEY_ALIAS: alias, SIGNER_SHA256_RESULT: path.join(results, "sha256"), SIGNER_SHA1_RESULT: path.join(results, "sha1") },
  });
  const read = (name) => (fs.existsSync(path.join(results, name)) ? fs.readFileSync(path.join(results, name), "utf8") : null);
  return { ...run, sha256: read("sha256"), sha1: read("sha1") };
}

function builtRepo(options) {
  const repo = tmp("built");
  fs.mkdirSync(path.join(repo, ".android-out"));
  fakeBundle(path.join(repo, ".android-out", "unsigned.aab"), options);
  return repo;
}

test("the signing strips the signature the build left and signs with the upload key alone, reporting its certificate", () => {
  const repo = builtRepo();
  const key = uploadKey();
  const run = sign(repo, key);
  assert.equal(run.status, 0, run.out);
  const signed = path.join(repo, ".android-out", "app.aab");
  const entries = spawnSync("unzip", ["-Z1", signed], { encoding: "utf8" }).stdout.split("\n");
  assert.ok(!entries.includes("META-INF/OLDKEY.SF") && !entries.includes("META-INF/OLDKEY.RSA"), "the old signature is gone");
  assert.ok(entries.includes("META-INF/UPLOAD.SF") && entries.includes("META-INF/UPLOAD.RSA"), `signed by the upload key: ${entries}`);
  const verify = spawnSync("jarsigner", ["-verify", signed], { encoding: "utf8" });
  assert.match(verify.stdout, /jar verified/);
  assert.equal(run.sha256, certSha256(path.join(key, "keystore"), "upload", "store-pass-1"));
  assert.match(run.sha1, /^([0-9A-F]{2}:){19}[0-9A-F]{2}$/);
  // zip lists a bundle's entries in its own order, which differs between platforms.
  const stripped = run.out.match(/Stripped the signature files the build left: (.*)/)?.[1]?.split(" ").sort();
  assert.deepEqual(stripped, ["META-INF/OLDKEY.RSA", "META-INF/OLDKEY.SF"]);
  assert.doesNotMatch(run.out, /store-pass-1/, "the password never reaches the log");

  // A JKS keystore with its own key password.
  const jks = uploadKey({ type: "JKS", password: "store-pass-2", keyPassword: "store-pass-2" });
  assert.equal(sign(builtRepo(), jks).status, 0);
});

test("the signing refuses, by name, a missing alias, a wrong store password and a wrong key password, never echoing a password", () => {
  const wrongAlias = sign(builtRepo(), uploadKey(), "release");
  assert.equal(wrongAlias.status, 1);
  assert.match(wrongAlias.out, /The upload keystore holds no key named 'release'; it holds: upload\./);

  const key = uploadKey();
  fs.writeFileSync(path.join(key, "store-password"), "not-the-password");
  const wrongStore = sign(builtRepo(), key);
  assert.equal(wrongStore.status, 1);
  assert.match(wrongStore.out, /The store password does not open the upload keystore/);
  assert.doesNotMatch(wrongStore.out, /not-the-password/);

  const jks = uploadKey({ type: "JKS", password: "store-pass-3" });
  fs.writeFileSync(path.join(jks, "key-password"), "wrong-key-pass");
  const wrongKey = sign(builtRepo(), jks);
  assert.equal(wrongKey.status, 1);
  assert.match(wrongKey.out, /The key password does not open the key 'upload'/);
  assert.doesNotMatch(wrongKey.out, /wrong-key-pass|store-pass-3/);

  const noBundle = tmp("empty");
  assert.match(sign(noBundle, uploadKey()).out, /The build left no release bundle/);
});

// ---- the check, with a stand-in bundletool ----

function stubBundletool(manifest) {
  const bin = tmp("bin");
  fs.writeFileSync(path.join(bin, "manifest.xml"), manifest);
  fs.writeFileSync(path.join(bin, "java"), `#!/bin/sh
# bundletool's "dump manifest --bundle <file>", as recorded.
[ "$1" = -jar ] && [ "$3" = dump ] && [ "$4" = manifest ] || { echo "unexpected java $*" >&2; exit 2; }
cat "${bin}/manifest.xml"
`, { mode: 0o755 });
  return bin;
}

const manifestXml = ({ pkg = "ai.acme.field", code = "212", name = "1.4.0", min = "24", target = "36" } = {}) =>
  `<manifest xmlns:android="http://schemas.android.com/apk/res/android" android:compileSdkVersion="36" android:versionCode="${code}" android:versionName="${name}" package="${pkg}">\n` +
  `  <uses-sdk android:minSdkVersion="${min}" android:targetSdkVersion="${target}"/>\n  <application android:label="field"/>\n</manifest>\n`;

function signedRepo({ project = "flutter", buildFile = "build.gradle.kts", registrant = true } = {}) {
  const repo = builtRepo({ registrant });
  const key = uploadKey();
  const signed = sign(repo, key);
  assert.equal(signed.status, 0, signed.out);
  fs.writeFileSync(path.join(repo, ".android-out", "plan.json"), JSON.stringify({ project, module_build_file: `/src/android/app/${buildFile}` }));
  return { repo, sha256: signed.sha256 };
}

function check(repo, { manifest = manifestXml(), packageName = "ai.acme.field", versionCode = "212", signer } = {}) {
  const bin = stubBundletool(manifest);
  const results = tmp("results");
  const names = ["package-name", "version-code", "version-name", "min-sdk", "target-sdk"];
  const env = { SOURCE_PATH: repo, PACKAGE_NAME: packageName, VERSION_CODE: versionCode, SIGNER_SHA256: signer, BUNDLETOOL_JAR: "/planton-tools/bundletool.jar", PATH: `${bin}:${process.env.PATH}` };
  for (const name of names) env[`${name.toUpperCase().replace(/-/g, "_")}_RESULT`] = path.join(results, name);
  const run = runScript(scripts.check, { env });
  const out = {};
  for (const name of names) if (fs.existsSync(path.join(results, name))) out[name] = fs.readFileSync(path.join(results, name), "utf8");
  return { ...run, results: out };
}

test("the check reads the signed bundle and records its package, versions and SDKs", () => {
  const { repo, sha256 } = signedRepo();
  const run = check(repo, { signer: sha256 });
  assert.equal(run.status, 0, run.out);
  assert.deepEqual(run.results, { "package-name": "ai.acme.field", "version-code": "212", "version-name": "1.4.0", "min-sdk": "24", "target-sdk": "36" });
  assert.match(run.out, /ai\.acme\.field 1\.4\.0 \(212\), min SDK 24, target SDK 36/);
});

test("the check refuses every mismatch at once, each by name, with the Gradle line that reads Planton's version code", () => {
  const { repo, sha256 } = signedRepo({ project: "gradle", buildFile: "build.gradle.kts", registrant: false });
  const run = check(repo, { manifest: manifestXml({ pkg: "ai.acme.other", code: "7" }), signer: sha256.replace(/^../, "00") });
  assert.equal(run.status, 1);
  assert.match(run.out, /The bundle's package is "ai\.acme\.other", but the service releases "ai\.acme\.field" on Google Play\. Set applicationId to "ai\.acme\.field" in build\.gradle\.kts/);
  assert.ok(run.out.includes('The bundle carries version code 7, but Planton numbered this build 212. Read Planton\'s number in defaultConfig of build.gradle.kts: versionCode = System.getenv("PLANTON_VERSION_CODE")?.toInt() ?: 1'), run.out);
  assert.match(run.out, /The bundle is signed by [0-9A-F:]+, not by the upload key's certificate alone/);
  assert.doesNotMatch(run.out, /GeneratedPluginRegistrant/, "a native app is not asked for Flutter's registrant");
  assert.deepEqual(run.results, {}, "a refused bundle records nothing");

  const groovy = signedRepo({ project: "react_native", buildFile: "build.gradle" });
  assert.ok(check(groovy.repo, { manifest: manifestXml({ code: "1" }), signer: groovy.sha256 }).out.includes('versionCode System.getenv("PLANTON_VERSION_CODE")?.toInteger() ?: 1'));

  const flutter = signedRepo({ project: "flutter", buildFile: "build.gradle.kts" });
  assert.match(check(flutter.repo, { manifest: manifestXml({ code: "1" }), signer: flutter.sha256 }).out, /Flutter passes Planton's number as --build-number, so something in build\.gradle\.kts sets another: keep versionCode = flutter\.versionCode/);
});

test("the check refuses a Flutter bundle without its plugin registrant, and a bundle whose signature does not verify", () => {
  const flutter = signedRepo({ project: "flutter", registrant: false });
  const noRegistrant = check(flutter.repo, { signer: flutter.sha256 });
  assert.equal(noRegistrant.status, 1);
  assert.match(noRegistrant.out, /no io\.flutter\.plugins\.GeneratedPluginRegistrant, so no Flutter plugin would start on a phone\. Flutter writes it when flutter pub get runs in the app/);

  const unsigned = builtRepo();
  fs.copyFileSync(path.join(unsigned, ".android-out", "unsigned.aab"), path.join(unsigned, ".android-out", "app.aab"));
  spawnSync("zip", ["-q", "-d", path.join(unsigned, ".android-out", "app.aab"), "META-INF/*"]);
  fs.writeFileSync(path.join(unsigned, ".android-out", "plan.json"), JSON.stringify({ project: "gradle", module_build_file: "build.gradle" }));
  const run = check(unsigned, { signer: "AA:BB" });
  assert.equal(run.status, 1);
  assert.match(run.out, /The bundle's signature does not verify/);
});

// ---- the upload, against a stand-in Cloud Storage ----

function uploadedRepo({ mapping = true } = {}) {
  const repo = tmp("upload");
  fs.mkdirSync(path.join(repo, ".android-out"));
  fs.writeFileSync(path.join(repo, ".android-out", "app.aab"), crypto.randomBytes(300 * 1024));
  if (mapping) fs.writeFileSync(path.join(repo, ".android-out", "mapping.txt"), "ai.acme.Main -> a:\n");
  return repo;
}

const APP = {
  GCS_BUCKET: "acme-builds", GCS_PREFIX: "services/field/0a1b2c3/run-9/", APP_PROJECT: "flutter", APP_BUILDER: "Flutter 3.50.4",
  APP_SIGNER_SHA256: "AA:BB", APP_SIGNER_SHA1: "CC:DD", APP_PACKAGE_NAME: "ai.acme.field", APP_VERSION_CODE: "212",
  APP_VERSION_NAME: "1.4.0", APP_MIN_SDK: "24", APP_TARGET_SDK: "36",
};

function uploadPlan(repo, env = {}) {
  return runScript(scripts.uploadPlan, { env: { SOURCE_PATH: repo, ...APP, ...env } });
}

test("the upload plans the bundle and its mapping under the run's prefix, hashed here, and writes the record", () => {
  const repo = uploadedRepo();
  const run = uploadPlan(repo);
  assert.equal(run.status, 0, run.out);
  const bytes = fs.readFileSync(path.join(repo, ".android-out", "app.aab"));
  const record = JSON.parse(fs.readFileSync(path.join(repo, ".android-out", "app-binary.json"), "utf8"));
  assert.deepEqual(record, {
    bucket: "acme-builds",
    bundle_key: "services/field/0a1b2c3/run-9/app.aab",
    bundle_sha256: crypto.createHash("sha256").update(bytes).digest("hex"),
    bundle_size: bytes.length,
    mapping_key: "services/field/0a1b2c3/run-9/mapping.txt",
    mapping_sha256: crypto.createHash("sha256").update("ai.acme.Main -> a:\n").digest("hex"),
    mapping_size: 19,
    package_name: "ai.acme.field",
    version_code: 212,
    version_name: "1.4.0",
    min_sdk: 24,
    target_sdk: 36,
    signer_sha256: "AA:BB",
    signer_sha1: "CC:DD",
    project: "flutter",
    builder: "Flutter 3.50.4",
  });
  const plan = JSON.parse(fs.readFileSync(path.join(repo, ".android-out", "upload.json"), "utf8"));
  assert.equal(plan[0].md5, crypto.createHash("md5").update(bytes).digest("base64"));

  const noMapping = uploadedRepo({ mapping: false });
  assert.equal(uploadPlan(noMapping, { APP_MIN_SDK: "" }).status, 0);
  const bare = JSON.parse(fs.readFileSync(path.join(noMapping, ".android-out", "app-binary.json"), "utf8"));
  assert.equal(bare.mapping_key, "");
  assert.equal(bare.mapping_size, 0);
  assert.equal(bare.min_sdk, null);

  for (const [env, want] of [[{ GCS_PREFIX: "services/field" }, /must be a relative object prefix ending in '\/'/], [{ GCS_PREFIX: "services/../x/" }, /must be a relative object prefix/], [{ GCS_BUCKET: "Acme Builds" }, /is not a Google Cloud Storage bucket name/]]) {
    const refused = uploadPlan(uploadedRepo(), env);
    assert.equal(refused.status, 1);
    assert.match(refused.out, want);
  }
  const linked = uploadedRepo();
  fs.renameSync(path.join(linked, ".android-out", "app.aab"), path.join(linked, "elsewhere.aab"));
  fs.symlinkSync(path.join(linked, "elsewhere.aab"), path.join(linked, ".android-out", "app.aab"));
  assert.match(uploadPlan(linked).out, /There is no signed bundle at \.android-out\/app\.aab to upload/);
});

// Cloud Storage's XML API, in memory: PUT with x-goog-if-generation-match: 0
// creates once and answers 412 after; Content-MD5 is checked; HEAD returns
// the object's sha256 metadata. The store and the calls persist in a JSON
// file, so a rerun sees the first run's objects.
const STUB_STORAGE = `
import fs from "node:fs";
import crypto from "node:crypto";
const stateFile = process.env.STUB_STORAGE_STATE;
const load = () => (fs.existsSync(stateFile) ? JSON.parse(fs.readFileSync(stateFile, "utf8")) : { objects: {}, calls: [] });
globalThis.fetch = async (url, init = {}) => {
  const state = load();
  const method = init.method || "GET";
  const headers = Object.fromEntries(Object.entries(init.headers || {}).map(([k, v]) => [k.toLowerCase(), v]));
  const [bucket, ...name] = new URL(url).pathname.replace(/^\\//, "").split("/");
  const key = decodeURIComponent(bucket) + "/" + name.map(decodeURIComponent).join("/");
  const call = { method, url, headers: { ...headers, authorization: headers.authorization ? "Bearer <redacted>" : undefined } };
  let response;
  const forced = (process.env.STUB_STORAGE_FORCE || "").split(",").filter(Boolean);
  if (forced.length && method === "PUT") {
    response = new Response("<Error><Code>AccessDenied</Code></Error>", { status: Number(forced[0]) });
  } else if (headers.authorization !== "Bearer ya29.test-token") {
    response = new Response("", { status: 401 });
  } else if (method === "PUT") {
    const bytes = Buffer.from(await new Response(init.body).arrayBuffer());
    call.bytes = bytes.length;
    if (String(bytes.length) !== headers["content-length"]) response = new Response("length", { status: 400 });
    else if (crypto.createHash("md5").update(bytes).digest("base64") !== headers["content-md5"]) response = new Response("<Code>BadDigest</Code>", { status: 400 });
    else if (headers["x-goog-if-generation-match"] === "0" && state.objects[key]) response = new Response("<Code>PreconditionFailed</Code>", { status: 412 });
    else { state.objects[key] = { sha256: headers["x-goog-meta-sha256"], size: bytes.length }; response = new Response("", { status: 200 }); }
  } else if (method === "HEAD") {
    const object = state.objects[key];
    response = object ? new Response(null, { status: 200, headers: { "x-goog-meta-sha256": object.sha256 } }) : new Response(null, { status: 404 });
  } else {
    response = new Response("", { status: 405 });
  }
  call.status = response.status;
  state.calls.push(call);
  fs.writeFileSync(stateFile, JSON.stringify(state));
  return response;
};
`;

function upload(repo, { state, token = "ya29.test-token", expiresAt, force = "" } = {}) {
  const creds = tmp("gcs");
  fs.writeFileSync(path.join(creds, "access-token"), token + "\n");
  if (expiresAt !== undefined) fs.writeFileSync(path.join(creds, "expires-at"), String(expiresAt));
  const stub = path.join(tmp("stub"), "storage.mjs");
  fs.writeFileSync(stub, STUB_STORAGE);
  return runScript(scripts.upload, {
    args: ["--import", stub],
    env: { SOURCE_PATH: repo, GCS_CREDENTIALS_PATH: creds, GCS_BUCKET: "acme-builds", STUB_STORAGE_STATE: state, STUB_STORAGE_FORCE: force },
  });
}

test("the upload writes each file once with its MD5 and sha256, keeps the same bytes on a rerun, and refuses other bytes at the same key", () => {
  const repo = uploadedRepo();
  assert.equal(uploadPlan(repo).status, 0);
  const state = path.join(tmp("state"), "storage.json");
  const first = upload(repo, { state, expiresAt: Math.floor(Date.now() / 1000) + 3600 });
  assert.equal(first.status, 0, first.out);
  assert.match(first.out, /2 files uploaded, 0 already in gs:\/\/acme-builds\/services\/field\/0a1b2c3\/run-9\//);
  const stored = JSON.parse(fs.readFileSync(state, "utf8"));
  const puts = stored.calls.filter((c) => c.method === "PUT");
  assert.deepEqual(puts.map((c) => c.url), [
    "https://storage.googleapis.com/acme-builds/services/field/0a1b2c3/run-9/app.aab",
    "https://storage.googleapis.com/acme-builds/services/field/0a1b2c3/run-9/mapping.txt",
  ]);
  for (const call of puts) assert.equal(call.headers["x-goog-if-generation-match"], "0");
  const record = JSON.parse(fs.readFileSync(path.join(repo, ".android-out", "app-binary.json"), "utf8"));
  assert.equal(stored.objects[`acme-builds/${record.bundle_key}`].sha256, record.bundle_sha256);
  assert.equal(stored.objects[`acme-builds/${record.bundle_key}`].size, record.bundle_size);
  assert.doesNotMatch(first.out, /ya29/, "the token never reaches the log");

  const rerun = upload(repo, { state });
  assert.equal(rerun.status, 0, rerun.out);
  assert.match(rerun.out, /0 files uploaded, 2 already in/);

  const other = uploadedRepo();
  assert.equal(uploadPlan(other).status, 0);
  const clash = upload(other, { state });
  assert.equal(clash.status, 1);
  assert.match(clash.out, /Google Cloud Storage already holds gs:\/\/acme-builds\/services\/field\/0a1b2c3\/run-9\/app\.aab with other content/);
});

test("the upload says the sign-in expired when it did, and names the bucket when Google refuses the write", () => {
  const repo = uploadedRepo();
  assert.equal(uploadPlan(repo).status, 0);
  const expired = upload(repo, { state: path.join(tmp("state"), "s.json"), expiresAt: Math.floor(Date.now() / 1000) - 60 });
  assert.equal(expired.status, 1);
  assert.match(expired.out, /The storage sign-in for this build expired at \d{4}-\d\d-\d\dT[\d:.]+Z, before the upload finished/);

  const refused = upload(repo, { state: path.join(tmp("state"), "s.json"), force: "403" });
  assert.equal(refused.status, 1);
  assert.match(refused.out, /Google Cloud Storage refused this build's write to gs:\/\/acme-builds\/services\/field\/0a1b2c3\/run-9\/app\.aab \(HTTP 403\)\. The artifacts connection's identity needs to create objects in the bucket acme-builds/);

  const noToken = upload(repo, { state: path.join(tmp("state"), "s.json"), token: "" });
  assert.equal(noToken.status, 1);
  assert.match(noToken.out, /The storage token for this build is missing or empty/);
});

test("the record stores the one app-binary key in the run's ConfigMap and labels it", () => {
  const repo = uploadedRepo();
  assert.equal(uploadPlan(repo).status, 0);
  const bin = tmp("bin");
  const log = path.join(bin, "kubectl.log");
  fs.writeFileSync(path.join(bin, "kubectl"), `#!/bin/sh\necho "$*" >> "${log}"\nif [ "$1" = create ]; then echo "kind: ConfigMap"; else cat >/dev/null; fi\n`, { mode: 0o755 });
  const run = runScript(scripts.record, {
    interpreter: "bash",
    env: { SOURCE_PATH: repo, CONFIG_MAP_NAME: "svcpipe-x1-app-binary", CONFIG_MAP_NAMESPACE: "run-ns", OWNER_LABEL_KEY: "planton.dev/owner", OWNER_LABEL_VALUE: "svc-1", PATH: `${bin}:${process.env.PATH}` },
  });
  assert.equal(run.status, 0, run.out);
  // The two sides of the pipe start together, so they log in either order.
  const calls = fs.readFileSync(log, "utf8").trim().split("\n");
  assert.deepEqual(calls.slice(0, 2).sort(), [
    "apply -f -",
    `create configmap svcpipe-x1-app-binary --namespace run-ns --from-file=app-binary=${repo}/.android-out/app-binary.json --dry-run=client -o yaml`,
  ]);
  assert.equal(calls[2], "label configmap svcpipe-x1-app-binary --namespace run-ns planton.dev/owner=svc-1 --overwrite");
});
