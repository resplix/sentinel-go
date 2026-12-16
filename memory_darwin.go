//go:build darwin

package sentinel

import "golang.org/x/sys/unix"

func readMemorySample() (MemorySample, error) {
	level, err := unix.SysctlUint32("kern.memorystatus_vm_pressure_level")
	if err != nil {
		return MemorySample{}, err
	}
	var pressure MacOSMemoryPressure
	switch level {
	case 1:
		pressure = MemoryNormal
	case 2:
		pressure = MemoryWarning
	case 4:
		pressure = MemoryCritical
	default:
		return MemorySample{}, unix.EINVAL
	}
	return MemorySample{Platform: MemoryMacOS, MacOSLevel: pressure}, nil
}

func readCgroupMemorySample(string) (MemorySample, error) {
	return MemorySample{}, unix.EOPNOTSUPP
}
