package chromium

import (
	"os/exec"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// family is the browser and every process it starts: one for each page, and several helpers.
// Windows keeps them together in a job, and ends them all when the last handle to the job closes.
// This process holds the only one, so they can't outlive it, however it ends.
type family struct{ job windows.Handle }

func (f *family) prepare(*exec.Cmd) {}

// adopt takes in a browser that has just started. It has had no time to start anything itself.
func (f *family) adopt(cmd *exec.Cmd) error {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return err
	}
	limits := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	_, err = windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits)))
	if err == nil {
		var process windows.Handle
		process, err = windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(cmd.Process.Pid))
		if err == nil {
			err = windows.AssignProcessToJobObject(job, process)
			_ = windows.CloseHandle(process)
		}
	}
	if err != nil {
		_ = windows.CloseHandle(job)
		return err
	}
	f.job = job
	return nil
}

func (f *family) alive() bool {
	// JOBOBJECT_BASIC_ACCOUNTING_INFORMATION, which the windows package doesn't have.
	var count struct {
		_         [4]int64
		_, _      uint32
		active, _ uint32
	}
	err := windows.QueryInformationJobObject(f.job, windows.JobObjectBasicAccountingInformation,
		uintptr(unsafe.Pointer(&count)), uint32(unsafe.Sizeof(count)), nil)
	return err == nil && count.active > 0
}

func (f *family) kill() { _ = windows.TerminateJobObject(f.job, 1) }

// end waits for the last of the family to go, and ends any that take too long.
func (f *family) end(patience time.Duration) {
	if f.job == 0 {
		return
	}
	waitOrKill(f, patience)
	_ = windows.CloseHandle(f.job)
	f.job = 0
}
