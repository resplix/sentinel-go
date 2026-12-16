//go:build !linux && !darwin && !windows

package sentinel

import "errors"

func readMemorySample() (MemorySample, error) {
	return MemorySample{}, errors.New("memory sampling unsupported on this platform")
}
func readCgroupMemorySample(string) (MemorySample, error) {
	return MemorySample{}, errors.New("cgroup memory sampling requires Linux")
}
