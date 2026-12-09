// Package tofuprocess decides how an OpenTofu (or Terraform) process runs and
// how it is stopped. Every caller that starts the engine goes through it, so
// there is one answer to "what happens to tofu when its work is cancelled".
//
// There are two ways to run the engine, and the caller says which:
//
//   - Detached: no person is at a terminal (the runner, a probe). The engine
//     leads a process group of its own, so its provider plugins, which stay in
//     that group, can be found again. Cancelling the command's context sends
//     SIGINT to the engine alone: OpenTofu then asks each provider to stop,
//     writes what state it holds and lets go of its lock. Providers are not
//     signalled, because a provider killed mid-call leaves OpenTofu nothing to
//     unwind. If the engine is still running InterruptGrace later, the whole
//     group is killed.
//
//   - Attached: a person runs the planton CLI at a terminal. The engine stays
//     in the terminal's foreground process group, so it owns the prompt (an
//     apply's approval) and receives the terminal's Ctrl-C itself, with
//     OpenTofu's own first and second interrupt. Provider plugins ignore
//     SIGINT, and the CLI holds SIGINT and SIGTERM (HoldSignals) while the
//     engine runs, so a Ctrl-C stops tofu instead of orphaning it.
//
// The runner's stop budget counts on InterruptGrace: the engine's stop plus the
// runner's own lock release must fit inside the job's heartbeat window.
package tofuprocess

import (
	"context"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"
)

// Mode says whether a person's terminal is attached to the engine.
type Mode int

const (
	// Detached runs the engine in a process group of its own and stops it
	// with an interrupt, then a kill of the group (see the package comment).
	Detached Mode = iota
	// Attached leaves the engine in the terminal's foreground group so the
	// terminal's prompt and Ctrl-C reach it directly.
	Attached
)

// InterruptGrace is how long a detached engine has between the SIGINT that
// asks it to stop and the SIGKILL sent to its whole process group.
const InterruptGrace = 10 * time.Second

// interruptGrace is the grace Detach applies; tests shorten it.
var interruptGrace = InterruptGrace

// Command builds the engine's command, bound to ctx and set up for mode.
func Command(ctx context.Context, mode Mode, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	if mode == Detached {
		Detach(cmd)
	}
	return cmd
}

// Detach sets up a command built with exec.CommandContext to run detached:
// in a process group of its own, interrupted alone when its context is
// cancelled, and its group killed if it outlives the grace. WaitDelay is only
// the backstop: past it, os/exec kills the leader and closes the pipes.
func Detach(cmd *exec.Cmd) {
	grace := interruptGrace
	setProcessGroup(cmd)
	cmd.Cancel = func() error { return interrupt(cmd, grace) }
	cmd.WaitDelay = grace + time.Second
}

// HoldSignals keeps the calling process alive through a terminal's Ctrl-C
// while an attached engine runs, so the engine, which received the same
// signal, decides how to stop. Call release once the engine has exited. A
// caught signal is reset to its default when the engine starts, so the engine
// still sees it; an ignored one would be inherited, which is why this catches
// instead of ignoring. Detached mode holds nothing.
func HoldSignals(mode Mode) (release func()) {
	if mode != Attached {
		return func() {}
	}
	held := make(chan os.Signal, 1)
	signal.Notify(held, os.Interrupt, syscall.SIGTERM)
	done := make(chan struct{})
	go func() {
		for {
			select {
			case <-held:
			case <-done:
				return
			}
		}
	}()
	return func() {
		signal.Stop(held)
		close(done)
	}
}
