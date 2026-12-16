//go:build linux || darwin

package sentinel

import (
	"os"
	"syscall"
)

func platformShutdownSignals() []os.Signal { return []os.Signal{os.Interrupt, syscall.SIGTERM} }

func classifyShutdownSignal(sig os.Signal) ShutdownSignal {
	if sig == syscall.SIGTERM {
		return ShutdownTerminate
	}
	return ShutdownInterrupt
}
