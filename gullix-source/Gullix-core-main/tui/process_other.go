//go:build !windows

package tui

import "os/exec"

func prepareCoreProcess(*exec.Cmd) {}
