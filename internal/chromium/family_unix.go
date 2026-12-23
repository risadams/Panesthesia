//go:build !windows

package chromium

import (
	"os/exec"
	"syscall"
	"time"
)

// family is the browser and every process it starts: one for each page, and several helpers.
// They share a process group, which is named after the browser's own process.
type family struct{ group int }

func (f *family) prepare(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

func (f *family) adopt(cmd *exec.Cmd) error {
	f.group = cmd.Process.Pid
	return nil
}

func (f *family) alive() bool { return syscall.Kill(-f.group, 0) == nil }

func (f *family) kill() { _ = syscall.Kill(-f.group, syscall.SIGKILL) }

// end waits for the last of the family to go, and ends any that take too long.
func (f *family) end(patience time.Duration) {
	if f.group != 0 {
		waitOrKill(f, patience)
	}
}
