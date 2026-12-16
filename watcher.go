package sentinel

import (
	"errors"
	"net"
	"time"
)

type tcpWatch struct {
	connection *net.TCPConn
	thresholds  TCPThresholds
	previous    *TCPSample
}

// Watcher polls configured probes on the caller's schedule. Probe failures
// are returned as events and do not prevent other probes from running.
type Watcher struct {
	config           WatcherConfig
	tcp              *tcpWatch
	shutdown         *ShutdownSignals
	shutdownReported bool
}

// NewWatcher creates a caller-driven watcher. No goroutine or timer is started.
func NewWatcher(config WatcherConfig) *Watcher { return &Watcher{config: config} }

// WatchTCP monitors a connection. Replacing it resets the retransmission baseline.
func (w *Watcher) WatchTCP(connection *net.TCPConn, thresholds TCPThresholds) error {
	if connection == nil {
		return errors.New("TCP connection is nil")
	}
	if err := validateTCPThresholds(thresholds); err != nil {
		return err
	}
	w.tcp = &tcpWatch{connection: connection, thresholds: thresholds}
	return nil
}

// ClearTCP stops sampling the current connection.
func (w *Watcher) ClearTCP() { w.tcp = nil }

// WatchShutdown attaches the process shutdown latch.
func (w *Watcher) WatchShutdown(signals *ShutdownSignals) { w.shutdown = signals }

// Poll samples configured probes once. A shutdown request is reported once
// and takes precedence over other probes, so callers can begin orderly exit.
func (w *Watcher) Poll() []WatchEvent {
	if signal, ok := w.shutdown.Received(); ok {
		if w.shutdownReported {
			return nil
		}
		w.shutdownReported = true
		return []WatchEvent{{Shutdown: &signal}}
	}
	var events []WatchEvent
	if w.config.Memory != nil {
		if event, err := w.config.Memory.Poll(); err != nil {
			events = append(events, failedEvent(WatchMemory, err))
		} else if event != nil {
			events = append(events, WatchEvent{Memory: event})
		}
	}
	if w.config.Disk != nil {
		sample, err := ReadDiskSpace(w.config.Disk.Directory)
		if err != nil {
			events = append(events, failedEvent(WatchDisk, err))
		} else if event := sample.LowSpace(w.config.Disk.MinimumAvailableBytes); event != nil {
			events = append(events, WatchEvent{Disk: event})
		}
	}
	if w.tcp != nil {
		sample, err := ReadTCPSample(w.tcp.connection)
		if err != nil {
			w.tcp.previous = nil
			events = append(events, failedEvent(WatchTCP, err))
		} else {
			for _, event := range w.tcp.thresholds.Events(w.tcp.previous, sample) {
				value := event
				events = append(events, WatchEvent{TCP: &value})
			}
			w.tcp.previous = &sample
		}
	}
	return events
}

// ObserveSync evaluates a caller-measured sync operation.
func (w *Watcher) ObserveSync(elapsed time.Duration, err error) *WatchEvent {
	if w.config.StorageSync == nil {
		return nil
	}
	event := w.config.StorageSync.ObserveSync(elapsed, err)
	if event == nil {
		return nil
	}
	return &WatchEvent{StorageSync: event}
}

func failedEvent(source WatchSource, err error) WatchEvent {
	return WatchEvent{ProbeFailed: &ProbeFailure{Source: source, Err: err}}
}
