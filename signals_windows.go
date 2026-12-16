//go:build windows

package sentinel

import "os"

// Go delivers console Ctrl+C and Ctrl+Break as os.Interrupt on Windows.
func platformShutdownSignals() []os.Signal { return []os.Signal{os.Interrupt} }

func classifyShutdownSignal(os.Signal) ShutdownSignal { return ShutdownInterrupt }
