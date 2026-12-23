//go:build !windows

package chromium

import (
	"os"
	"os/exec"
)

// givePipe hands the browser its two ends of the pipe, as the files numbered 3 and 4, which is
// where Chromium looks for them.
func givePipe(cmd *exec.Cmd, commands, answers *os.File) error {
	cmd.Args = append(cmd.Args, "--remote-debugging-pipe")
	cmd.ExtraFiles = []*os.File{commands, answers}
	return nil
}
