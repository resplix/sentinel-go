//go:build !linux && !darwin && !windows

package sentinel

import "os"

func platformShutdownSignals() []os.Signal { return []os.Signal{os.Interrupt} }
