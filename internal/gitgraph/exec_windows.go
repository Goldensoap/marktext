//go:build windows

package gitgraph

import (
	"os/exec"
	"syscall"
)

// configureCommand prevents background git invocations from flashing a console
// window in GUI builds on Windows.
func configureCommand(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}
