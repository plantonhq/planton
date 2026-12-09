//go:build unix

package tofuprocess

import (
	"context"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// withGrace shortens the interrupt grace for one test.
func withGrace(t *testing.T, grace time.Duration) {
	t.Helper()
	saved := interruptGrace
	interruptGrace = grace
	t.Cleanup(func() { interruptGrace = saved })
}

// TestDetached_InterruptsTheLeaderThenKillsTheGroup proves the stop without a
// tofu binary: the leader traps SIGINT (as OpenTofu does) and keeps waiting on
// a child in its group, the way an engine waits on a provider that will not
// stop. The leader must see the interrupt, and once the grace passes nothing
// in its group may remain.
func TestDetached_InterruptsTheLeaderThenKillsTheGroup(t *testing.T) {
	withGrace(t, time.Second)
	marker := filepath.Join(t.TempDir(), "interrupted")
	script := `trap 'echo interrupted > "$1"' INT
sleep 60 &
child=$!
while kill -0 "$child" 2>/dev/null; do wait "$child"; done`

	ctx, cancel := context.WithCancel(context.Background())
	cmd := Command(ctx, Detached, "sh", "-c", script, "sh", marker)
	if err := cmd.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	pgid := cmd.Process.Pid
	waitDone := make(chan error, 1)
	go func() { waitDone <- cmd.Wait() }()

	time.Sleep(200 * time.Millisecond) // let the shell install its trap
	cancel()

	select {
	case <-waitDone:
	case <-time.After(interruptGrace + 5*time.Second):
		t.Fatal("Wait did not return within the grace after cancel")
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("the leader never saw the interrupt: %v", err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for syscall.Kill(-pgid, 0) != syscall.ESRCH {
		if time.Now().After(deadline) {
			t.Fatalf("process group %d still has live members after the grace", pgid)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// TestDetached_AnEngineThatStopsOnInterruptIsNotKilled proves the gentle path:
// a leader that exits on SIGINT ends the command long before the grace.
func TestDetached_AnEngineThatStopsOnInterruptIsNotKilled(t *testing.T) {
	withGrace(t, 5*time.Second)
	ctx, cancel := context.WithCancel(context.Background())
	cmd := Command(ctx, Detached, "sh", "-c", `trap 'exit 0' INT; while :; do sleep 0.1; done`)
	if err := cmd.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	time.Sleep(200 * time.Millisecond)
	started := time.Now()
	cancel()
	_ = cmd.Wait()
	if elapsed := time.Since(started); elapsed > 2*time.Second {
		t.Fatalf("an engine that stops on interrupt took %s; it was killed instead of interrupted", elapsed)
	}
}

// TestAttached_StaysInTheCallersProcessGroup proves an attached engine is not
// moved out of the terminal's foreground group.
func TestAttached_StaysInTheCallersProcessGroup(t *testing.T) {
	cmd := Command(context.Background(), Attached, "true")
	if cmd.SysProcAttr != nil && cmd.SysProcAttr.Setpgid {
		t.Fatal("an attached engine must stay in the caller's process group")
	}
	if cmd.Cancel != nil && cmd.WaitDelay != 0 {
		t.Fatal("an attached engine must not get the detached stop")
	}
}

// TestHoldSignals_AttachedSurvivesAnInterrupt proves the CLI outlives the
// terminal's Ctrl-C while an attached engine runs.
func TestHoldSignals_AttachedSurvivesAnInterrupt(t *testing.T) {
	release := HoldSignals(Attached)
	defer release()
	if err := syscall.Kill(os.Getpid(), syscall.SIGINT); err != nil {
		t.Fatalf("signal self: %v", err)
	}
	time.Sleep(100 * time.Millisecond) // the process is still here to say so
}
