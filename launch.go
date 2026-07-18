package main

import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

// launchExpose starts `netbird expose ...` in its own console window so the
// tunnel outlives this TUI. The new window shows the public URL and any
// netbird errors; closing it (or Ctrl+C inside it) ends the session.
func launchExpose(netbirdPath string, args []string) (int, error) {
	cmd := exec.Command(netbirdPath, args...)
	// NoInheritHandles is required: without it, os/exec wires the child's
	// stdio to the NUL device, and the new console window stays blank
	// (netbird prints the public URL to stderr). With it, the child gets
	// its own console's handles.
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags:    windows.CREATE_NEW_CONSOLE,
		NoInheritHandles: true,
	}
	if err := cmd.Start(); err != nil {
		return 0, err
	}
	pid := cmd.Process.Pid
	// Fully detach so the child never becomes a zombie waiting on us.
	_ = cmd.Process.Release()
	return pid, nil
}
