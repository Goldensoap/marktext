//go:build !windows

package gitgraph

import "os/exec"

func configureCommand(_ *exec.Cmd) {}
