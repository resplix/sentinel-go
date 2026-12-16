package sentinel

import "errors"

// ReadDiskSpace samples available bytes on the filesystem containing directory.
func ReadDiskSpace(directory string) (DiskSpaceSample, error) {
	if directory == "" {
		return DiskSpaceSample{}, errors.New("directory must be nonempty")
	}
	return readDiskSpace(directory)
}

// LowSpace reports when available bytes meet or fall below the threshold.
func (s DiskSpaceSample) LowSpace(minimumAvailableBytes uint64) *DiskSpaceEvent {
	if s.AvailableBytes > minimumAvailableBytes {
		return nil
	}
	return &DiskSpaceEvent{AvailableBytes: s.AvailableBytes, MinimumAvailableBytes: minimumAvailableBytes}
}
