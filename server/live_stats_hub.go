package server

import (
	"context"
	"encoding/json"
	"runtime"
	"strings"
	"sync"
	"time"

	"docklog/dockerutil"
	"docklog/stats"

	"github.com/moby/moby/client"
)

type liveContainerStat struct {
	CPU          float64 `json:"cpu"`
	Memory       int64   `json:"memory"`
	MemoryLimit  int64   `json:"memory_limit"`
	Cores        float64 `json:"cores"`
	NetRx        uint64  `json:"net_rx"`
	NetTx        uint64  `json:"net_tx"`
	NetRxRate    float64 `json:"net_rx_rate"`
	NetTxRate    float64 `json:"net_tx_rate"`
	BlkRead      uint64  `json:"blk_read"`
	BlkWrite     uint64  `json:"blk_write"`
	BlkReadRate  float64 `json:"blk_read_rate"`
	BlkWriteRate float64 `json:"blk_write_rate"`
	Pids         uint64  `json:"pids"`
	PidsLimit    uint64  `json:"pids_limit"`
}

type dockerLiveStatsPayload struct {
	CPUStats struct {
		CPUUsage struct {
			TotalUsage uint64 `json:"total_usage"`
		} `json:"cpu_usage"`
		SystemUsage uint64 `json:"system_cpu_usage"`
		OnlineCPUs  uint32 `json:"online_cpus"`
	} `json:"cpu_stats"`
	PreCPUStats struct {
		CPUUsage struct {
			TotalUsage uint64 `json:"total_usage"`
		} `json:"cpu_usage"`
		SystemUsage uint64 `json:"system_cpu_usage"`
	} `json:"precpu_stats"`
	MemoryStats struct {
		Usage uint64 `json:"usage"`
		Limit uint64 `json:"limit"`
		Stats struct {
			Cache        uint64 `json:"cache"`
			InactiveFile uint64 `json:"inactive_file"`
		} `json:"stats"`
	} `json:"memory_stats"`
	Networks map[string]struct {
		RxBytes uint64 `json:"rx_bytes"`
		TxBytes uint64 `json:"tx_bytes"`
	} `json:"networks"`
	PidsStats struct {
		Current uint64 `json:"current"`
		Limit   uint64 `json:"limit"`
	} `json:"pids_stats"`
	BlkioStats struct {
		IoServiceBytesRecursive []struct {
			Op    string `json:"op"`
			Value uint64 `json:"value"`
		} `json:"io_service_bytes_recursive"`
	} `json:"blkio_stats"`
}

type containerStatsStream struct {
	mu     sync.Mutex
	subs   map[chan liveContainerStat]struct{}
	last   *liveContainerStat
	lastAt time.Time
	cancel context.CancelFunc
	done   chan struct{}
}

type liveStatsHub struct {
	mu      sync.Mutex
	streams map[string]*containerStatsStream
}

var containerLiveStatsHub = &liveStatsHub{
	streams: make(map[string]*containerStatsStream),
}

// subscribe attaches a WebSocket consumer to a single shared ContainerStats stream for longID.
// The underlying Docker stream only runs while at least one subscriber is active.
func (h *liveStatsHub) subscribe(cli *client.Client, longID string, defaultMemLimit int64, defaultCores float64) (<-chan liveContainerStat, <-chan struct{}, *liveContainerStat, func()) {
	ch := make(chan liveContainerStat, 2)

	h.mu.Lock()
	stream := h.streams[longID]
	if stream == nil {
		ctx, cancel := context.WithCancel(context.Background())
		stream = &containerStatsStream{
			subs:   make(map[chan liveContainerStat]struct{}),
			cancel: cancel,
			done:   make(chan struct{}),
		}
		h.streams[longID] = stream
		go stream.run(ctx, cli, longID, defaultMemLimit, defaultCores, func() {
			h.removeStream(longID, stream)
		})
	}

	stream.mu.Lock()
	stream.subs[ch] = struct{}{}
	var initial *liveContainerStat
	if stream.last != nil {
		copyVal := *stream.last
		initial = &copyVal
	}
	doneCh := stream.done
	stream.mu.Unlock()
	h.mu.Unlock()

	unsubscribe := func() {
		h.mu.Lock()
		stream.mu.Lock()
		delete(stream.subs, ch)
		empty := len(stream.subs) == 0
		stream.mu.Unlock()
		if empty {
			stream.cancel()
			if h.streams[longID] == stream {
				delete(h.streams, longID)
			}
		}
		h.mu.Unlock()
	}

	return ch, doneCh, initial, unsubscribe
}

func (h *liveStatsHub) removeStream(longID string, target *containerStatsStream) {
	h.mu.Lock()
	if h.streams[longID] == target {
		delete(h.streams, longID)
	}
	h.mu.Unlock()
}

// latestFresh returns the most recent live stat for longID if an active WebSocket stream
// sampled it within maxAge, allowing background collection to reuse it with zero extra Docker calls.
func (h *liveStatsHub) latestFresh(longID string, maxAge time.Duration) (float64, int64, bool) {
	h.mu.Lock()
	stream := h.streams[longID]
	h.mu.Unlock()
	if stream == nil {
		return 0, 0, false
	}
	stream.mu.Lock()
	defer stream.mu.Unlock()
	if stream.last == nil || time.Since(stream.lastAt) > maxAge {
		return 0, 0, false
	}
	return stream.last.CPU, stream.last.Memory, true
}

