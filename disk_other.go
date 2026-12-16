//go:build !linux && !darwin && !windows

package sentinel

import "errors"

func readDiskSpace(string) (DiskSpaceSample, error) {
	return DiskSpaceSample{}, errors.New("disk space sampling unsupported on this platform")
}
