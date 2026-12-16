package sentinel

import (
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
)

// ShutdownSignals installs one process-wide, first-signal latch. Call it once
// during application startup. The latch remains set for the process lifetime.
type ShutdownSignals struct {
	received atomic.Uint32
}

var (
	shutdownOnce  sync.Once
	shutdownState *ShutdownSignals
)

// InstallShutdownSignals starts observing platform shutdown signals.
func InstallShutdownSignals() *ShutdownSignals {
	shutdownOnce.Do(func() {
		shutdownState = &ShutdownSignals{}
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, platformShutdownSignals()...)
		go func() {
			for sig := range ch {
				code := uint32(ShutdownInterrupt)
				if sig.String() == "terminated" {
					code = uint32(ShutdownTerminate)
				}
				shutdownState.received.CompareAndSwap(0, code)
			}
		}()
	})
	return shutdownState
}

// Received returns the first shutdown request without clearing the latch.
func (s *ShutdownSignals) Received() (ShutdownSignal, bool) {
	if s == nil {
		return 0, false
	}
	switch ShutdownSignal(s.received.Load()) {
	case ShutdownInterrupt:
		return ShutdownInterrupt, true
	case ShutdownTerminate:
		return ShutdownTerminate, true
	default:
		return 0, false
	}
}
