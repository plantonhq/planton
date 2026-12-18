package tekton

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// pinScript is the pin as the pin step writes it: the script between the
// step's heredoc markers.
func pinScript(t *testing.T) string {
	t.Helper()
	step, err := PinStep()
	if err != nil {
		t.Fatal(err)
	}
	script, _ := step["script"].(string)
	const open, end = "<<'PLATFORM_CPU_PIN'\n", "\nPLATFORM_CPU_PIN\n"
	i, j := strings.Index(script, open), strings.Index(script, end)
	if i < 0 || j < i {
		t.Fatal("the pin step writes no pin between its PLATFORM_CPU_PIN markers")
	}
	return script[i+len(open):j] + "\n"
}

// pinFixture is a machine the pin reads: its CPUs, how busy each was between
// two /proc/stat samples, and the step's own allowed CPUs.
type pinFixture struct {
	dir string
}

func newPinFixture(t *testing.T, cpus int) *pinFixture {
	t.Helper()
	dir := t.TempDir()
	status := fmt.Sprintf("Name:\tstep\nCpus_allowed_list:\t0-%d\n", cpus-1)
	if err := os.WriteFile(filepath.Join(dir, "status"), []byte(status), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pin"), []byte(pinScript(t)), 0o755); err != nil {
		t.Fatal(err)
	}
	f := &pinFixture{dir: dir}
	var before strings.Builder
	before.WriteString("cpu  0 0 0 0 0 0 0 0 0 0\n")
	for i := 0; i < cpus; i++ {
		fmt.Fprintf(&before, "cpu%d 0 0 0 0 0 0 0 0 0 0\n", i)
	}
	if err := os.WriteFile(filepath.Join(dir, "before"), []byte(before.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	return f
}

// sample writes a /proc/stat whose CPUs were busy as given over the 1000
// ticks since the "before" sample.
func (f *pinFixture) sample(t *testing.T, name string, busy []float64) {
	t.Helper()
	var b strings.Builder
	b.WriteString("cpu  0 0 0 0 0 0 0 0 0 0\n")
	for i, fraction := range busy {
		used := int(1000 * fraction)
		fmt.Fprintf(&b, "cpu%d %d 0 0 %d 0 0 0 0 0 0\n", i, used, 1000-used)
	}
	if err := os.WriteFile(filepath.Join(f.dir, name), []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

// choose runs `pin choose` with the machine's own tools and returns the
// CPUs it picked and how busy the current CPUs were with other work.
func (f *pinFixture) choose(t *testing.T, host, after string, args ...string) (cpus, foreign string) {
	t.Helper()
	if _, err := exec.LookPath("awk"); err != nil {
		t.Skip("awk is not on this machine")
	}
	cmd := exec.Command("sh", append([]string{filepath.Join(f.dir, "pin"), "choose",
		filepath.Join(f.dir, "before"), filepath.Join(f.dir, after)}, args...)...)
	cmd.Env = append(os.Environ(), "PIN_BUSYBOX=", "PIN_STATUS="+filepath.Join(f.dir, "status"), "PIN_HOSTNAME="+host)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("pin choose: %v\n%s", err, out)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) != 2 {
		t.Fatalf("pin choose printed %q, want the CPUs and the foreign load", out)
	}
	return lines[0], lines[1]
}

func TestPin_choosesTheLeastBusyCPUs(t *testing.T) {
	f := newPinFixture(t, 8)
	f.sample(t, "after", []float64{1, 1, 0, 0, 0.8, 0, 0.9, 0})
	cpus, _ := f.choose(t, "build-a", "after", "3")
	for _, busy := range []string{"0", "1", "4", "6"} {
		for _, picked := range strings.Split(cpus, ",") {
			if picked == busy {
				t.Fatalf("picked %s, which includes busy CPU %s", cpus, busy)
			}
		}
	}
	if n := len(strings.Split(cpus, ",")); n != 3 {
		t.Fatalf("picked %s; the count is the step's cap, 3", cpus)
	}
}

// Two builds that land on an idle machine together break the tie
// differently, so they do not start on the same CPUs.
func TestPin_twoBuildsOnAnIdleMachineStartApart(t *testing.T) {
	f := newPinFixture(t, 8)
	f.sample(t, "after", make([]float64, 8))
	a, _ := f.choose(t, "build-a-pod", "after", "2")
	c, _ := f.choose(t, "build-c-x", "after", "2")
	if a == c {
		t.Fatalf("both builds picked %s", a)
	}
}

// A step's own load is never held against the CPUs it holds, so a busy
// build does not move away from its own work.
func TestPin_aBuildStaysOnItsOwnWork(t *testing.T) {
	f := newPinFixture(t, 8)
	f.sample(t, "after", []float64{1, 1, 0, 0, 0, 0, 0, 0})
	cpus, foreign := f.choose(t, "build-a", "after", "2", "0,1", "2.0")
	if cpus != "0,1" || foreign != "0.00" {
		t.Fatalf("picked %s with foreign load %s; a build on its own work stays where it is", cpus, foreign)
	}
}

// When other work holds the step's CPUs while others sit idle, the pin
// reports that load and picks idle CPUs, the same number as before.
func TestPin_aBuildMovesOffCPUsAnotherBuildHolds(t *testing.T) {
	f := newPinFixture(t, 8)
	f.sample(t, "after", []float64{0, 0, 0, 0, 0, 0, 1, 1})
	cpus, foreign := f.choose(t, "build-b", "after", "2", "6,7", "1.0")
	if cpus == "6,7" || len(strings.Split(cpus, ",")) != 2 {
		t.Fatalf("picked %s; a build sharing its CPUs moves to two idle ones", cpus)
	}
	if foreign != "1.00" {
		t.Fatalf("foreign load %s, want 1.00 (two CPUs busy, one of them the build's own)", foreign)
	}
}

// After one build moves, the other sees it on its new CPUs and does not
// follow it there: the two do not chase each other.
func TestPin_aSecondBuildDoesNotFollowTheFirst(t *testing.T) {
	f := newPinFixture(t, 8)
	// Build A moved to 2,3 and works there; build B on 0,1 shares nothing.
	f.sample(t, "after", []float64{1, 1, 1, 1, 0, 0, 0, 0})
	cpus, foreign := f.choose(t, "build-b", "after", "2", "0,1", "2.0")
	if cpus != "0,1" || foreign != "0.00" {
		t.Fatalf("build B picked %s with foreign load %s; it should stay apart from A", cpus, foreign)
	}
}

// The watcher runs pinned, so its own Cpus_allowed_list is only the CPUs the
// step holds; it chooses among the step's whole list, read before the pin.
func TestPin_theWatcherChoosesAmongAllTheStepsCPUs(t *testing.T) {
	f := newPinFixture(t, 8)
	pinned := "Name:\tstep\nCpus_allowed_list:\t6-7\n"
	if err := os.WriteFile(filepath.Join(f.dir, "status"), []byte(pinned), 0o644); err != nil {
		t.Fatal(err)
	}
	f.sample(t, "after", []float64{0, 0, 0, 0, 0, 0, 1, 1})
	t.Setenv("PIN_ALLOWED", "0 1 2 3 4 5 6 7")
	cpus, _ := f.choose(t, "build-b", "after", "2", "6,7", "1.0")
	if cpus == "6,7" {
		t.Fatalf("picked %s; the watcher must see the CPUs the step may use, not only those it holds", cpus)
	}
}

// A step with no CPU cap (a laptop's build cluster) runs unpinned.
func TestPin_aStepWithNoCapRunsUnpinned(t *testing.T) {
	f := newPinFixture(t, 8)
	cg := filepath.Join(f.dir, "cgroup")
	if err := os.MkdirAll(cg, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cg, "cpu.max"), []byte("max 100000\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", filepath.Join(f.dir, "pin"), "--", "echo", "ran")
	cmd.Env = append(os.Environ(), "PIN_BUSYBOX=", "PIN_CGROUP="+cg, "PIN_STATUS="+filepath.Join(f.dir, "status"))
	out, err := cmd.CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "ran" {
		t.Fatalf("pin -- echo ran: %v %q", err, out)
	}
}

// A pinned script that waits for its own children, with its output piped,
// finishes: the pin's watcher is detached and silent.
func TestPin_aPinnedScriptThatWaitsStillFinishes(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("pinning needs Linux")
	}
	if _, err := exec.LookPath("taskset"); err != nil {
		t.Skip("taskset is not on this machine")
	}
	f := newPinFixture(t, 1)
	cg := filepath.Join(f.dir, "cgroup")
	if err := os.MkdirAll(cg, 0o755); err != nil {
		t.Fatal(err)
	}
	// A cap of one CPU on a machine that may use more.
	if err := os.WriteFile(filepath.Join(cg, "cpu.max"), []byte("100000 100000\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", filepath.Join(f.dir, "pin"), "--", "sh", "-c", "sleep 0.1 & wait; echo done")
	cmd.Env = append(os.Environ(), "PIN_BUSYBOX=", "PIN_CGROUP="+cg)
	done := make(chan struct{})
	var out []byte
	var err error
	go func() { out, err = cmd.Output(); close(done) }()
	select {
	case <-done:
		if err != nil || strings.TrimSpace(string(out)) != "done" {
			t.Fatalf("pinned script: %v %q", err, out)
		}
	case <-time.After(30 * time.Second):
		_ = cmd.Process.Kill()
		t.Fatal("a pinned script that waits for its children never finished")
	}
}

// measureScript is the step measure as the pin step writes it: the script
// between the step's heredoc markers.
func measureScript(t *testing.T) string {
	t.Helper()
	step, err := PinStep()
	if err != nil {
		t.Fatal(err)
	}
	script, _ := step["script"].(string)
	const open, end = "<<'PLATFORM_STEP_MEASURE'\n", "\nPLATFORM_STEP_MEASURE\n"
	i, j := strings.Index(script, open), strings.Index(script, end)
	if i < 0 || j < i {
		t.Fatal("the pin step writes no measure between its PLATFORM_STEP_MEASURE markers")
	}
	return script[i+len(open):j] + "\n"
}

// measureFixture is one step's cgroup as the measure reads it, the folder of
// every step's reading, and the task's result.
type measureFixture struct {
	dir, cgroup, usage, result, script string
}

func newMeasureFixture(t *testing.T) *measureFixture {
	t.Helper()
	if _, err := exec.LookPath("awk"); err != nil {
		t.Skip("awk is not on this machine")
	}
	dir := t.TempDir()
	f := &measureFixture{
		dir:    dir,
		cgroup: filepath.Join(dir, "cgroup"),
		usage:  filepath.Join(dir, "usage"),
		result: filepath.Join(dir, "results", UsageResultName),
		script: filepath.Join(dir, "measure"),
	}
	for _, d := range []string{f.cgroup, f.usage, filepath.Dir(f.result)} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(f.script, []byte(measureScript(t)), 0o755); err != nil {
		t.Fatal(err)
	}
	return f
}

// cgroupReads writes the step's cgroup files; an empty value leaves the file out.
func (f *measureFixture) cgroupReads(t *testing.T, files map[string]string) {
	t.Helper()
	for name, value := range files {
		path := filepath.Join(f.cgroup, name)
		if value == "" {
			_ = os.Remove(path)
			continue
		}
		if err := os.WriteFile(path, []byte(value+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// aSmallBuild is a step at Small: 8 GiB and 2 CPUs, 3 GiB in use of which
// 1.5 GiB is held (1 GiB anonymous, 0.5 GiB shared) and 1 GiB inactive file
// cache, the kernel's high-water mark at 5 GiB.
func aSmallBuild() map[string]string {
	return map[string]string{
		"memory.current": "3221225472",
		"memory.stat":    "anon 1073741824\nfile 1610612736\nshmem 536870912\ninactive_file 1073741824\nactive_file 0",
		"memory.peak":    "5368709120",
		"memory.max":     "8589934592",
		"cpu.stat":       "usage_usec 1500000\nuser_usec 1000000",
		"cpu.max":        "200000 100000",
	}
}

func (f *measureFixture) env() []string {
	return append(os.Environ(), "PIN_BUSYBOX=", "PIN_CGROUP="+f.cgroup, "MEASURE_DIR="+f.usage, "MEASURE_EVERY=0.1")
}

// measure runs the measure for a step while a process of the given length
// lives, and waits for it to end.
func (f *measureFixture) measure(t *testing.T, step string, lives time.Duration) {
	t.Helper()
	life := exec.Command("sleep", fmt.Sprintf("%.1f", lives.Seconds()))
	if err := life.Start(); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", f.script, step, fmt.Sprint(life.Process.Pid), f.result)
	cmd.Env = f.env()
	done := make(chan error, 1)
	go func() { done <- cmd.Run() }()
	_ = life.Wait()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("measure %s: %v", step, err)
		}
	case <-time.After(20 * time.Second):
		_ = cmd.Process.Kill()
		t.Fatalf("the measure for %s never ended after its step did", step)
	}
}

func (f *measureFixture) reading(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(f.result)
	if err != nil {
		t.Fatalf("the task's usage result: %v", err)
	}
	return strings.TrimSpace(string(data))
}

// A step's reading is the memory it held that the kernel could not reclaim
// (anonymous and shared, never the cache a build's layers leave), its working
// set, the kernel's high-water mark, its CPU time and the limits its cgroup
// enforces.
func TestMeasure_readsTheStepsWorkingSetAndItsLimits(t *testing.T) {
	f := newMeasureFixture(t)
	f.cgroupReads(t, aSmallBuild())
	f.measure(t, "build-and-push", 300*time.Millisecond)
	want := "v1 h=1610612736 w=2147483648 c=1500000 m=8589934592 q=2000 n=1 p=5368709120"
	if got := f.reading(t); got != want {
		t.Fatalf("reading %q, want %q", got, want)
	}
}

// The held memory and the working set kept are the largest the step reached,
// not its last.
func TestMeasure_keepsTheMostTheStepHeld(t *testing.T) {
	f := newMeasureFixture(t)
	f.cgroupReads(t, aSmallBuild())
	f.cgroupReads(t, map[string]string{
		"memory.current": "7516192768", // 6 GiB working set
		"memory.stat":    "anon 6442450944\nshmem 0\ninactive_file 1073741824",
	})
	go func() {
		time.Sleep(400 * time.Millisecond)
		f.cgroupReads(t, map[string]string{
			"memory.current": "2147483648", // back to 1 GiB
			"memory.stat":    "anon 1073741824\nshmem 0\ninactive_file 1073741824",
		})
	}()
	f.measure(t, "build-and-push", 900*time.Millisecond)
	if got := f.reading(t); !strings.HasPrefix(got, "v1 h=6442450944 w=6442450944 ") {
		t.Fatalf("reading %q, want the 6 GiB held and working set kept", got)
	}
}

// Every step keeps its own reading and the task's line folds them all: the
// largest working set, the CPU time added up, the steps counted. Two
// measures alive at once (the next step starts before the last one's
// container ends) never lose each other's reading.
func TestMeasure_foldsEveryStepOfTheTask(t *testing.T) {
	f := newMeasureFixture(t)
	f.cgroupReads(t, aSmallBuild())
	first := exec.Command("sleep", "1")
	if err := first.Start(); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", f.script, "prepare", fmt.Sprint(first.Process.Pid), f.result)
	cmd.Env = f.env()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	f.measure(t, "build-and-push", 300*time.Millisecond)
	_ = first.Wait()
	_ = cmd.Wait()
	want := "v1 h=1610612736 w=2147483648 c=3000000 m=8589934592 q=2000 n=2 p=5368709120"
	if got := f.reading(t); got != want {
		t.Fatalf("reading %q, want %q", got, want)
	}
}

// What no measure sees is counted on the task's line: steps that run their
// image's own entrypoint and sidecars.
func TestMeasure_countsWhatItCannotSee(t *testing.T) {
	f := newMeasureFixture(t)
	f.cgroupReads(t, aSmallBuild())
	if err := os.WriteFile(filepath.Join(f.usage, ".unmeasured"), []byte("u=1 s=2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f.measure(t, "build-and-push", 200*time.Millisecond)
	if got := f.reading(t); !strings.HasSuffix(got, " u=1 s=2") {
		t.Fatalf("reading %q, want the unmeasured step and sidecars counted", got)
	}
}

// A kernel without memory.peak gives no high-water mark; the rest stands.
func TestMeasure_aKernelWithoutMemoryPeak(t *testing.T) {
	f := newMeasureFixture(t)
	f.cgroupReads(t, aSmallBuild())
	f.cgroupReads(t, map[string]string{"memory.peak": ""})
	f.measure(t, "build-and-push", 200*time.Millisecond)
	if got := f.reading(t); got != "v1 h=1610612736 w=2147483648 c=1500000 m=8589934592 q=2000 n=1" {
		t.Fatalf("reading %q, want no p= without memory.peak", got)
	}
}

// A step with no memory wall (a laptop's build cluster) or on cgroup v1 is
// not measured: no result is written.
func TestMeasure_aStepWithNoMemoryWallIsNotMeasured(t *testing.T) {
	for name, reads := range map[string]map[string]string{
		"no wall":   {"memory.max": "max"},
		"cgroup v1": {"memory.max": "", "memory.limit_in_bytes": "8589934592"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newMeasureFixture(t)
			f.cgroupReads(t, aSmallBuild())
			f.cgroupReads(t, reads)
			f.measure(t, "build-and-push", 200*time.Millisecond)
			if _, err := os.Stat(f.result); !os.IsNotExist(err) {
				t.Fatalf("a step with no memory wall wrote a reading (%v)", err)
			}
		})
	}
}

// The measure writes only its own reading and the task's result, each
// through a rename in its own folder: nothing on the root filesystem, no
// half-written file left behind.
func TestMeasure_writesOnlyItsReadingAndTheResult(t *testing.T) {
	f := newMeasureFixture(t)
	f.cgroupReads(t, aSmallBuild())
	f.measure(t, "build-and-push", 300*time.Millisecond)
	for dir, want := range map[string][]string{f.usage: {"build-and-push"}, filepath.Dir(f.result): {UsageResultName}} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		if strings.Join(names, ",") != strings.Join(want, ",") {
			t.Fatalf("%s holds %v, want only %v", dir, names, want)
		}
	}
}

// The pin starts the measure beside the step when the compiler asked for a
// reading, and the step runs exactly as it would without it.
func TestPin_startsTheMeasureBesideTheStep(t *testing.T) {
	f := newMeasureFixture(t)
	f.cgroupReads(t, aSmallBuild())
	f.cgroupReads(t, map[string]string{"cpu.max": "max 100000"}) // unpinned, so the test needs no taskset
	pin := filepath.Join(f.dir, "pin")
	if err := os.WriteFile(pin, []byte(pinScript(t)), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", pin, "--", "sh", "-c", "sleep 0.5; echo ran")
	cmd.Env = append(f.env(), "PIN_MEASURE="+f.script, UsageResultEnv+"="+f.result, StepNameEnv+"=build-and-push")
	out, err := cmd.Output()
	if err != nil || strings.TrimSpace(string(out)) != "ran" {
		t.Fatalf("pin -- the step: %v %q", err, out)
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		if data, err := os.ReadFile(f.result); err == nil && strings.HasPrefix(string(data), "v1 h=1610612736 ") {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("the pin started no measure beside the step")
		}
		time.Sleep(100 * time.Millisecond)
	}
}
