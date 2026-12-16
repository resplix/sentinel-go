//go:build darwin

package sentinel

import (
	"net"
	"time"

	"golang.org/x/sys/unix"
)

func readTCPSample(conn *net.TCPConn) (sample TCPSample, err error) {
	raw, err := conn.SyscallConn()
	if err != nil {
		return sample, err
	}
	var controlErr error
	err = raw.Control(func(fd uintptr) {
		var info *unix.TCPConnectionInfo
		info, controlErr = unix.GetsockoptTCPConnectionInfo(int(fd), unix.IPPROTO_TCP, unix.TCP_CONNECTION_INFO)
		if controlErr != nil {
			return
		}
		sample.RetransmittedBytes = counter(info.Txretransmitbytes)
		if info.Srtt != 0 {
			sample.SmoothedRTT = time.Duration(info.Srtt) * time.Millisecond
			sample.HasSmoothedRTT = true
		}
	})
	if err != nil {
		return TCPSample{}, err
	}
	return sample, controlErr
}
