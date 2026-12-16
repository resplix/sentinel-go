//go:build windows

package sentinel

import (
	"net"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// SIO_TCP_INFO is _WSAIORW(IOC_VENDOR, 39), the WSAIoctl code for TCP_INFO_v0.
const sioTCPInfo = 0xD8000027

type tcpInfoV0 struct {
	State             uint32
	MSS               uint32
	ConnectionTimeMS  uint64
	TimestampsEnabled uint8
	_                 [3]byte
	RTTUS             uint32
	MinRTTUS          uint32
	BytesInFlight     uint32
	Cwnd              uint32
	SndWnd            uint32
	RcvWnd            uint32
	RcvBuf            uint32
	BytesOut          uint64
	BytesIn           uint64
	BytesReordered    uint32
	BytesRetrans      uint32
	FastRetrans       uint32
	DupAcksIn         uint32
	TimeoutEpisodes   uint32
	SynRetrans        uint8
	_                 [3]byte
}

func readTCPSample(conn *net.TCPConn) (sample TCPSample, err error) {
	raw, err := conn.SyscallConn()
	if err != nil {
		return sample, err
	}
	var controlErr error
	err = raw.Control(func(fd uintptr) {
		version := uint32(0)
		var info tcpInfoV0
		var returned uint32
		controlErr = windows.WSAIoctl(windows.Handle(fd), sioTCPInfo,
			(*byte)(unsafe.Pointer(&version)), uint32(unsafe.Sizeof(version)),
			(*byte)(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info)), &returned, nil, 0)
		if controlErr != nil {
			return
		}
		if returned < uint32(unsafe.Offsetof(info.BytesRetrans)+unsafe.Sizeof(info.BytesRetrans)) {
			controlErr = windows.ERROR_INVALID_DATA
			return
		}
		sample.UnackedBytes = counter(uint64(info.BytesInFlight))
		sample.RetransmittedBytes = counter(uint64(info.BytesRetrans))
		if info.RTTUS != 0 {
			sample.SmoothedRTT = time.Duration(info.RTTUS) * time.Microsecond
			sample.HasSmoothedRTT = true
		}
	})
	if err != nil {
		return TCPSample{}, err
	}
	return sample, controlErr
}
