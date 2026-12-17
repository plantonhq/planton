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
