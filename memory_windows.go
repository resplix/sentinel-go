//go:build windows

package sentinel

import (
	"syscall"
	"unsafe"
)

var (
	kernel32Memory                   = syscall.NewLazyDLL("kernel32.dll")
	createMemoryResourceNotification = kernel32Memory.NewProc("CreateMemoryResourceNotification")
	queryMemoryResourceNotification  = kernel32Memory.NewProc("QueryMemoryResourceNotification")
)

func readMemorySample() (MemorySample, error) {
	// LowMemoryResourceNotification is zero in the Windows SDK.
	handle, _, callErr := createMemoryResourceNotification.Call(0)
	if handle == 0 {
		return MemorySample{}, callErr
	}
	defer syscall.CloseHandle(syscall.Handle(handle))
	var lowMemory int32
	result, _, callErr := queryMemoryResourceNotification.Call(handle, uintptr(unsafe.Pointer(&lowMemory)))
	if result == 0 {
		return MemorySample{}, callErr
	}
	return MemorySample{Platform: MemoryWindows, WindowsLowMemory: lowMemory != 0}, nil
}

func readCgroupMemorySample(string) (MemorySample, error) {
	return MemorySample{}, syscall.EOPNOTSUPP
}
