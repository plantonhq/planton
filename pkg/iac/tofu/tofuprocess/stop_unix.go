//go:build unix

package tofuprocess

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
	"time"
)

// setProcessGroup makes the engine the leader of a process group of its own;
// its provider plugins start inside it.
func setProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// interrupt asks the engine alone to stop, and arranges for its whole group to
// be killed if the engine is still running once the grace has passed.
func interrupt(cmd *exec.Cmd, grace time.Duration) error {
	if cmd.Process == nil {
		return nil
	}
	leader := cmd.Process
	time.AfterFunc(grace, func() { killGroupWhileLeaderRuns(leader) })
	if err := leader.Signal(os.Interrupt); err != nil && !errors.Is(err, os.ErrProcessDone) {
		return err
	}
	return nil
}

// killGroupWhileLeaderRuns kills the engine's process group, but only while
// the engine itself has not been reaped: a live leader holds its pid as the
// group's id, so the signal cannot reach a group that reused the id. An engine
// that already exited has stopped its own plugins.
func killGroupWhileLeaderRuns(leader *os.Process) {
	if err := leader.Signal(syscall.Signal(0)); err != nil {
		return
	}
	_ = syscall.Kill(-leader.Pid, syscall.SIGKILL)
}
