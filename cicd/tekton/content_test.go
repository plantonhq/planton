package tekton

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"

	"sigs.k8s.io/yaml"
)

// The ledger holds Version and the embedded tree together: every
// (Version, content digest) pair ever recorded, one per line, append-only.
// Two different content states must never share a pin, and one content
// state must never carry two -- the pin is what makes stamped provenance and
// byte-identical reruns honest.
//
// A single recorded digest could not hold that line: re-recording it after a
// content edit passed whether or not Version moved, so the bump was on the
// honour system (v7 named two content states that way). The ledger remembers
// what each Version already names, so re-recording cannot launder either
// mistake: a Version already bound to other content, or content already bound
// to another Version, is refused even under UPDATE_CONTENT_DIGEST.
func TestContent_versionNamesExactlyOneContentState(t *testing.T) {
	computed := computeDigest(t)
	ledgerPath := filepath.Join("testdata", "content-digest.txt")
	ledger := readContentLedger(t, ledgerPath)

	if recorded, ok := ledger.digestOf[Version]; ok {
		if recorded == computed {
			return
		}
		t.Fatalf("Version %s already names another content state (recorded %s), but the embedded content now hashes to %s.\n"+
			"Bump Version in content.go for this content change, then record the new pair with UPDATE_CONTENT_DIGEST=1 go test ./cicd/tekton/",
			Version, recorded, computed)
	}
	if earlier, ok := ledger.versionOf[computed]; ok {
		t.Fatalf("Version is %s, but this exact content was already recorded as %s: a bump with no content change would give one content state two pins.\n"+
			"Set Version back to %s, or make the content change the bump is for.", Version, earlier, earlier)
	}
	if os.Getenv("UPDATE_CONTENT_DIGEST") == "" {
		t.Fatalf("the content state %s %s is not in %s.\n"+
			"If you changed the embedded YAML and bumped Version for it, record the pair with UPDATE_CONTENT_DIGEST=1 go test ./cicd/tekton/",
			Version, computed, ledgerPath)
	}
	f, err := os.OpenFile(ledgerPath, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatalf("opening the content ledger to record %s: %v", Version, err)
	}
	defer f.Close()
	if _, err := f.WriteString(Version + " " + computed + "\n"); err != nil {
		t.Fatalf("recording %s in the content ledger: %v", Version, err)
	}
	t.Logf("recorded %s %s in %s -- add the line to reviewedLedger in content_test.go in the same change", Version, computed, ledgerPath)
}

// The build step waits for its BuildKit daemon long enough for a busy node:
// buildctl-daemonless.sh's default of 10 connection tries is about 2.2
// seconds, and a daemon still starting then fails the build at random. The
// value is read from the build-and-push step's own env, so a copy of the
// line elsewhere in the task cannot satisfy it.
func TestContent_theBuildKitStepWaitsForItsDaemonToStart(t *testing.T) {
	tasks, err := TaskFiles()
	if err != nil {
		t.Fatal(err)
	}
	var task struct {
		Spec struct {
			Steps []struct {
				Name string `json:"name"`
				Env  []struct {
					Name  string `json:"name"`
					Value string `json:"value"`
				} `json:"env"`
			} `json:"steps"`
		} `json:"spec"`
	}
	if err := yaml.Unmarshal(tasks["buildkit"], &task); err != nil {
		t.Fatalf("parsing the BuildKit task: %v", err)
	}
	for _, step := range task.Spec.Steps {
		if step.Name != "build-and-push" {
			continue
		}
		for _, env := range step.Env {
			if env.Name == "BUILDCTL_CONNECT_RETRIES_MAX" {
				if env.Value != "70" {
					t.Errorf("build-and-push sets BUILDCTL_CONNECT_RETRIES_MAX to %q, want \"70\" (about 57 seconds for the daemon to start)", env.Value)
				}
				return
			}
		}
		t.Fatal("build-and-push does not set BUILDCTL_CONNECT_RETRIES_MAX -- without it the build gives its daemon about 2.2 seconds to start")
	}
	t.Fatal("the BuildKit task has no build-and-push step")
}

// Every build arg a pipeline passes reaches BuildKit, each as one argument and
// exactly as typed, and the run log names them. The build-and-push script
// itself runs here against a stand-in buildctl-daemonless.sh that records its
// arguments: the args were once collected in a piped loop's subshell and all
// thrown away while the build went green (planton#639), which no reading of
// the YAML would catch.
func TestContent_everyBuildArgReachesBuildKit(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("no sh to run the build step with")
	}
	script := buildAndPushScript(t)
	if strings.Contains(script, "$(params.buildArgs)") {
		t.Fatal("build-and-push pastes $(params.buildArgs) into its script, where the shell expands a value's $, ` and $(...) -- read it from the BUILD_ARGS env instead")
	}

	cases := []struct {
		name      string
		buildArgs string
		wantArgs  []string
		wantLog   string
		wantError string
	}{
		{
			name:      "each line is one arg, as typed",
			buildArgs: "EXPO_PUBLIC_API_URL=https://api.example.edu.in\n\nTITLE=My App\nX=$HOME\nCMD=$(id) `id`\n",
			wantArgs:  []string{"EXPO_PUBLIC_API_URL=https://api.example.edu.in", "TITLE=My App", "X=$HOME", "CMD=$(id) `id`"},
			wantLog:   "Build args passed to the build: EXPO_PUBLIC_API_URL TITLE X CMD",
		},
		{
			name:      "no build args",
			buildArgs: "",
		},
		{
			name:      "a line with no '=' fails the build before it starts",
			buildArgs: "GOOD=1\nNOEQUALS",
			wantError: "Build arg line 'NOEQUALS' has no '='",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			args, out, err := runBuildAndPush(t, script, tc.buildArgs)
			if tc.wantError != "" {
				if err == nil {
					t.Fatalf("the build passed, want it to fail with %q\n%s", tc.wantError, out)
				}
				if !strings.Contains(out, tc.wantError) {
					t.Fatalf("the build failed without saying %q\n%s", tc.wantError, out)
				}
				if args != nil {
					t.Fatal("BuildKit ran although a build arg line was malformed")
				}
				return
			}
			if err != nil {
				t.Fatalf("the build failed: %v\n%s", err, out)
			}
			var got []string
			for i := 0; i+1 < len(args); i++ {
				if args[i] == "--opt" && strings.HasPrefix(args[i+1], "build-arg:") {
					got = append(got, strings.TrimPrefix(args[i+1], "build-arg:"))
				}
			}
			if !reflect.DeepEqual(got, tc.wantArgs) {
				t.Fatalf("BuildKit received build args %q, want %q\nall arguments: %q", got, tc.wantArgs, args)
			}
			if tc.wantLog != "" && !strings.Contains(out, tc.wantLog) {
				t.Fatalf("the run log does not say %q\n%s", tc.wantLog, out)
			}
			if tc.wantLog == "" && strings.Contains(out, "Build args passed to the build") {
				t.Fatalf("the run log names build args although none were passed\n%s", out)
			}
		})
	}
}

// buildAndPushScript returns the BuildKit task's build-and-push script.
func buildAndPushScript(t *testing.T) string {
	t.Helper()
	tasks, err := TaskFiles()
	if err != nil {
		t.Fatal(err)
	}
	var task struct {
		Spec struct {
			Steps []struct {
				Name   string `json:"name"`
				Script string `json:"script"`
			} `json:"steps"`
		} `json:"spec"`
	}
	if err := yaml.Unmarshal(tasks["buildkit"], &task); err != nil {
		t.Fatalf("parsing the BuildKit task: %v", err)
	}
	for _, step := range task.Spec.Steps {
		if step.Name == "build-and-push" {
			return step.Script
		}
	}
	t.Fatal("the BuildKit task has no build-and-push step")
	return ""
}

