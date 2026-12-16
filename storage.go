package sentinel

import (
	"errors"
	"time"
)

// StorageProbe observes caller-owned synchronous operations.
type StorageProbe struct{ SlowSyncThreshold time.Duration }

// NewStorageProbe creates an independent sync latency threshold.
func NewStorageProbe(slowSyncThreshold time.Duration) StorageProbe {
	return StorageProbe{SlowSyncThreshold: slowSyncThreshold}
}

// MeasureSync runs sync exactly once and returns its original error and event.
func (p StorageProbe) MeasureSync(syncOperation func() error) SyncObservation {
	if syncOperation == nil {
		return SyncObservation{Err: errors.New("sync operation is nil")}
	}
	start := time.Now()
	err := syncOperation()
	return SyncObservation{Err: err, Event: p.ObserveSync(time.Since(start), err)}
}

// ObserveSync classifies a caller-measured operation. A failed sync takes
// precedence over the latency threshold.
func (p StorageProbe) ObserveSync(elapsed time.Duration, err error) *StorageEvent {
	if err != nil {
		return &StorageEvent{Kind: StorageSyncFailed, Elapsed: elapsed, Err: err}
	}
	if elapsed >= p.SlowSyncThreshold {
		return &StorageEvent{Kind: StorageSlowSync, Elapsed: elapsed, Threshold: p.SlowSyncThreshold}
	}
	return nil
}
