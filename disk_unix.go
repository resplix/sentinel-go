//go:build linux || darwin

package sentinel

import (
	"errors"
	"math/bits"

	"golang.org/x/sys/unix"
)

func readDiskSpace(directory string) (DiskSpaceSample, error) {
	var stat unix.Statfs_t
	if err := unix.Statfs(directory, &stat); err != nil {
		return DiskSpaceSample{}, err
	}
	blockSize := stat.Bsize
	if blockSize <= 0 {
		return DiskSpaceSample{}, unix.EINVAL
	}
	hi, available := bits.Mul64(uint64(stat.Bavail), uint64(blockSize))
	if hi != 0 {
		return DiskSpaceSample{}, errors.New("available filesystem space exceeds uint64")
	}
	return DiskSpaceSample{AvailableBytes: available}, nil
}
