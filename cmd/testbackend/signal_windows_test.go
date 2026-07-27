//go:build windows

package main

import (
	"os/exec"
	"syscall"
)

// Windows has no SIGINT/SIGTERM delivery to another process via os.Process.Signal
// ("not supported by windows" — confirmed against the standard library at test-writing
// time). The portable equivalent is CTRL_BREAK_EVENT delivered to a process group, which
// requires starting the child in its own group and calling GenerateConsoleCtrlEvent.
const (
	createNewProcessGroup = 0x00000200
	ctrlBreakEvent        = 1
)

func prepareForSignal(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNewProcessGroup}
}

func sendShutdownSignal(cmd *exec.Cmd) error {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	generateConsoleCtrlEvent := kernel32.NewProc("GenerateConsoleCtrlEvent")
	ret, _, err := generateConsoleCtrlEvent.Call(uintptr(ctrlBreakEvent), uintptr(cmd.Process.Pid))
	if ret == 0 {
		return err
	}
	return nil
}
