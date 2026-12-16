//go:build !linux && !darwin && !windows

package sentinel

import (
	"errors"
	"net"
)

func readTCPSample(_ *net.TCPConn) (TCPSample, error) {
	return TCPSample{}, errors.New("TCP sampling is unsupported on this platform")
}
