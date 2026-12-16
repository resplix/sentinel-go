package sentinel

import (
	"errors"
	"fmt"
	"net"
	"time"
)

// ReadTCPSample reads OS telemetry for a connected TCP socket. Some metrics
// are unavailable on some platforms; unavailable counters have Valid=false.
func ReadTCPSample(conn *net.TCPConn) (TCPSample, error) {
	if conn == nil {
		return TCPSample{}, errors.New("TCP connection is nil")
	}
	return readTCPSample(conn)
}

// TCPKeepaliveConfig sets positive whole-second keepalive timings.
type TCPKeepaliveConfig struct {
	Idle     time.Duration
	Interval time.Duration
}

// NewTCPKeepaliveConfig validates the cross-platform keepalive timing range.
func NewTCPKeepaliveConfig(idle, interval time.Duration) (TCPKeepaliveConfig, error) {
	valid := func(d time.Duration) bool {
		return d > 0 && d%time.Second == 0 && d/time.Second <= 32767
	}
	if !valid(idle) || !valid(interval) {
		return TCPKeepaliveConfig{}, errors.New("TCP keepalive timings must be 1 to 32767 whole seconds")
	}
	return TCPKeepaliveConfig{Idle: idle, Interval: interval}, nil
}

// Apply enables TCP keepalive and configures its idle and probe intervals.
func (c TCPKeepaliveConfig) Apply(conn *net.TCPConn) error {
	if conn == nil {
		return errors.New("TCP connection is nil")
	}
	validated, err := NewTCPKeepaliveConfig(c.Idle, c.Interval)
	if err != nil {
		return err
	}
	return conn.SetKeepAliveConfig(net.KeepAliveConfig{Enable: true, Idle: validated.Idle, Interval: validated.Interval})
}

func validateTCPThresholds(t TCPThresholds) error {
	for name, value := range map[string]*uint64{
		"unacked packets":       t.UnackedPackets,
		"unacked bytes":         t.UnackedBytes,
		"retransmitted packets": t.RetransmittedPacketsPerSample,
		"retransmitted bytes":   t.RetransmittedBytesPerSample,
	} {
		if value != nil && *value == 0 {
			return fmt.Errorf("%s threshold must be positive", name)
		}
	}
	return nil
}
