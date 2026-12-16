//go:build windows

package sentinel

import (
	"golang.org/x/sys/windows"
)

func readDiskSpace(directory string) (DiskSpaceSample, error) {
	path, err := windows.UTF16PtrFromString(directory)
	if err != nil {
		return DiskSpaceSample{}, err
	}
	var available uint64
	if err := windows.GetDiskFreeSpaceEx(path, &available, nil, nil); err != nil {
		return DiskSpaceSample{}, err
	}
	return DiskSpaceSample{AvailableBytes: available}, nil
}
