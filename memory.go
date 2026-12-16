package sentinel

import (
	"errors"
	"math"
)

// MemoryTrigger describes why a sample crossed a threshold.
//
// (Kept as a distinct type from the exported constants in types.go for readable
// event consumers.)

// MemoryProbe classifies Linux PSI thresholds and native macOS/Windows pressure.
type MemoryProbe struct {
	someThreshold *float64
	fullThreshold *float64
}

// NewMemoryProbe validates optional Linux PSI thresholds in the range [0,100].
// macOS and Windows use the OS-reported pressure state.
func NewMemoryProbe(someAvg10Percent, fullAvg10Percent *float64) (*MemoryProbe, error) {
	for _, threshold := range []*float64{someAvg10Percent, fullAvg10Percent} {
		if threshold != nil && (math.IsNaN(*threshold) || math.IsInf(*threshold, 0) || *threshold < 0 || *threshold > 100) {
			return nil, errors.New("PSI thresholds must be finite percentages between 0 and 100")
		}
	}
	probe := &MemoryProbe{}
	if someAvg10Percent != nil {
		value := *someAvg10Percent
		probe.someThreshold = &value
	}
	if fullAvg10Percent != nil {
		value := *fullAvg10Percent
		probe.fullThreshold = &value
	}
	return probe, nil
}

// Poll reads and classifies a system-wide memory pressure sample.
func (p *MemoryProbe) Poll() (*MemoryEvent, error) {
	sample, err := ReadMemorySample()
	if err != nil {
		return nil, err
	}
	return p.Observe(sample), nil
}

// Observe classifies a supplied sample. Linux full stalls take precedence.
func (p *MemoryProbe) Observe(sample MemorySample) *MemoryEvent {
	if p == nil {
		return nil
	}
	event := &MemoryEvent{Sample: sample}
	switch sample.Platform {
	case MemoryLinuxPSI:
		if p.fullThreshold != nil && sample.FullAvg10Percent >= *p.fullThreshold {
			event.Trigger, event.ThresholdPercent = MemoryFullThreshold, *p.fullThreshold
			return event
		}
		if p.someThreshold != nil && sample.SomeAvg10Percent >= *p.someThreshold {
			event.Trigger, event.ThresholdPercent = MemorySomeThreshold, *p.someThreshold
			return event
		}
	case MemoryMacOS:
		switch sample.MacOSLevel {
		case MemoryWarning:
			event.Trigger = MemoryOSWarning
			return event
		case MemoryCritical:
			event.Trigger = MemoryOSCritical
			return event
		}
	case MemoryWindows:
		if sample.WindowsLowMemory {
			event.Trigger = MemoryOSLow
			return event
		}
	}
	return nil
}

// ReadMemorySample samples system-wide pressure using Linux PSI, the macOS
// kernel pressure level, or the Windows low-memory resource notification.
func ReadMemorySample() (MemorySample, error) { return readMemorySample() }

// ReadCgroupMemorySample reads a cgroup v2 memory.pressure file on Linux.
func ReadCgroupMemorySample(directory string) (MemorySample, error) {
	return readCgroupMemorySample(directory)
}
