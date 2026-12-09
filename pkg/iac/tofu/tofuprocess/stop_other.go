//go:build !unix

package tofuprocess

import (
	"os/exec"
	"time"
)

// setProcessGroup does nothing where POSIX process groups do not exist.
func setProcessGroup(cmd *exec.Cmd) {}

// interrupt kills the engine where an interrupt cannot be sent to another
// process (Windows). The runner ships only on unix.
func interrupt(cmd *exec.Cmd, _ time.Duration) error {
	if cmd.Process == nil {
		return nil
	}
	return cmd.Process.Kill()
}
