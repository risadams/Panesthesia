package chromium

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

// givePipe hands the browser its two ends of the pipe. Windows has no numbered files to give a
// child, so the handles themselves are inherited and named on the command line.
func givePipe(cmd *exec.Cmd, commands, answers *os.File) error {
	handles := []syscall.Handle{syscall.Handle(commands.Fd()), syscall.Handle(answers.Fd())}
	for _, handle := range handles {
		if err := syscall.SetHandleInformation(handle, syscall.HANDLE_FLAG_INHERIT, syscall.HANDLE_FLAG_INHERIT); err != nil {
			return fmt.Errorf("sharing the pipe with the browser: %w", err)
		}
	}
	cmd.Args = append(cmd.Args, "--remote-debugging-pipe",
		fmt.Sprintf("--remote-debugging-io-pipes=%d,%d", handles[0], handles[1]))
	// Only the handles listed here are inherited, whatever else this process has open.
	cmd.SysProcAttr = &syscall.SysProcAttr{AdditionalInheritedHandles: handles}
	return nil
}
