//go:build windows

package main

import (
	"os/exec"
	"syscall"
)

// hideWindow 别让每取一帧就闪一个黑窗口
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}
