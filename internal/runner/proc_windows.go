//go:build windows

package runner

import (
	"os/exec"
	"strconv"
)

// configureProcess needs nothing: Windows has no process groups to set up,
// and taskkill terminates the whole tree.
func configureProcess(cmd *exec.Cmd) {}

func terminate(cmd *exec.Cmd) error { return kill(cmd) }

// kill ends the process and every process it started.
func kill(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	return exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run()
}
