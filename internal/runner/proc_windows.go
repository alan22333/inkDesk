//go:build windows

package runner

import (
	"os/exec"
	"strconv"
	"syscall"
)

// createNoWindow keeps node.exe and git.exe from flashing a console window
// when InkDesk is built as a GUI app (windowsgui subsystem).
const createNoWindow = 0x08000000

// configureProcess starts the child without a console window. Windows has no
// process groups to set up; taskkill /T terminates the whole tree instead.
func configureProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow, HideWindow: true}
}

func terminate(cmd *exec.Cmd) error { return kill(cmd) }

// kill ends the process and every process it started.
func kill(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	return exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run()
}
