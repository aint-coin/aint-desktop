//go:build windows

package aint

import (
	"os/exec"
	"syscall"
)

// createNoWindow keeps a console program started from this GUI application from
// opening a console window: without it Windows allocates one for java.exe, which
// the user would see popping up every time a node starts.
const createNoWindow = 0x08000000

// runInBackground makes cmd run without a window of its own.
func runInBackground(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
}
