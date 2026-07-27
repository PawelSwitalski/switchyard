//go:build !windows

package main

import (
	"os/exec"
	"syscall"
)

func prepareForSignal(cmd *exec.Cmd) {}

func sendShutdownSignal(cmd *exec.Cmd) error {
	return cmd.Process.Signal(syscall.SIGINT)
}
