//go:build linux

package sentinel

import (
	"errors"
	"os"
	"path/filepath"
)

func readMemorySample() (MemorySample, error) {
	file, err := os.Open("/proc/pressure/memory")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return MemorySample{}, errors.New("Linux memory PSI is unavailable")
		}
		return MemorySample{}, err
	}
	defer file.Close()
	return parsePSI(file)
}

func readCgroupMemorySample(directory string) (MemorySample, error) {
	file, err := os.Open(filepath.Join(directory, "memory.pressure"))
	if err != nil {
		return MemorySample{}, err
	}
	defer file.Close()
	return parsePSI(file)
}
