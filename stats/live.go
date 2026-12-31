package stats

import (
	"sync"
	"time"
)

// maxAlertSampleAge covers the 60s collection interval plus one missed round.
const maxAlertSampleAge = 150 * time.Second

// ContainerIO holds a container's network and disk totals.
type ContainerIO struct {
	NetRx, NetTx, BlkRead, BlkWrite uint64
}

var (
	liveIOMu       sync.RWMutex
	liveIOProvider func(id string) (ContainerIO, bool)
)

// SetLiveContainerIOProvider supplies network and disk totals from an open
// stats stream, so that containers being watched need no extra Docker call.
func SetLiveContainerIOProvider(fn func(id string) (ContainerIO, bool)) {
	liveIOMu.Lock()
	liveIOProvider = fn
	liveIOMu.Unlock()
}

func getLiveContainerIO(id string) (ContainerIO, bool) {
	liveIOMu.RLock()
	fn := liveIOProvider
	liveIOMu.RUnlock()
	if fn == nil {
		return ContainerIO{}, false
	}
	return fn(id)
}

// RecentContainerSample returns the newest in-memory reading for a container,
// or false when there is none recent enough to act on.
func RecentContainerSample(id string, now time.Time) (cpu float64, memory int64, ok bool) {
	point, found := Registry.GetContainerLast(id)
	if !found || now.Sub(point.Timestamp) > maxAlertSampleAge {
		return 0, 0, false
	}
	return point.CPU, point.Memory, true
}

// HostMemoryTotal returns the memory of the host in bytes, or 0 if unknown.
func HostMemoryTotal() uint64 {
	total, _ := systemMemory()
	return total
}
