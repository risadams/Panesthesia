package chromium

import "syscall"

func running(pid int) bool {
	const stillActive = 259
	process, err := syscall.OpenProcess(syscall.PROCESS_QUERY_INFORMATION, false, uint32(pid))
	if err != nil {
		return false
	}
	defer func() { _ = syscall.CloseHandle(process) }()
	var code uint32
	return syscall.GetExitCodeProcess(process, &code) == nil && code == stillActive
}
