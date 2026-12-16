//go:build !linux && !darwin && !windows

package sentinel

import (
	"net"
	"os"
)

func readTCPSample(_ *net.TCPConn) (TCPSample, error) {
	return TCPSample{}, &os.PathError{Op: "sample TCP", Path: "", Err: errorsUnsupported}
}
