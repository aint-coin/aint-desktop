//go:build !windows

package aint

import "os/exec"

// runInBackground is a no-op away from Windows, where the nodes inherit the
// stdout/stderr files they are given and no window is created for them.
func runInBackground(cmd *exec.Cmd) {}
