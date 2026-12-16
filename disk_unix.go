//go:build linux || darwin

package sentinel

import "golang.org/x/sys/unix"

func readDiskSpace(directory string) (DiskSpaceSample, error) {
	var stat unix.Statfs_t
	if err := unix.Statfs(directory, &stat); err != nil {
		return DiskSpaceSample{}, err
	}
	blockSize := stat.Bsize
	if stat.Frsize > 0 {
		blockSize = stat.Frsize
	}
	if blockSize <= 0 {
		return DiskSpaceSample{}, unix.EINVAL
	}
	return DiskSpaceSample{AvailableBytes: uint64(stat.Bavail) * uint64(blockSize)}, nil
}