var tektonReference = regexp.MustCompile(`\$\((params|results|workspaces)\.([A-Za-z0-9_.-]+)\)`)

// runBuildAndPush runs the build-and-push script the way Tekton would, with
// buildArgs in the BUILD_ARGS env, against a stand-in buildctl-daemonless.sh
// that records its arguments and reports a pushed digest. args is nil when
// BuildKit never ran.
func runBuildAndPush(t *testing.T, script, buildArgs string) (args []string, out string, err error) {
	t.Helper()
	dir := t.TempDir()
	for _, sub := range []string{"bin", "results", "source", "tmp"} {
		if err := os.Mkdir(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	params := map[string]string{
		"image": "registry.example.com/app:abc123", "contextDir": ".", "dockerfilePath": "Dockerfile",
		"platforms": "", "cache": "false", "cacheImage": "", "registrySignInExpiresAt": "",
		"releaseTag": "", "push": "true",
	}
	// The step keeps its scratch files under /tmp; each run here gets its own.
	// Rewritten before the references are substituted: on Linux the test's
	// own temp directory is under /tmp too, and must not be rewritten again.
	script = strings.ReplaceAll(script, "/tmp/", filepath.Join(dir, "tmp")+"/")

	var unknown []string
	script = tektonReference.ReplaceAllStringFunc(script, func(ref string) string {
		m := tektonReference.FindStringSubmatch(ref)
		switch {
		case m[1] == "params":
			if v, ok := params[m[2]]; ok {
				return v
			}
		case m[1] == "results" && strings.HasSuffix(m[2], ".path"):
			return filepath.Join(dir, "results", strings.TrimSuffix(m[2], ".path"))
		case m[1] == "workspaces" && m[2] == "source.path":
			return filepath.Join(dir, "source")
		case m[1] == "workspaces" && m[2] == "source.bound":
			return "true"
		}
		unknown = append(unknown, ref)
		return ref
	})
	if len(unknown) > 0 {
		t.Fatalf("build-and-push reads %v, which this test does not supply -- add it to runBuildAndPush", unknown)
	}
	if err := os.WriteFile(filepath.Join(dir, "source", "Dockerfile"), []byte("FROM scratch\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	argsFile := filepath.Join(dir, "buildctl-args")
	stub := "#!/bin/sh\n" +
		"printf '%s\\0' \"$@\" > \"$BUILDCTL_ARGS_FILE\"\n" +
		"while [ $# -gt 0 ]; do\n" +
		"  if [ \"$1\" = --metadata-file ]; then\n" +
		"    printf '{\"containerimage.digest\": \"sha256:%064d\"}' 0 > \"$2\"\n" +
		"  fi\n" +
		"  shift\n" +
		"done\n"
	if err := os.WriteFile(filepath.Join(dir, "bin", "buildctl-daemonless.sh"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	scriptFile := filepath.Join(dir, "build-and-push.sh")
	if err := os.WriteFile(scriptFile, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("sh", scriptFile)
	cmd.Dir = filepath.Join(dir, "source")
	cmd.Env = []string{
		"PATH=" + filepath.Join(dir, "bin") + string(os.PathListSeparator) + os.Getenv("PATH"),
		"HOME=" + dir,
		"BUILD_ARGS=" + buildArgs,
		"BUILDCTL_ARGS_FILE=" + argsFile,
	}
	combined, runErr := cmd.CombinedOutput()
	recorded, readErr := os.ReadFile(argsFile)
	if readErr == nil {
		args = strings.Split(strings.TrimSuffix(string(recorded), "\x00"), "\x00")
	}
	return args, string(combined), runErr
}

// The tasks that run a team's build take the build's size: the platform
// gives each of them the size's CPU, memory and build disk as both request
// and limit, which replaces anything its steps declare. Every other task is
// light and sizes itself: a CPU and memory limit on every step (through its
// step template), so a build's size never applies to it.
func TestContent_lightTasksSizeThemselvesAndBuildTasksTakeTheBuildsSize(t *testing.T) {
	tasks, err := TaskFiles()
	if err != nil {
		t.Fatal(err)
	}
	takesTheBuildsSize := map[string]bool{"android-build": true, "azure-functions-package": true, "buildkit": true, "buildpacks": true, "lambda-package": true, "wrangler-bundle": true}
	type resources struct {
		Requests map[string]string `json:"requests"`
		Limits   map[string]string `json:"limits"`
	}
	for stem, data := range tasks {
		var task struct {
			Spec struct {
				StepTemplate *struct {
					ComputeResources *resources `json:"computeResources"`
				} `json:"stepTemplate"`
				Steps []struct {
					Name             string     `json:"name"`
					ComputeResources *resources `json:"computeResources"`
				} `json:"steps"`
			} `json:"spec"`
		}
		if err := yaml.Unmarshal(data, &task); err != nil {
			t.Fatalf("parsing task %s: %v", stem, err)
		}
		var template *resources
		if task.Spec.StepTemplate != nil {
			template = task.Spec.StepTemplate.ComputeResources
		}
		for _, step := range task.Spec.Steps {
			if step.ComputeResources != nil {
				t.Errorf("%s step %s declares its own computeResources; a task sizes itself through its step template, or takes the build's size", stem, step.Name)
			}
		}
		if takesTheBuildsSize[stem] {
			if template != nil {
				t.Errorf("%s runs a team's build, so it takes the build's size; it must not size itself", stem)
			}
			continue
		}
		if template == nil {
			t.Errorf("%s is a light task and declares no size, so it would run at the build's size", stem)
			continue
		}
		if template.Limits["cpu"] == "" || template.Limits["memory"] == "" {
			t.Errorf("%s limits %v; a light task limits its CPU and memory, or it is not sized at all", stem, template.Limits)
		}
		if template.Requests["cpu"] == "" || template.Requests["memory"] == "" {
			t.Errorf("%s requests %v; without requests Kubernetes reserves the full limit for every step", stem, template.Requests)
		}
	}
}

// No catalog step asks for privileges: the platform refuses a privileged
// step on every build cluster whose owner has not allowed them, so a catalog
// step that asked would break every platform track there.
func TestContent_noStepIsPrivileged(t *testing.T) {
	tasks, err := TaskFiles()
	if err != nil {
		t.Fatal(err)
	}
	for stem, data := range tasks {
		var task struct {
			Spec struct {
				Steps []struct {
					Name            string `json:"name"`
					SecurityContext *struct {
						Privileged   *bool `json:"privileged"`
						Capabilities *struct {
							Add []string `json:"add"`
						} `json:"capabilities"`
					} `json:"securityContext"`
				} `json:"steps"`
				Volumes []map[string]any `json:"volumes"`
			} `json:"spec"`
		}
		if err := yaml.Unmarshal(data, &task); err != nil {
			t.Fatalf("parsing task %s: %v", stem, err)
		}
		for _, step := range task.Spec.Steps {
			sc := step.SecurityContext
			if sc == nil {
				continue
			}
			if sc.Privileged != nil && *sc.Privileged {
				t.Errorf("%s step %s runs privileged", stem, step.Name)
			}
			if sc.Capabilities != nil && len(sc.Capabilities.Add) > 0 {
				t.Errorf("%s step %s adds capabilities %v", stem, step.Name, sc.Capabilities.Add)
			}
		}
		for _, volume := range task.Spec.Volumes {
			if _, ok := volume["hostPath"]; ok {
				t.Errorf("%s mounts the machine's own filesystem (volume %v)", stem, volume["name"])
			}
		}
	}
}

// The android track runs the team's code in its build task (its Gradle, its
// Flutter plugins, its install scripts), and the team's code must never see
// the upload key or the storage token. So android-sign is the only task the
// track hands the upload-key workspace, app-upload the only one it hands
// gcs-credentials, and the build declares no workspace but the source. Only
// app-upload names the export ConfigMap, so it alone gets the cluster token.
// The build asks for medium, the size Gradle with Flutter's 8 GB heap needs.
func TestContent_theAndroidTrackKeepsTheKeyAndTheTokenFromTheTeamsCode(t *testing.T) {
	raw, ok := Track("android")
	if !ok {
		t.Fatal("there is no android track")
	}
	var pipeline struct {
		Spec struct {
			Tasks []struct {
				Name    string `json:"name"`
				TaskRef struct {
					Name string `json:"name"`
				} `json:"taskRef"`
				Params []struct {
					Name  string `json:"name"`
					Value any    `json:"value"`
				} `json:"params"`
				Workspaces []struct {
					Name      string `json:"name"`
					Workspace string `json:"workspace"`
				} `json:"workspaces"`
			} `json:"tasks"`
		} `json:"spec"`
	}
	if err := yaml.Unmarshal(raw, &pipeline); err != nil {
		t.Fatalf("parsing the android track: %v", err)
	}
	holder := map[string]string{"upload-key": "android-sign", "gcs-credentials": "app-upload"}
	held := map[string]bool{}
	for _, task := range pipeline.Spec.Tasks {
		for _, ws := range task.Workspaces {
			if want, secret := holder[ws.Workspace]; secret {
				if task.TaskRef.Name != want {
					t.Errorf("the android track hands %s to task %s; only %s may hold it", ws.Workspace, task.Name, want)
				}
				held[ws.Workspace] = true
			}
		}
		for _, p := range task.Params {
			if value, _ := p.Value.(string); value == "$(params.android-app-binary-config-map-name)" && task.TaskRef.Name != "app-upload" {
				t.Errorf("the android track hands the export ConfigMap to task %s; only app-upload writes it", task.Name)
			}
		}
	}
	for ws := range holder {
		if !held[ws] {
			t.Errorf("the android track never binds %s", ws)
		}
	}
	tasks, err := TaskFiles()
	if err != nil {
		t.Fatal(err)
	}
	var build struct {
		Metadata struct {
			Annotations map[string]string `json:"annotations"`
		} `json:"metadata"`
		Spec struct {
			Workspaces []struct {
				Name string `json:"name"`
			} `json:"workspaces"`
		} `json:"spec"`
	}
	if err := yaml.Unmarshal(tasks["android-build"], &build); err != nil {
		t.Fatalf("parsing android-build: %v", err)
	}
	for _, ws := range build.Spec.Workspaces {
		if ws.Name != "source" {
			t.Errorf("android-build, which runs the team's code, declares workspace %s; it may declare the source alone", ws.Name)
		}
	}
	if got := build.Metadata.Annotations["services.planton.dev/build-size"]; got != "medium" {
		t.Errorf("android-build asks for build size %q, want medium", got)
	}
}

// Every catalog step can be started through the CPU pin: the compiler wraps a
// script or a command, and a step that names neither runs its image's own
// entrypoint, which nothing can wrap.
func TestContent_everyStepCanBePinned(t *testing.T) {
	tasks, err := TaskFiles()
	if err != nil {
		t.Fatal(err)
	}
	for stem, data := range tasks {
		var task struct {
			Spec struct {
				Steps []struct {
					Name    string   `json:"name"`
					Script  string   `json:"script"`
					Command []string `json:"command"`
				} `json:"steps"`
			} `json:"spec"`
		}
		if err := yaml.Unmarshal(data, &task); err != nil {
			t.Fatalf("parsing task %s: %v", stem, err)
		}
		for _, step := range task.Spec.Steps {
			if step.Script == "" && len(step.Command) == 0 {
				t.Errorf("%s step %s names neither a script nor a command, so it cannot be pinned", stem, step.Name)
			}
			if strings.HasPrefix(strings.TrimSpace(step.Script), "#!win") {
				t.Errorf("%s step %s is a Windows script, which the pin cannot wrap", stem, step.Name)
			}
		}
	}
}

// imageTracks are the tracks that build a container image. The wrangler
// track builds a Cloudflare Worker bundle instead, so the image facts
// (target platform, build cache, registry sign-in, release tag) are theirs
// alone: the platform supplies an optional fact only to a pipeline that
// declares it, and a track declares only what it uses.
var imageTracks = []string{"buildpacks", "dockerfile", "google-function"}

func TestContent_tracksAndTasksArePresent(t *testing.T) {
	wantTracks := []string{"android", "azure-functions", "buildpacks", "dockerfile", "google-function", "lambda", "wrangler"}
	if got := Tracks(); !reflect.DeepEqual(got, wantTracks) {
		t.Fatalf("expected exactly the service build tracks %v, got %v", wantTracks, got)
	}
	tasks, err := TaskFiles()
	if err != nil {
		t.Fatal(err)
	}
	for _, stem := range []string{"git-clone", "kustomize-build", "buildkit", "buildpacks", "wrangler-bundle", "wrangler-render", "r2-upload",
		"android-build", "android-sign", "android-check", "app-upload", "azure-functions-package", "lambda-package", "package-push"} {
		if _, ok := tasks[stem]; !ok {
			t.Fatalf("embedded task %s.yaml is missing", stem)
		}
	}
	if _, ok := Track("no-such-track"); ok {
		t.Fatal("an unknown track must not resolve")
	}
}

// Every image track builds for the deploy target's platform, not the build
// machine's: each declares the optional target-platform fact (the platform
// supplies it only to pipelines that declare it), and each build task
// reports the machine it ran on as the build-node-architecture result -- the
// two facts a run needs to say "built for linux/amd64 on an arm64 machine,
// emulated" as a fact rather than a guess.
func TestContent_everyImageTrackBuildsForTheTargetPlatformAndReportsItsMachine(t *testing.T) {
	for _, track := range imageTracks {
		yaml, _ := Track(track)
		if !strings.Contains(string(yaml), "- name: target-platform") {
			t.Errorf("track %s does not declare the target-platform fact", track)
		}
		if !strings.Contains(string(yaml), "$(params.target-platform)") {
			t.Errorf("track %s declares target-platform but never hands it to its build task", track)
		}
	}
	tasks, err := TaskFiles()
	if err != nil {
		t.Fatal(err)
	}
	for _, stem := range []string{"buildkit", "buildpacks"} {
		task := string(tasks[stem])
		if !strings.Contains(task, "- name: build-node-architecture") {
			t.Errorf("build task %s does not declare the build-node-architecture result", stem)
		}
		if !strings.Contains(task, "$(results.build-node-architecture.path)") {
			t.Errorf("build task %s declares the result but never writes it", stem)
		}
	}
}

// Every build task names what it pushed by its digest -- the image-digest
// result a deployment pins, so re-pushing the tag never changes what runs --
// and fails its own step when it pushed and cannot name it. Every image
// track declares the optional cache-image fact and hands it to its build task, so a
// build tagged per commit still reads the last build's layers.
func TestContent_everyBuildNamesItsImageByDigestAndReusesOneCache(t *testing.T) {
	tasks, err := TaskFiles()
	if err != nil {
		t.Fatal(err)
	}
	for _, stem := range []string{"buildkit", "buildpacks"} {
		task := string(tasks[stem])
		if !strings.Contains(task, "- name: image-digest") {
			t.Errorf("build task %s does not declare the image-digest result", stem)
		}
		if !strings.Contains(task, "$(results.image-digest.path)") {
			t.Errorf("build task %s declares image-digest but never writes it", stem)
		}
		if !strings.Contains(task, "cannot name the image it produced") {
			t.Errorf("build task %s does not fail, in words, a push it cannot name", stem)
		}
	}
	buildkit := string(tasks["buildkit"])
	for _, want := range []string{"--metadata-file", "type=registry,ref=$(params.cacheImage)", "ignore-error=true", "image-manifest=true",
		"$(params.registrySignInExpiresAt)", "The registry sign-in for this build expired at"} {
		if !strings.Contains(buildkit, want) {
			t.Errorf("the BuildKit task lacks %q", want)
		}
	}
	for _, track := range imageTracks {
		yaml, _ := Track(track)
		if !strings.Contains(string(yaml), "- name: cache-image") || !strings.Contains(string(yaml), "$(params.cache-image)") {
			t.Errorf("track %s does not declare the cache-image fact and hand it to its build task", track)
		}
	}
	// Every image track hands its build the sign-in's expiry, the fact the
	// runner supplies to a pipeline that declares it, and every build task
	// says it when a push was refused after that moment.
	for _, track := range imageTracks {
		yaml, _ := Track(track)
		if !strings.Contains(string(yaml), "$(params.registry-sign-in-expires-at)") {
			t.Errorf("track %s does not hand the registry sign-in's expiry to its build task", track)
		}
	}
	for _, stem := range []string{"buildkit", "buildpacks"} {
		if !strings.Contains(string(tasks[stem]), "The registry sign-in for this build expired at") {
			t.Errorf("build task %s does not say when a push was refused after its sign-in expired", stem)
		}
	}
}

// A tag release names its image by the release too, on the same digest, so
// the registry answers "which image is v1.4.0" without the run history: every
// image track declares the optional git-tag fact and hands it to its build task,
// and every build task pushes the second name only for a tag an image can
// carry, says so when it cannot, and reports the tag it pushed as the
// release-tag result the run records exactly or not at all.
func TestContent_aTagReleaseAlsoNamesItsImageByItsTag(t *testing.T) {
	for _, track := range imageTracks {
		yaml, _ := Track(track)
		if !strings.Contains(string(yaml), "- name: git-tag") || !strings.Contains(string(yaml), "$(params.git-tag)") {
			t.Errorf("track %s does not declare the git-tag fact and hand it to its build task", track)
		}
	}
	tasks, err := TaskFiles()
	if err != nil {
		t.Fatal(err)
	}
	for _, stem := range []string{"buildkit", "buildpacks"} {
		task := string(tasks[stem])
		for _, want := range []string{"- name: release-tag", "$(results.release-tag.path)",
			"^[A-Za-z0-9_][A-Za-z0-9_.-]{0,127}$", "isn't a valid image tag"} {
			if !strings.Contains(task, want) {
				t.Errorf("build task %s lacks %q", stem, want)
			}
		}
	}
	if !strings.Contains(string(tasks["buildkit"]), `"type=image,\"name=$names\",push=$(params.push)"`) {
		t.Error("the BuildKit task does not push every name the build carries in one output")
	}
	if !strings.Contains(string(tasks["buildpacks"]), `"-tag=$repository:$(params.RELEASE_TAG)"`) {
		t.Error("the Buildpacks task does not hand the lifecycle the release's name")
	}
}

// Every track declares the params the platform supplies to every service
// build, whatever the builder: Tekton refuses a run carrying a param its
// pipeline does not declare, so the platform's compiler refuses a track
// missing one. The list is the platform's service contract.
func TestContent_everyTrackDeclaresTheServiceContract(t *testing.T) {
	contract := []string{"git-branch", "git-revision", "git-url", "kustomize-base-directory",
		"kustomize-manifests-config-map-name", "owner-identifier-label-key", "owner-identifier-label-value",
		"project-root", "sparse-checkout-directories"}
	for _, track := range Tracks() {
		raw, _ := Track(track)
		var pipeline struct {
			Spec struct {
				Params []struct {
					Name string `json:"name"`
				} `json:"params"`
			} `json:"spec"`
		}
		if err := yaml.Unmarshal(raw, &pipeline); err != nil {
			t.Fatalf("parsing track %s: %v", track, err)
		}
		declared := map[string]bool{}
		for _, p := range pipeline.Spec.Params {
			declared[p.Name] = true
		}
		for _, name := range contract {
			if !declared[name] {
				t.Errorf("track %s does not declare %s, a param the platform supplies to every service build", track, name)
			}
		}
	}
}

// The wrangler track runs the team's code in its bundle and render tasks
// (install scripts, the build command, the wrangler the team installed),
// and the team's code must never see the R2 key. So r2-upload is the only
// task the track hands the r2-credentials workspace, and the two tasks that
// run the team's code declare no workspace but the source.
func TestContent_onlyTheUploadHoldsTheR2Key(t *testing.T) {
	raw, ok := Track("wrangler")
	if !ok {
		t.Fatal("there is no wrangler track")
	}
	var pipeline struct {
		Spec struct {
			Tasks []struct {
				Name    string `json:"name"`
				TaskRef struct {
					Name string `json:"name"`
				} `json:"taskRef"`
				Workspaces []struct {
					Name      string `json:"name"`
					Workspace string `json:"workspace"`
				} `json:"workspaces"`
			} `json:"tasks"`
		} `json:"spec"`
	}
	if err := yaml.Unmarshal(raw, &pipeline); err != nil {
		t.Fatalf("parsing the wrangler track: %v", err)
	}
	for _, task := range pipeline.Spec.Tasks {
		for _, ws := range task.Workspaces {
			if ws.Workspace == "r2-credentials" && task.TaskRef.Name != "r2-upload" {
				t.Errorf("the wrangler track hands the R2 key to task %s; only r2-upload may hold it", task.Name)
			}
		}
	}
	tasks, err := TaskFiles()
	if err != nil {
		t.Fatal(err)
	}
	for _, stem := range []string{"wrangler-bundle", "wrangler-render"} {
		var task struct {
			Spec struct {
				Workspaces []struct {
					Name string `json:"name"`
				} `json:"workspaces"`
			} `json:"spec"`
		}
		if err := yaml.Unmarshal(tasks[stem], &task); err != nil {
			t.Fatalf("parsing task %s: %v", stem, err)
		}
		for _, ws := range task.Spec.Workspaces {
			if ws.Name != "source" {
				t.Errorf("task %s, which runs the team's code, declares workspace %s; it may declare the source alone", stem, ws.Name)
			}
		}
	}
}

// The azure-functions track's package arms run the team's code (its dependency
// install, its build command), so only package-push, which runs Planton's own
// script over the finished zip, may hold the registry sign-in.
func TestContent_onlyThePushHoldsTheRegistryKey(t *testing.T) {
	// Each package track and the task of it that runs the team's code.
	packageTracks := map[string]string{"azure-functions": "azure-functions-package", "lambda": "lambda-package"}
	tasks, err := TaskFiles()
	if err != nil {
		t.Fatal(err)
	}
	for track, packageTask := range packageTracks {
		raw, ok := Track(track)
		if !ok {
			t.Fatalf("there is no %s track", track)
		}
		var pipeline struct {
			Spec struct {
				Tasks []struct {
					Name    string `json:"name"`
					TaskRef struct {
						Name string `json:"name"`
					} `json:"taskRef"`
					Workspaces []struct {
						Name      string `json:"name"`
						Workspace string `json:"workspace"`
					} `json:"workspaces"`
				} `json:"tasks"`
			} `json:"spec"`
		}
		if err := yaml.Unmarshal(raw, &pipeline); err != nil {
			t.Fatalf("parsing the %s track: %v", track, err)
		}
		pushes := 0
		for _, task := range pipeline.Spec.Tasks {
			for _, ws := range task.Workspaces {
				if ws.Workspace != "registry-credentials" {
					continue
				}
				if task.TaskRef.Name != "package-push" {
					t.Errorf("the %s track hands the registry key to task %s; only package-push may hold it", track, task.Name)
				}
				pushes++
			}
		}
		if pushes != 1 {
			t.Errorf("the %s track binds the registry key %d times; exactly one task, package-push, pushes the package", track, pushes)
		}
		var task struct {
			Spec struct {
				Workspaces []struct {
					Name string `json:"name"`
				} `json:"workspaces"`
			} `json:"spec"`
		}
		if err := yaml.Unmarshal(tasks[packageTask], &task); err != nil {
			t.Fatalf("parsing task %s: %v", packageTask, err)
		}
		for _, ws := range task.Spec.Workspaces {
			if ws.Name != "source" {
				t.Errorf("task %s, which runs the team's code, declares workspace %s; it may declare the source alone", packageTask, ws.Name)
			}
		}
	}
}

// Every Lambda runtime the track builds is built by exactly one arm: each arm
// is gated on lambda-runtime alone, with "in" and one runtime, and no runtime
// is named twice. The platform's service validation offers exactly these
// runtimes, so a run always builds one package; a runtime no arm names would
// end with package-push saying nothing was built.
func TestContent_eachLambdaRuntimeIsBuiltByOneArm(t *testing.T) {
	raw, ok := Track("lambda")
	if !ok {
		t.Fatal("there is no lambda track")
	}
	var pipeline struct {
		Spec struct {
			Tasks []struct {
				Name    string `json:"name"`
				TaskRef struct {
					Name string `json:"name"`
				} `json:"taskRef"`
				When []struct {
					Input    string   `json:"input"`
					Operator string   `json:"operator"`
					Values   []string `json:"values"`
				} `json:"when"`
				Params []struct {
					Name  string `json:"name"`
					Value string `json:"value"`
				} `json:"params"`
			} `json:"tasks"`
		} `json:"spec"`
	}
	if err := yaml.Unmarshal(raw, &pipeline); err != nil {
		t.Fatalf("parsing the lambda track: %v", err)
	}
	builtBy := map[string]string{}
	for _, task := range pipeline.Spec.Tasks {
		if task.TaskRef.Name != "lambda-package" {
			continue
		}
		if len(task.When) != 1 || task.When[0].Input != "$(params.lambda-runtime)" || task.When[0].Operator != "in" || len(task.When[0].Values) != 1 {
			t.Errorf("arm %s must be gated on lambda-runtime alone, with in and one runtime: %+v", task.Name, task.When)
			continue
		}
		runtime := task.When[0].Values[0]
		if other, taken := builtBy[runtime]; taken {
			t.Errorf("runtime %s is built by both %s and %s", runtime, other, task.Name)
		}
		builtBy[runtime] = task.Name
		for _, param := range task.Params {
			if param.Name == "build-image" && !strings.Contains(param.Value, "public.ecr.aws/sam/build-"+runtime+":") {
				t.Errorf("arm %s builds %s from %s, not AWS's SAM build image for it", task.Name, runtime, param.Value)
			}
		}
	}
	if len(builtBy) == 0 {
		t.Fatal("the lambda track builds no runtime")
	}
}

// The tasks that build an image or render manifests fetch their own source
// when no source workspace is bound, so a track can give each task a disk of
// its own and no disk holds a run to one machine. The fetch step opens each
// of them and is the same step in all three, with the same checkout volume:
// a fix to one is a fix to all.
func TestContent_theSourceFetchIsOneStepInEveryTaskThatFetches(t *testing.T) {
	tasks, err := TaskFiles()
	if err != nil {
		t.Fatal(err)
	}
	type fetching struct {
		Spec struct {
			Params []struct {
				Name    string `json:"name"`
				Default any    `json:"default"`
			} `json:"params"`
			Workspaces []struct {
				Name     string `json:"name"`
				Optional bool   `json:"optional"`
			} `json:"workspaces"`
			Steps   []map[string]any `json:"steps"`
			Volumes []map[string]any `json:"volumes"`
		} `json:"spec"`
	}
	var referenceStep map[string]any
	var referenceVolumes []map[string]any
	for _, stem := range []string{"buildkit", "buildpacks", "kustomize-build"} {
		var task fetching
		if err := yaml.Unmarshal(tasks[stem], &task); err != nil {
			t.Fatalf("parsing task %s: %v", stem, err)
		}
		for _, ws := range task.Spec.Workspaces {
			if ws.Name == "source" && !ws.Optional {
				t.Errorf("%s requires the source workspace; it must fetch its own source when none is bound", stem)
			}
		}
		for _, want := range []string{"git-url", "git-revision", "sparse-checkout-directories"} {
			found := false
			for _, p := range task.Spec.Params {
				if p.Name == want {
					found = true
					if p.Default != "" {
						t.Errorf("%s param %s must default to empty, so a pipeline that binds the source need not pass it", stem, want)
					}
				}
			}
			if !found {
				t.Errorf("%s does not take %s, so it cannot fetch its own source", stem, want)
			}
		}
		if len(task.Spec.Steps) == 0 || task.Spec.Steps[0]["name"] != "fetch-source" {
			t.Errorf("%s does not open with the fetch-source step", stem)
			continue
		}
		var volumes []map[string]any
		for _, v := range task.Spec.Volumes {
			if v["name"] == "checkout" || v["name"] == "fetch-home" {
				volumes = append(volumes, v)
			}
		}
		if referenceStep == nil {
			referenceStep, referenceVolumes = task.Spec.Steps[0], volumes
			continue
		}
		if !reflect.DeepEqual(task.Spec.Steps[0], referenceStep) {
			t.Errorf("%s's fetch-source step differs from buildkit's; the three copies are one step", stem)
		}
		if !reflect.DeepEqual(volumes, referenceVolumes) {
			t.Errorf("%s's checkout volumes %v differ from buildkit's %v", stem, volumes, referenceVolumes)
		}
	}
}

// The image tracks share no disk: neither declares a workspace, so the
// platform binds no volume claim, Tekton makes no affinity assistant, and
// the build and the render each fetch the commit themselves and start
// together, wherever there is room.
func TestContent_theImageTracksShareNoDisk(t *testing.T) {
	for _, track := range imageTracks {
		raw, ok := Track(track)
		if !ok {
			t.Fatalf("there is no %s track", track)
		}
		var pipeline struct {
			Spec struct {
				Workspaces []map[string]any `json:"workspaces"`
				Tasks      []struct {
					Name       string           `json:"name"`
					RunAfter   []string         `json:"runAfter"`
					Workspaces []map[string]any `json:"workspaces"`
					Params     []struct {
						Name  string `json:"name"`
						Value any    `json:"value"` // a string, or an array param's list
					} `json:"params"`
				} `json:"tasks"`
			} `json:"spec"`
		}
		if err := yaml.Unmarshal(raw, &pipeline); err != nil {
			t.Fatalf("parsing the %s track: %v", track, err)
		}
		if len(pipeline.Spec.Workspaces) > 0 {
			t.Errorf("the %s track declares workspaces %v; a shared disk holds a run to one machine", track, pipeline.Spec.Workspaces)
		}
		for _, task := range pipeline.Spec.Tasks {
			if len(task.Workspaces) > 0 || len(task.RunAfter) > 0 {
				t.Errorf("the %s track's task %s waits on or shares something (runAfter %v, workspaces %v); each task fetches its own source", track, task.Name, task.RunAfter, task.Workspaces)
			}
			passed := map[string]string{}
			for _, p := range task.Params {
				if value, ok := p.Value.(string); ok {
					passed[p.Name] = value
				}
			}
			for _, want := range []string{"git-url", "git-revision", "sparse-checkout-directories"} {
				if passed[want] != "$(params."+want+")" {
					t.Errorf("the %s track's task %s is not handed %s, so it cannot fetch the commit", track, task.Name, want)
				}
			}
		}
	}
}

// Every image track runs exactly one build, whatever the run's params: a
// build task that no param can skip, or build tasks gated on one param whose
// gates are complementary -- one "notin" task takes every value the "in"
// tasks name between them, and the "in" tasks never name a value twice. A
// run whose every build was skipped would end succeeded having built
// nothing, and its record would name an image no one pushed.
func TestContent_everyImageTrackRunsExactlyOneBuild(t *testing.T) {
	buildTasks := map[string]bool{"buildkit-daemonless": true, "buildpacks": true}
	for _, track := range imageTracks {
		raw, _ := Track(track)
		var pipeline struct {
			Spec struct {
				Tasks []struct {
					Name    string `json:"name"`
					TaskRef struct {
						Name string `json:"name"`
					} `json:"taskRef"`
					When []struct {
						Input    string   `json:"input"`
						Operator string   `json:"operator"`
						Values   []string `json:"values"`
					} `json:"when"`
				} `json:"tasks"`
			} `json:"spec"`
		}
		if err := yaml.Unmarshal(raw, &pipeline); err != nil {
			t.Fatalf("parsing the %s track: %v", track, err)
		}
		var ungated []string
		var notin []string
		inTasks := 0
		inValues := map[string]string{}
		input := ""
		for _, task := range pipeline.Spec.Tasks {
			if !buildTasks[task.TaskRef.Name] {
				continue
			}
			if len(task.When) == 0 {
				ungated = append(ungated, task.Name)
				continue
			}
			if len(task.When) != 1 {
				t.Errorf("the %s track's build %s has %d gates; a build is gated on one param", track, task.Name, len(task.When))
				continue
			}
			gate := task.When[0]
			if input == "" {
				input = gate.Input
			} else if gate.Input != input {
				t.Errorf("the %s track gates its builds on both %s and %s; complementary gates read one param", track, input, gate.Input)
			}
			switch gate.Operator {
			case "notin":
				if notin != nil {
					t.Errorf("the %s track has two catch-all builds; exactly one build takes the values no other names", track)
				}
				notin = append([]string{}, gate.Values...)
			case "in":
				inTasks++
				for _, value := range gate.Values {
					if other, taken := inValues[value]; taken {
						t.Errorf("the %s track builds %s in both %s and %s", track, value, other, task.Name)
					}
					inValues[value] = task.Name
				}
			default:
				t.Errorf("the %s track's build %s is gated with %q; complementary gates use in and notin", track, task.Name, gate.Operator)
			}
		}
		switch {
		case len(ungated) == 1 && notin == nil && inTasks == 0:
		case len(ungated) == 0 && notin != nil:
			excluded := map[string]bool{}
			for _, value := range notin {
				excluded[value] = true
			}
			if len(excluded) != len(inValues) {
				t.Errorf("the %s track's catch-all build excludes %v but the gated builds take %v; every excluded value must be built by exactly one other build", track, notin, inValues)
			}
			for value := range inValues {
				if !excluded[value] {
					t.Errorf("the %s track builds %s twice: in its own build and in the catch-all", track, value)
				}
			}
		default:
			t.Errorf("the %s track does not run exactly one build: ungated %v, catch-all %v, gated %d", track, ungated, notin, inTasks)
		}
	}
}

// A function build keeps Google's runtime out of the image and builds on its
// own stack: each build task of the google-function track passes the entry
// point, Google's runtime id and X_GOOGLE_SKIP_RUNTIME_LAUNCH, and its run
// image is the scratch image of the stack its builder belongs to. An image
// built with its own copy of the runtime would serve that copy, which Google's
// automatic base-image updates never patch; a builder and run image from two
// stacks would build against one operating system and run on another.
func TestContent_aFunctionBuildLeavesItsRuntimeToGooglesBase(t *testing.T) {
	raw, _ := Track("google-function")
	var pipeline struct {
		Spec struct {
			Tasks []struct {
				Name    string `json:"name"`
				TaskRef struct {
					Name string `json:"name"`
				} `json:"taskRef"`
				Params []struct {
					Name  string `json:"name"`
					Value any    `json:"value"`
				} `json:"params"`
			} `json:"tasks"`
		} `json:"spec"`
	}
	if err := yaml.Unmarshal(raw, &pipeline); err != nil {
		t.Fatalf("parsing the google-function track: %v", err)
	}
	stackOf := regexp.MustCompile(`/serverless-runtimes/(google-[0-9]+)(-full)?/`)
	builds := 0
	for _, task := range pipeline.Spec.Tasks {
		if task.TaskRef.Name != "buildpacks" {
			continue
		}
		builds++
		params := map[string]any{}
		for _, p := range task.Params {
			params[p.Name] = p.Value
		}
		builder, _ := params["BUILDER_IMAGE"].(string)
		runImage, _ := params["RUN_IMAGE"].(string)
		builderStack := stackOf.FindStringSubmatch(builder)
		runStack := stackOf.FindStringSubmatch(runImage)
		if builderStack == nil || !strings.Contains(builder, "-full/builder/") {
			t.Errorf("build %s does not run in one of Google's builders: %q", task.Name, builder)
			continue
		}
		if runStack == nil || !strings.Contains(runImage, "/scratch/$(params.function-runtime)") {
			t.Errorf("build %s does not run on Google's scratch image for the function's runtime: %q", task.Name, runImage)
			continue
		}
		if builderStack[1] != runStack[1] {
			t.Errorf("build %s builds on %s and runs on %s; a builder and its run image are one stack", task.Name, builderStack[1], runStack[1])
		}
		env, _ := params["ENV_VARS"].([]any)
		have := map[string]bool{}
		for _, e := range env {
			value, _ := e.(string)
			have[value] = true
		}
		for _, want := range []string{"GOOGLE_FUNCTION_TARGET=$(params.function-target)", "GOOGLE_RUNTIME=$(params.function-runtime)", "X_GOOGLE_SKIP_RUNTIME_LAUNCH=true"} {
			if !have[want] {
				t.Errorf("build %s does not set %s", task.Name, want)
			}
		}
	}
	if builds == 0 {
		t.Fatal("the google-function track has no build")
	}
}

// Every image the content can run is digest-pinned: the tag documents
// intent, the digest is what the cluster pulls, so a build is reproducible
// and immune to upstream tag mutation -- and the derived allowlist an
// air-gapped cluster mirrors is immutable.
func TestImages_everyImageIsDigestPinned(t *testing.T) {
	images, err := Images()
	if err != nil {
		t.Fatal(err)
	}
	if len(images) == 0 {
		t.Fatal("the content runs no images at all -- the derivation is broken")
	}
	for _, image := range images {
		if !strings.Contains(image, "@sha256:") {
			t.Errorf("image %q is not digest-pinned", image)
		}
		if strings.Contains(image, "$(") {
			t.Errorf("image %q is an unresolved param reference", image)
		}
	}
}

// The derived image set is recorded so an image can never enter or leave
// silently: a content change that alters what the cluster pulls shows up
// here as a reviewed diff, beside the Version bump the digest test forces.
func TestImages_matchTheRecordedSet(t *testing.T) {
	images, err := Images()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"amazon/aws-cli:2.43.3@sha256:60216609894490414bd7b7e59738bd5fccbc885d131dd2d862c704766307c25d",
		"bitnamilegacy/kubectl:latest@sha256:cd354d5b25562b195b277125439c23e4046902d7f1abc0dc3c75aad04d298c17",
		"cimg/android:2026.12.1-node@sha256:4a6556065fdf43424887fc76a056223b7d931610e01d7032d1d24b52d6197082",
		"docker.io/library/bash:5.1.4@sha256:c523c636b722339f41b6a431b44588ab2f762c5de5ec3bd7964420ff982fb1d9",
		"docker.io/library/busybox:1.37.0-musl@sha256:ab3c17bffe320906cb217e1ef8d840a2c188a4a133b53216f6f10acb6360981d",
		"ghcr.io/astral-sh/uv:python3.13-bookworm-slim@sha256:531f855bda2c73cd6ef67d56b733b357cea384185b3022bd09f05e002cd144ca",
		"ghcr.io/oras-project/oras:v1.2.3@sha256:63266a046d1cf5ebebb1461733ed7548148f122e0d422096e177cfa70b521cb1",
		"ghcr.io/tektoncd-catalog/git-clone:v1.1.0@sha256:b7fe6c370322586feb555c807f3fae7ca5d62c20ebbcca987114e69366151957",
		"ghcr.io/tektoncd/github.com/tektoncd/pipeline/cmd/git-init:v0.45.0@sha256:8ab0f58d8381b0b71f5b2bae1f63522989d739e3154d8cab1bacfa0ef5317214",
		"golang:1.25-bookworm@sha256:3b4a11519ad929d1e1d261a12cff056f0c85b735253d7d861346b9c6f8b36437",
		"maven:3.9-eclipse-temurin-25@sha256:93b8a14ea2f412782e4e842651273b4d903e35cc496284f178fbbe2d67d00976",
		"mcr.microsoft.com/dotnet/sdk:11.0@sha256:d50f6bd1a60bcc7a16eb0ea542e5663a7ddba5308a35f106c53e5c4465873831",
		"moby/buildkit:v0.23.2-rootless@sha256:cab936745de5d673465948f1e93ff4d6e372bbe33f218afd3314eba45a6f85a9",
		"node:22-bookworm-slim@sha256:c88745c2d38bc82ba20d2bdfdb18423b1d2b8968dbcfc6dbae140044ed14b31e",
		"node:24.23.0-bookworm-slim@sha256:f3690d9da7fcdea20facb2f14f08cbd0f6e442164d8b4bae44f11e850597b48f",
		"node:26-bookworm-slim@sha256:91800df00693b328158b9ed5ed77eb28d63afdba500fed37789eed57dc17e214",
		"oven/bun:1.4.5-debian@sha256:3dddea58e1f8f2240eca906b023fedb944f9a8352515a35309fd0c879fe00aaa",
		"paketobuildpacks/builder-jammy-base:latest@sha256:f93da4e8abc73ab3555793d3a992b724ba7d0baafffeddb1219cf5c433fcf3b2",
		"public.ecr.aws/sam/build-dotnet10:1.176.0-20261223040809@sha256:1d1f4a1c2c31fec7cb1a9006c360d3e4e5ff5519d85d68e3389233e449d22e09",
		"public.ecr.aws/sam/build-java11.al2023:1.176.0-20261223041724@sha256:085fb09d8eadab7fcb0a5a32cc0e6ee6d63af688a4540859e940f23d930bd2d2",
		"public.ecr.aws/sam/build-java11:1.176.0-20261223040757@sha256:cd1e69995847dfc0209df9d122d6ace24247e22b8b2afe72e281001c07e54cac",
		"public.ecr.aws/sam/build-java17.al2023:1.176.0-20261223041735@sha256:dcf48fd7c9154855d4642f0aedf59e54e01f422cfdffaddc0888fd8696da1b6f",
		"public.ecr.aws/sam/build-java17:1.176.0-20261223040802@sha256:b127ebb41648a1f78273ffb6929a682a3b8cb0a7b46aedb7b8d7004b8279d0a9",
		"public.ecr.aws/sam/build-java21:1.176.0-20261223040810@sha256:056eb2453b8e9a127f5c29f5d89b1a1cf859c2ef9908a59a56422644e56dcda3",
		"public.ecr.aws/sam/build-java25:1.176.0-20261223040806@sha256:19eb0bf91e319557d4f07a2424953570863d1a048ff764b875a3e302a6eb8d03",
		"public.ecr.aws/sam/build-java8.al2023:1.176.0-20261223041721@sha256:065e60c9a25150c980a2979b474cbc25cc087471e9270d11a49c4aa44d243f65",
		"public.ecr.aws/sam/build-java8.al2:1.176.0-20261223040803@sha256:e7a17d9a1c2e454e524513faf8a77e0bfdf5ba9adbdc70115912704699025056",
		"public.ecr.aws/sam/build-nodejs22.x:1.176.0-20261223041301@sha256:091310d37f6c4eef182f3449dcf3dc618c7b142c920dc16356087447d60d8250",
		"public.ecr.aws/sam/build-nodejs24.x:1.176.0-20261223041320@sha256:134b0be8d78f1e91599621baae91d7cfd9fece322009b8051b19c1c1dfec427b",
		"public.ecr.aws/sam/build-nodejs26.x:1.176.0-20261223041322@sha256:76501448df5fb98dead773b9af105f2d6cdca999a1e757d343e572417f4f7e15",
		"public.ecr.aws/sam/build-provided.al2023:1.176.0-20261223041318@sha256:953f04f2b1b705af0b1297f5fbe565cd556388177fd73b0fdb3b778f83537261",
		"public.ecr.aws/sam/build-python3.11:1.176.0-20261223041735@sha256:2cf6026d8e3ef3712e20029e0bec7fbc908fb2539da2d3f188e8c6ed07fb9d11",
		"public.ecr.aws/sam/build-python3.12:1.176.0-20261223041730@sha256:7056db4658f19c7fc351af9a6c977af7abeaf702af0ffdb8c765b899af7a4398",
		"public.ecr.aws/sam/build-python3.13:1.176.0-20261223041745@sha256:b12be150999316e8611cdfd6b5b54bf8824581abf152e45ad690e6e249b9b50f",
		"public.ecr.aws/sam/build-python3.14:1.176.0-20261223041736@sha256:3bbfc3e0f4ff47cf7465561a37c458e6b6d7353b98b0bd9e8f56f5971123f569",
		"public.ecr.aws/sam/build-python3.15:1.176.0-20261223041734@sha256:d2ffb0489b8fd0dcc30c467a65a0ffa68c643e130c0861c7527609c568d55cd1",
		"public.ecr.aws/sam/build-ruby3.3:1.176.0-20261223041730@sha256:4b8e180b39520a2f69b66528d3e0c346bcba31482b8ebd86fc4a3e110ddc24d6",
		"public.ecr.aws/sam/build-ruby3.4:1.176.0-20261223041736@sha256:9d9fee7fe6d3c13f772c35dd3e6aded1c18e5b7f3803aad50f63e631f39c2189",
		"public.ecr.aws/sam/build-ruby4.0:1.176.0-20261223041722@sha256:45f3767ffb29b35ccfee24df0e4950f8494c3db9b203fbf29c640f029c16d210",
		"us-central1-docker.pkg.dev/serverless-runtimes/google-22-full/builder/universal:latest@sha256:cb442fcbd48ad61af133b7b18fb945ca4e4a85fb664064fcfdcbed5dee4b0c4d",
		"us-central1-docker.pkg.dev/serverless-runtimes/google-24-full/builder/universal:latest@sha256:1d36b16561900381f202994167d543b88c3238c2ba767dce428fdfec0b953112",
	}
	if !reflect.DeepEqual(images, want) {
		t.Fatalf("the derived image set changed.\n got: %s\nwant: %s\nIf the content change is intended, update this list (and Version).", strings.Join(images, "\n      "), strings.Join(want, "\n      "))
	}
}

// reviewedLedger is the ledger as last reviewed, line for line. The ledger is
// append-only, and a hand edit of an old line would quietly rename a content
// state a run record already carries; this list is a second copy that edit
// would also have to change, in plain sight. When you record a new Version,
// add its line here in the same change -- the gate allows exactly one ledger
// line beyond this list, the one being recorded.
var reviewedLedger = []string{
	"v3 a4c48a698cfbefe3ae509a8885f918dcdbc3fb141bdaccf7ef19f15fe6bbc3be",
	"v4 1e77e9bfd8b375fe1192efec9ee765c8f6cb69deb12dfdaf2a8420894479e78e",
	"v5 5e175757dcfe53f2267365d7bdff725182bfc41146b147437cd1f5538cf085eb",
	"v6 5bfbc81dc8380efea1a4e2fdc3e592c09181bae7289dc76b902a184e97e698fa",
	"v7 fd738ac9d4f81d74692cd7a5705ecea18db28c6915161dda372857eb0baccf56",
	"v8 edbafddc965a05a343ba736924d633949932861b0ead3d4417d11f395392d646",
	"v9 674e42c1d0dbf3b624459631467f09ee6efdb7f19e34147c4ab41a213affb7b4",
	"v10 e20b7f0efcfbf30a810cda14631b9d943734b91e6767249d4b4414e253514be3",
	"v11 91c06969eba215aee707960adee2527469881192c6d087ff7641cb363f8fa4e7",
	"v12 0569682c693da6c5e2e8fbef41db287d876f7fb46a022088abfa9cb76a16e647",
	"v13 134696494c8c51c7a0a21d648646a7637ec904a2809d47de24449d222e673205",
	"v14 86e4dcbb187bc4f76c3d9e4ce532bb875e776463777320bb137e123a11129ba8",
	"v15 ce638d3204f0c49062fb813d01544c8f4579090e544b37cc5fae8b9823928a9e",
	"v16 7b54b02b096116c250f1d24cc8ad1e5d1dc645428281d0e897199790c4833dc9",
	"v17 8e0da9168b5a5ce7aed6e68a2417f638d6ed1419c69db1ad2feb3be1bcf6d3f3",
	"v18 651a46fffd770a82b2fc9fbfcb619bb22c8bc746152403697e1ecc18a7456638",
	"v19 ae55f29ab7d5a778cc6dd21e664bd327fd61da123ec963488be47c10d8dbc2d9",
	"v20 f1c9739a283b04a6aa0a056c69753bd90df51a707294fc8ca5b3bb82594cc179",
	"v21 0427e5c267c3f323f42bb912b3a7ceb83f2c1865d3fd528f85e18c02d163e82b",
	"v22 23ee30a3f569895bc5e2a9b7ca213b84856423bd7ac7e77b10b118f79f2285f0",
	"v23 73156eca4f2d84dd58ea76fbb7f54dbafdb02d7cbf2c264dc7747c8b120acea5",
	"v24 087aaa01abc14cd0d9bc98ba6c36eae170628f769cb0fd7c53d9249450693e5c",
	"v25 f1080ecf0ae6307c2959c0a0336e7d137a3b778caecaf900c406aac70be03e69",
	"v26 df28e074e35a7a61fc043288d45eddecbdaca7018617261be3c2fd0f35da4d68",
	"v27 7ad03cd3e270f5685d39d36522fb73fe3c64fca0b9edab62910a3983636eb271",
}

func TestContent_theLedgerNeverRewritesARecordedState(t *testing.T) {
	ledger := readContentLedger(t, filepath.Join("testdata", "content-digest.txt"))
	for i, want := range reviewedLedger {
		if i >= len(ledger.lines) {
			t.Fatalf("the ledger lost %q -- a recorded content state is never removed", want)
		}
		if ledger.lines[i] != want {
			t.Fatalf("ledger line %d reads %q, but it was recorded as %q -- a recorded content state is never rewritten; restore the line and record a new Version instead", i+1, ledger.lines[i], want)
		}
	}
	if extra := len(ledger.lines) - len(reviewedLedger); extra > 1 {
		t.Fatalf("the ledger has %d lines beyond reviewedLedger (%v) -- add each recorded line to reviewedLedger in the change that records it", extra, ledger.lines[len(reviewedLedger):])
	}
}

// contentLedger is testdata/content-digest.txt read both ways: what each
// Version names, and which Version names each content state. Lines starting
// with '#' are commentary.
type contentLedger struct {
	digestOf  map[string]string
	versionOf map[string]string
	lines     []string // the pairs in ledger order, "<Version> <digest>"
}

func readContentLedger(t *testing.T, path string) contentLedger {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading the content ledger: %v", err)
	}
	ledger := contentLedger{digestOf: map[string]string{}, versionOf: map[string]string{}}
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 {
			t.Fatalf("%s:%d: want \"<Version> <digest>\", got %q", path, i+1, line)
		}
		version, digest := fields[0], fields[1]
		if earlier, ok := ledger.digestOf[version]; ok {
			t.Fatalf("%s:%d: %s is recorded twice (%s and %s) -- one Version names one content state", path, i+1, version, earlier, digest)
		}
		if earlier, ok := ledger.versionOf[digest]; ok {
			t.Fatalf("%s:%d: content %s is recorded as both %s and %s -- one content state carries one Version", path, i+1, digest, earlier, version)
		}
		ledger.digestOf[version] = digest
		ledger.versionOf[digest] = version
		ledger.lines = append(ledger.lines, version+" "+digest)
	}
	return ledger
}

func computeDigest(t *testing.T) string {
	t.Helper()
	files, err := allFiles()
	if err != nil {
		t.Fatalf("walking embedded content: %v", err)
	}
	paths := make([]string, 0, len(files))
	for path := range files {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	h := sha256.New()
	for _, path := range paths {
		h.Write([]byte(path))
		h.Write([]byte{0})
		h.Write(files[path])
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}
