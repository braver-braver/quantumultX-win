package main

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Join before spawning anything so there is no interval in which a child
// could outlive a crashing parent. Only this process owns the job handle.
func protectSession() error {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return fmt.Errorf("create job: %w", err)
	}
	var limits windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	_, err = windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits)))
	if err != nil {
		windows.CloseHandle(job)
		return fmt.Errorf("configure job: %w", err)
	}
	if err := windows.AssignProcessToJobObject(job, windows.CurrentProcess()); err != nil {
		windows.CloseHandle(job)
		return fmt.Errorf("join job: %w", err)
	}
	// Closing it here would also kill the launcher. Windows closes it at exit.
	return nil
}
