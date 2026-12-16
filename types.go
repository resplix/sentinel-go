// Package sentinel provides caller-driven system health probes for infrastructure
// applications. It reports observations; applications decide how to recover.
package sentinel

import "time"

// OptionalUint64 represents a counter that may not be exposed by the platform.
type OptionalUint64 struct {
	Value uint64
	Valid bool
}

func counter(value uint64) OptionalUint64 { return OptionalUint64{Value: value, Valid: true} }

// TCPSample contains telemetry from one established TCP connection. Counter
// availability differs by operating system.
type TCPSample struct {
	UnackedPackets       OptionalUint64
	UnackedBytes         OptionalUint64
	RetransmittedPackets OptionalUint64
	RetransmittedBytes   OptionalUint64
	SmoothedRTT          time.Duration
	HasSmoothedRTT       bool
}

// TCPMetric identifies the unit reported by a TCP event.
type TCPMetric uint8

const (
	TCPUnackedPackets TCPMetric = iota + 1
	TCPUnackedBytes
	TCPRetransmittedPackets
	TCPRetransmittedBytes
)

func (m TCPMetric) String() string {
	switch m {
	case TCPUnackedPackets:
		return "unacked_packets"
	case TCPUnackedBytes:
		return "unacked_bytes"
	case TCPRetransmittedPackets:
		return "retransmitted_packets"
	case TCPRetransmittedBytes:
		return "retransmitted_bytes"
	default:
		return "unknown"
	}
}

// TCPEvent reports a configured counter threshold that was met.
type TCPEvent struct {
	Metric    TCPMetric
	Count     uint64
	Threshold uint64
}

// TCPThresholds configures TCP events. A nil threshold disables that metric;
// configured thresholds must be positive. Retransmission thresholds are per sample.
type TCPThresholds struct {
	UnackedPackets                *uint64
	UnackedBytes                  *uint64
	RetransmittedPacketsPerSample *uint64
	RetransmittedBytesPerSample   *uint64
}

// Events evaluates a sample. Pass nil for previous on the first sample or after
// reconnecting so cumulative retransmission counters establish a new baseline.
func (t TCPThresholds) Events(previous *TCPSample, current TCPSample) []TCPEvent {
	var old TCPSample
	if previous != nil {
		old = *previous
	}
	var events []TCPEvent
	appendEvent := func(metric TCPMetric, sample OptionalUint64, prior OptionalUint64, threshold *uint64, delta bool) {
		if threshold == nil || *threshold == 0 || !sample.Valid {
			return
		}
		value := sample.Value
		if delta {
			if !prior.Valid || sample.Value < prior.Value {
				return
			}
			value -= prior.Value
		}
		if value >= *threshold {
			events = append(events, TCPEvent{Metric: metric, Count: value, Threshold: *threshold})
		}
	}
	appendEvent(TCPUnackedPackets, current.UnackedPackets, old.UnackedPackets, t.UnackedPackets, false)
	appendEvent(TCPUnackedBytes, current.UnackedBytes, old.UnackedBytes, t.UnackedBytes, false)
	appendEvent(TCPRetransmittedPackets, current.RetransmittedPackets, old.RetransmittedPackets, t.RetransmittedPacketsPerSample, true)
	appendEvent(TCPRetransmittedBytes, current.RetransmittedBytes, old.RetransmittedBytes, t.RetransmittedBytesPerSample, true)
	return events
}

// MacOSMemoryPressure is the kernel's current pressure level.
type MacOSMemoryPressure uint8

const (
	MemoryNormal MacOSMemoryPressure = iota
	MemoryWarning
	MemoryCritical
)

func (p MacOSMemoryPressure) String() string {
	switch p {
	case MemoryNormal:
		return "normal"
	case MemoryWarning:
		return "warning"
	case MemoryCritical:
		return "critical"
	default:
		return "unknown"
	}
}

// MemoryPlatform identifies the source and units in a MemorySample.
type MemoryPlatform uint8

const (
	MemoryLinuxPSI MemoryPlatform = iota + 1
	MemoryMacOS
	MemoryWindows
)

// MemorySample is one point-in-time operating-system memory pressure sample.
type MemorySample struct {
	Platform         MemoryPlatform
	SomeAvg10Percent float64
	FullAvg10Percent float64
	MacOSLevel       MacOSMemoryPressure
	WindowsLowMemory bool
}

// MemoryTrigger describes why a sample crossed a configured threshold.
type MemoryTrigger uint8

const (
	MemorySomeThreshold MemoryTrigger = iota + 1
	MemoryFullThreshold
	MemoryOSWarning
	MemoryOSCritical
	MemoryOSLow
)

// MemoryEvent is a pressure sample classified by a MemoryProbe.
type MemoryEvent struct {
	Sample           MemorySample
	Trigger          MemoryTrigger
	ThresholdPercent float64
}

// DiskSpaceSample reports bytes available to the current user on a filesystem.
type DiskSpaceSample struct{ AvailableBytes uint64 }

// DiskSpaceEvent indicates available bytes met or fell below a configured minimum.
type DiskSpaceEvent struct {
	AvailableBytes        uint64
	MinimumAvailableBytes uint64
}

// StorageEventKind classifies one caller-owned sync operation.
type StorageEventKind uint8

const (
	StorageSlowSync StorageEventKind = iota + 1
	StorageSyncFailed
)

// StorageEvent describes a failed sync or a successful sync at/above threshold.
type StorageEvent struct {
	Kind      StorageEventKind
	Elapsed   time.Duration
	Threshold time.Duration
	Err       error
}

// SyncObservation preserves the operation error and any event observed alongside it.
type SyncObservation struct {
	Err   error
	Event *StorageEvent
}

// ShutdownSignal identifies the first process shutdown request observed.
type ShutdownSignal uint8

const (
	ShutdownInterrupt ShutdownSignal = iota + 1
	ShutdownTerminate
)

func (s ShutdownSignal) String() string {
	switch s {
	case ShutdownInterrupt:
		return "interrupt"
	case ShutdownTerminate:
		return "terminate"
	default:
		return "unknown"
	}
}

// DiskWatch configures a filesystem space watch.
type DiskWatch struct {
	Directory             string
	MinimumAvailableBytes uint64
}

// WatcherConfig enables optional probes for Watcher.
type WatcherConfig struct {
	Memory      *MemoryProbe
	Disk        *DiskWatch
	StorageSync *StorageProbe
}

// WatchSource identifies the probe that failed to sample.
type WatchSource uint8

const (
	WatchMemory WatchSource = iota + 1
	WatchDisk
	WatchTCP
)

// ProbeFailure preserves a sampling error without suppressing other probes.
type ProbeFailure struct {
	Source WatchSource
	Err    error
}

// WatchEvent carries one degradation, shutdown request, or probe failure.
type WatchEvent struct {
	Memory      *MemoryEvent
	Disk        *DiskSpaceEvent
	TCP         *TCPEvent
	StorageSync *StorageEvent
	Shutdown    *ShutdownSignal
	ProbeFailed *ProbeFailure
}