func (h *liveStatsHub) latestIO(longID string, maxAge time.Duration) (stats.ContainerIO, bool) {
	last, ok := h.latestFullFresh(longID, maxAge)
	if !ok {
		return stats.ContainerIO{}, false
	}
	return stats.ContainerIO{NetRx: last.NetRx, NetTx: last.NetTx, BlkRead: last.BlkRead, BlkWrite: last.BlkWrite}, true
}

func (h *liveStatsHub) latestFullFresh(longID string, maxAge time.Duration) (liveContainerStat, bool) {
	h.mu.Lock()
	stream := h.streams[longID]
	h.mu.Unlock()
	if stream == nil {
		return liveContainerStat{}, false
	}
	stream.mu.Lock()
	defer stream.mu.Unlock()
	if stream.last == nil || time.Since(stream.lastAt) > maxAge {
		return liveContainerStat{}, false
	}
	return *stream.last, true
}

func (s *containerStatsStream) broadcast(stat liveContainerStat) {
	s.mu.Lock()
	copyVal := stat
	s.last = &copyVal
	s.lastAt = time.Now()
	for ch := range s.subs {
		// Replace any buffered stale frame with the freshest sample without blocking.
		select {
		case ch <- stat:
		default:
			select {
			case <-ch:
			default:
			}
			select {
			case ch <- stat:
			default:
			}
		}
	}
	s.mu.Unlock()
}

func (s *containerStatsStream) run(ctx context.Context, cli *client.Client, longID string, defaultMemLimit int64, defaultCores float64, onExit func()) {
	defer close(s.done)
	defer onExit()

	if cli == nil {
		return
	}

	resp, err := cli.ContainerStats(ctx, longID, client.ContainerStatsOptions{Stream: true})
	if err != nil {
		return
	}
	defer resp.Body.Close()

	dec := json.NewDecoder(resp.Body)
	var prevTotal uint64
	var prevSystem uint64
	hasPrev := false

	var prevNetRx, prevNetTx uint64
	var prevBlkRead, prevBlkWrite uint64
	var prevSampleAt time.Time

	for {
		if ctx.Err() != nil {
			return
		}

		var v dockerLiveStatsPayload
		if err := dec.Decode(&v); err != nil {
			return
		}

		// Initialize baseline from Docker's PreCPUStats on the first frame if present.
		if !hasPrev {
			prevTotal = v.PreCPUStats.CPUUsage.TotalUsage
			prevSystem = v.PreCPUStats.SystemUsage
			hasPrev = true
		}

		cpuDelta := float64(v.CPUStats.CPUUsage.TotalUsage) - float64(prevTotal)
		systemDelta := float64(v.CPUStats.SystemUsage) - float64(prevSystem)
		prevTotal = v.CPUStats.CPUUsage.TotalUsage
		prevSystem = v.CPUStats.SystemUsage

		onlineCPUs := float64(v.CPUStats.OnlineCPUs)
		if onlineCPUs <= 0 {
			onlineCPUs = float64(runtime.NumCPU())
		}

		cpuPercent := 0.0
		if systemDelta > 0 && cpuDelta > 0 {
			cpuPercent = (cpuDelta / systemDelta) * onlineCPUs * 100.0
		}

		memUsed := int64(dockerutil.MemoryUsed(v.MemoryStats.Usage, v.MemoryStats.Stats.Cache, v.MemoryStats.Stats.InactiveFile))

		memLimit := defaultMemLimit
		if v.MemoryStats.Limit > 0 && (memLimit <= 0 || int64(v.MemoryStats.Limit) < memLimit) {
			memLimit = int64(v.MemoryStats.Limit)
		}

		cores := defaultCores
		if cores <= 0 {
			cores = onlineCPUs
		}

		var netRx, netTx uint64
		for _, nic := range v.Networks {
			netRx += nic.RxBytes
			netTx += nic.TxBytes
		}

		var blkRead, blkWrite uint64
		for _, entry := range v.BlkioStats.IoServiceBytesRecursive {
			switch strings.ToLower(entry.Op) {
			case "read":
				blkRead += entry.Value
			case "write":
				blkWrite += entry.Value
			}
		}

		now := time.Now()
		var netRxRate, netTxRate, blkReadRate, blkWriteRate float64
		if !prevSampleAt.IsZero() {
			elapsed := now.Sub(prevSampleAt).Seconds()
			if elapsed > 0.05 {
				if netRx >= prevNetRx {
					netRxRate = float64(netRx-prevNetRx) / elapsed
				}
				if netTx >= prevNetTx {
					netTxRate = float64(netTx-prevNetTx) / elapsed
				}
				if blkRead >= prevBlkRead {
					blkReadRate = float64(blkRead-prevBlkRead) / elapsed
				}
				if blkWrite >= prevBlkWrite {
					blkWriteRate = float64(blkWrite-prevBlkWrite) / elapsed
				}
			}
		}
		prevNetRx, prevNetTx = netRx, netTx
		prevBlkRead, prevBlkWrite = blkRead, blkWrite
		prevSampleAt = now

		s.broadcast(liveContainerStat{
			CPU:          cpuPercent,
			Memory:       memUsed,
			MemoryLimit:  memLimit,
			Cores:        cores,
			NetRx:        netRx,
			NetTx:        netTx,
			NetRxRate:    netRxRate,
			NetTxRate:    netTxRate,
			BlkRead:      blkRead,
			BlkWrite:     blkWrite,
			BlkReadRate:  blkReadRate,
			BlkWriteRate: blkWriteRate,
			Pids:         v.PidsStats.Current,
			PidsLimit:    v.PidsStats.Limit,
		})
	}
}

