//go:build linux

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
		var info *unix.TCPInfo
		info, controlErr = unix.GetsockoptTCPInfo(int(fd), unix.IPPROTO_TCP, unix.TCP_INFO)
		if controlErr != nil {
			return
		}
		sample.UnackedPackets = counter(uint64(info.Unacked))
		sample.RetransmittedPackets = counter(uint64(info.Total_retrans))
		if info.Rtt != 0 {
			sample.SmoothedRTT = time.Duration(info.Rtt) * time.Microsecond
			sample.HasSmoothedRTT = true
		}
	})
	if err != nil {
		return TCPSample{}, err
	}
	return sample, controlErr
}
