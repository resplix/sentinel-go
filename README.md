# sentinel-go

`sentinel-go` is the Go port of [sentinel-io](https://github.com/resplix/sentinel-io), a small, caller-driven runtime fault-detection library for infrastructure applications. It reports network degradation, memory pressure, low disk space, slow or failed syncs, and process shutdown requests. The consuming application owns polling cadence, logging, metrics, retry policy, and recovery.

## Install

```sh
go get github.com/resplix/sentinel-go
```

The module supports Linux, macOS, and Windows. It uses `golang.org/x/sys` for operating-system interfaces.

## Poll health and handle shutdown

```go
package main

import (
	"log"
	"time"

	"github.com/resplix/sentinel-go"
)

func main() {
	some, full := 10.0, 5.0
	memory, err := sentinel.NewMemoryProbe(&some, &full)
	if err != nil {
		log.Fatal(err)
	}
	watcher := sentinel.NewWatcher(sentinel.WatcherConfig{
		Memory: memory,
		Disk: &sentinel.DiskWatch{
			Directory:             "./data",
			MinimumAvailableBytes: 512 * 1024 * 1024,
		},
		StorageSync: func() *sentinel.StorageProbe {
			probe := sentinel.NewStorageProbe(50 * time.Millisecond)
			return &probe
		}(),
	})
	watcher.WatchShutdown(sentinel.InstallShutdownSignals())

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for range ticker.C {
		for _, event := range watcher.Poll() {
			if event.Shutdown != nil {
				log.Printf("shutdown requested: %s; flush state before exit", event.Shutdown)
				return
			}
			log.Printf("sentinel event: %+v", event)
		}
	}
}
```

`MemoryProbe` uses Linux PSI thresholds when supplied. On macOS and Windows it reports the native pressure state. Linux also supports `ReadCgroupMemorySample` for a chosen cgroup v2 directory. `DiskWatch` samples the filesystem containing the configured directory; use the directory that contains the WAL or output data.

## TCP telemetry and keepalive

```go
sample, err := sentinel.ReadTCPSample(tcpConn)
if err != nil {
	log.Printf("TCP sample unavailable: %v", err)
}

retransmits := uint64(3)
thresholds := sentinel.TCPThresholds{RetransmittedPacketsPerSample: &retransmits}
if err := watcher.WatchTCP(tcpConn, thresholds); err != nil {
	log.Fatal(err)
}

keepalive, err := sentinel.NewTCPKeepaliveConfig(30*time.Second, 5*time.Second)
if err != nil {
	log.Fatal(err)
}
if err := keepalive.Apply(tcpConn); err != nil {
	log.Printf("keepalive configuration unavailable: %v", err)
}
```

| Platform | TCP interface | Available counters |
| --- | --- | --- |
| Linux | `TCP_INFO` | Unacknowledged packets, retransmitted packets, RTT |
| macOS | `TCP_CONNECTION_INFO` | Retransmitted bytes, RTT |
| Windows 10 version 1703 or later | WinSock `SIO_TCP_INFO` | Bytes in flight, retransmitted bytes, RTT |

Counter fields include a `Valid` flag because the OS APIs expose different metrics. Sample the same connection consecutively to calculate retransmission deltas; a reconnect resets the baseline. Passive metrics need traffic and may not reveal an idle disconnect. Keepalive is a separate kernel mechanism that detects dead peers through ordinary socket I/O.

## Observe storage syncs

Sentinel observes a sync without taking ownership of it. The caller retains the original result and decides whether to retry, stop, or continue.

```go
probe := sentinel.NewStorageProbe(50 * time.Millisecond)
observation := probe.MeasureSync(func() error { return walWriter.Sync() })
if observation.Event != nil {
	log.Printf("WAL sync degradation: %+v", observation.Event)
}
if observation.Err != nil {
	// Apply the WAL writer's own durability and recovery policy.
}
```

The same API can time any synchronous operation that returns an error. A failed operation emits one failure event; a successful operation emits a slow-sync event when its duration reaches the configured threshold.

## Probe coverage

| Probe | Linux | macOS | Windows |
| --- | --- | --- | --- |
| TCP counters and RTT | Yes | Yes | Yes, Windows 10 1703+ |
| TCP keepalive configuration | Yes | Yes | Yes, subject to OS/socket support |
| Memory pressure | PSI `some`/`full` averages | Kernel normal/warning/critical level | Low-memory resource notification |
| Filesystem available space | `statfs` | `statfs` | `GetDiskFreeSpaceExW` |
| Shutdown | SIGINT, SIGTERM | SIGINT, SIGTERM | Console Ctrl+C/Ctrl+Break as `os.Interrupt` |
| Storage sync timing | Caller-provided operation | Caller-provided operation | Caller-provided operation |

Unsupported kernel interfaces and socket sampling errors are returned to the caller. Probes do not assume a server environment: they can run inside consumer applications on desktop operating systems too.

## WAL-Go integration

`sentinel-go` is intentionally a separate module so WAL-Go and Go control planes can share the same probes. A WAL owner can measure its own sync and use shutdown events to stop accepting writes, finish or reject in-flight appends, sync confirmed records, and close the writer. Sentinel does not acknowledge WAL data or change WAL recovery rules.

```go
signals := sentinel.InstallShutdownSignals()
watcher := sentinel.NewWatcher(sentinel.WatcherConfig{})
watcher.WatchShutdown(signals)
```

The process decides when to poll and how to sequence WAL shutdown. In particular, do not treat a pressure event as proof that a write failed; use the WAL's returned sync result and durable watermark.

## Development

```sh
gofmt -w *.go
go build ./...
```

See the Rust reference implementation and operating guidance in [`sentinel-io`](https://github.com/resplix/sentinel-io).

## License

Apache-2.0 OR MIT
