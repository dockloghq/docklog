package stats

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"runtime"
	"runtime/debug"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"docklog/db"
	"docklog/containers"
	"docklog/dockerutil"

	"github.com/moby/moby/client"
	"github.com/shirou/gopsutil/v3/disk"
)

var (
	latestSystemStats   map[string]interface{}
	lastSysStatsAt      time.Time
	sysStatsMu          sync.RWMutex
	sysStatsRefreshMu   sync.Mutex
	sysStatsSubscribers atomic.Int32
	sysStatsSeq         atomic.Uint64
	sysStatsWakeCh      = make(chan struct{}, 1)
	cachedLogicalCPUs   int
	cachedDiskPercent   float64
	lastDiskCheck       time.Time
	cpuSmoothed         float64
	prevStats           = make(map[string]struct {
		TotalUsage  uint64
		SystemUsage uint64
	})
	prevStatsMu        sync.Mutex
	collectMu          sync.Mutex
	liveProviderMu     sync.RWMutex
	liveStatProviderFn func(id string) (cpu float64, mem int64, ok bool)

	// On-demand fleet stats broadcaster for active UI views (/ws/containers-stats)
	fleetStatsMu          sync.RWMutex
	liveFleetStats        = make(map[string]FleetContainerStat)
	fleetStatsSubscribers atomic.Int32
	fleetStatsSeq         atomic.Uint64
	fleetStatsRunning     atomic.Int32 // containers in the last reading
	fleetStatsWakeCh      = make(chan struct{}, 1)
	fleetPrevStatsMu      sync.Mutex
	fleetPrevStats        = make(map[string]struct {
		TotalUsage  uint64
		SystemUsage uint64
	})

	// Periodic hourly aggregation buffer for durable history
	hourlySystemAgg = struct {
		sync.Mutex
		data usageAgg
	}{}

	hourlyContainerAgg = struct {
		sync.Mutex
		data map[string]*usageAgg
	}{
		data: make(map[string]*usageAgg),
	}
)

// usageAgg sums samples until the next write to the database.
type usageAgg struct {
	count  int
	cpuSum float64
	memSum uint64
	cpuMax float64
	memMax uint64
}

func (a *usageAgg) add(cpu float64, mem uint64) {
	a.count++
	a.cpuSum += cpu
	a.memSum += mem
	a.cpuMax = max(a.cpuMax, cpu)
	a.memMax = max(a.memMax, mem)
}

func (a *usageAgg) average() (cpu float64, mem uint64) {
	return a.cpuSum / float64(a.count), a.memSum / uint64(a.count)
}

// envDays reads a number of days from the environment, or uses fallback.
func envDays(name string, fallback int) int {
	if days, err := strconv.Atoi(os.Getenv(name)); err == nil && days > 0 {
		return days
	}
	return fallback
}

// RegisterSystemStatsSubscriber wakes the on-demand system stats sampler while at least one client is watching.
func RegisterSystemStatsSubscriber() {
	if sysStatsSubscribers.Add(1) == 1 {
		select {
		case sysStatsWakeCh <- struct{}{}:
		default:
		}
	}
}

// UnregisterSystemStatsSubscriber decrements the active system stats subscriber count.
func UnregisterSystemStatsSubscriber() {
	sysStatsSubscribers.Add(-1)
}

// FleetContainerStat holds a lightweight live resource reading for a running container.
type FleetContainerStat struct {
	CPU       float64   `json:"cpu"`
	Memory    int64     `json:"memory"`
	NetRx     uint64    `json:"net_rx"`
	NetTx     uint64    `json:"net_tx"`
	BlkRead   uint64    `json:"blk_read"`
	BlkWrite  uint64    `json:"blk_write"`
	UpdatedAt time.Time `json:"-"`
}

// RegisterFleetStatsSubscriber wakes the on-demand container fleet stats sampler while at least one client is watching.
func RegisterFleetStatsSubscriber() {
	if fleetStatsSubscribers.Add(1) == 1 {
		select {
		case fleetStatsWakeCh <- struct{}{}:
		default:
		}
	}
}

// UnregisterFleetStatsSubscriber decrements the active container fleet stats subscriber count.
func UnregisterFleetStatsSubscriber() {
	if fleetStatsSubscribers.Add(-1) < 0 {
		fleetStatsSubscribers.Store(0)
	}
}

// LatestFleetStatsWithSeq returns a snapshot copy of fresh running container stats and its sequence number.
func LatestFleetStatsWithSeq() (map[string]FleetContainerStat, uint64, bool) {
	fleetStatsMu.RLock()
	defer fleetStatsMu.RUnlock()
	if len(liveFleetStats) == 0 {
		return nil, fleetStatsSeq.Load(), false
	}
	now := time.Now()
	copyMap := make(map[string]FleetContainerStat, len(liveFleetStats))
	for k, v := range liveFleetStats {
		if now.Sub(v.UpdatedAt) <= 30*time.Second {
			copyMap[k] = v
		}
	}
	if len(copyMap) == 0 {
		return nil, fleetStatsSeq.Load(), false
	}
	return copyMap, fleetStatsSeq.Load(), true
}

// GetLiveOrFleetContainerStat returns active hover/metrics stream stats first, then fresh fleet stats.
func GetLiveOrFleetContainerStat(id string) (float64, int64, bool) {
	if cpu, mem, ok := getLiveContainerStat(id); ok {
		return cpu, mem, true
	}
	fleetStatsMu.RLock()
	st, ok := liveFleetStats[id]
	fleetStatsMu.RUnlock()
	if ok && time.Since(st.UpdatedAt) <= 30*time.Second {
		return st.CPU, st.Memory, true
	}
	return 0, 0, false
}

// LatestSystemStatsWithSeq returns the latest fresh cached system stats snapshot and its monotonic sequence counter.
func LatestSystemStatsWithSeq() (map[string]interface{}, uint64, bool) {
	sysStatsMu.RLock()
	defer sysStatsMu.RUnlock()
	if latestSystemStats == nil || time.Since(lastSysStatsAt) > 30*time.Second {
		return nil, 0, false
	}
	return latestSystemStats, sysStatsSeq.Load(), true
}

func LatestSystemStats() (map[string]interface{}, bool) {
	sysStatsMu.RLock()
	snap := latestSystemStats
	age := time.Since(lastSysStatsAt)
	sysStatsMu.RUnlock()

	if snap == nil || (sysStatsSubscribers.Load() == 0 && age > 5*time.Second) {
		updateSystemStatsSnapshot()

		sysStatsMu.RLock()
		snap = latestSystemStats
		sysStatsMu.RUnlock()
	}

	if snap == nil {
		return nil, false
	}
	return snap, true
}

func StartCollector(cli *client.Client) {
	// Restore any persisted ring buffer snapshots from previous run
	RestoreSnapshotFromFile()

	go systemStatsBroadcaster()
	if cli != nil {
		go fleetStatsBroadcaster(cli)
	}
	collectStats(cli)

	// Periodic collection into ring buffer every 60s (keeps idle Docker stats polling minimal)
	statsTicker := time.NewTicker(60 * time.Second)
	go func() {
		for range statsTicker.C {
			collectStats(cli)
		}
	}()

	// Hourly checkpoint: flush aggregated 1h points to SQLite for durable cross-restart trends
	hourlyTicker := time.NewTicker(1 * time.Hour)
	go func() {
		for range hourlyTicker.C {
			flushHourlyAggregates()
		}
	}()

	// Periodic snapshot autosave every 15 minutes (ensures crash recovery even if killed abruptly)
	snapshotTicker := time.NewTicker(15 * time.Minute)
	go func() {
		for range snapshotTicker.C {
			_ = SaveSnapshotToFile()
		}
	}()

	// Daily database cleanup & incremental vacuum to immediately free disk space
	cleanupTicker := time.NewTicker(24 * time.Hour)
	go func() {
		// Run initial cleanup on startup
		runDBCleanupAndVacuum(cli)
		for range cleanupTicker.C {
			runDBCleanupAndVacuum(cli)
		}
	}()
}

// flushHourlyAggregates writes the average and the peak since the last flush.
func flushHourlyAggregates() {
	hourlySystemAgg.Lock()
	system := hourlySystemAgg.data
	hourlySystemAgg.data = usageAgg{}
	hourlySystemAgg.Unlock()
	if system.count > 0 {
		cpu, mem := system.average()
		_, _ = db.DB.Exec("INSERT INTO system_stats (cpu, memory, cpu_max, memory_max) VALUES (?, ?, ?, ?)", cpu, mem, system.cpuMax, system.memMax)
	}

	hourlyContainerAgg.Lock()
	perContainer := hourlyContainerAgg.data
	hourlyContainerAgg.data = make(map[string]*usageAgg)
	hourlyContainerAgg.Unlock()
	for id, usage := range perContainer {
		cpu, mem := usage.average()
		_, _ = db.DB.Exec("INSERT INTO stats (container_id, cpu, memory, cpu_max, memory_max) VALUES (?, ?, ?, ?, ?)", id, cpu, mem, usage.cpuMax, usage.memMax)
	}
}

// deleteOldEvents limits the audit log and the alert history.
func deleteOldEvents(days int) {
	age := fmt.Sprintf("-%d days", days)
	for _, query := range []string{
		"DELETE FROM audit_logs WHERE timestamp < datetime('now', ?)",
		"DELETE FROM alert_deliveries WHERE alert_history_id IN (SELECT id FROM alert_history WHERE created_at < datetime('now', ?))",
		"DELETE FROM alert_history WHERE created_at < datetime('now', ?)",
	} {
		if _, err := db.DB.Exec(query, age); err != nil {
			log.Printf("Database: cleanup failed: %v", err)
		}
	}
}

func runDBCleanupAndVacuum(cli *client.Client) {
	days := envDays("STATS_RETENTION_DAYS", 7)
	retentionClause := fmt.Sprintf("-%d days", days)

	_, _ = db.DB.Exec("DELETE FROM stats WHERE timestamp < datetime('now', ?)", retentionClause)
	_, _ = db.DB.Exec("DELETE FROM system_stats WHERE timestamp < datetime('now', ?)", retentionClause)
	deleteOldEvents(envDays("AUDIT_RETENTION_DAYS", 90))

	if err := db.ReclaimSpace(); err != nil {
		log.Printf("Database: could not free disk space: %v", err)
	}

	if cli != nil {
		if res, err := containers.All(context.Background(), cli); err == nil {
			existing := make(map[string]bool)
			for _, ctr := range res {
				id, _ := ctr["ID"].(string)
				if id == "" {
					id, _ = ctr["Id"].(string)
				}
				if id != "" {
					existing[id] = true
				}
			}
			Registry.PruneRemovedContainers(existing)
		}
	}

	runtime.GC()
	debug.FreeOSMemory()
}

func getSnapshotPath() string {
	if sp := os.Getenv("STATS_SNAPSHOT_PATH"); sp != "" {
		return sp
	}
	// Check if /app/data directory exists (common persistent volume mount)
	if fi, err := os.Stat("/app/data"); err == nil && fi.IsDir() {
		return "/app/data/stats_snapshot.json"
	}
	return "stats_snapshot.json"
}

// SaveSnapshotToFile writes the current in-memory ring buffer state to disk (atomic write)
func SaveSnapshotToFile() error {
	flushHourlyAggregates()

	snap := Registry.ExportSnapshot()
	if len(snap.System) == 0 && len(snap.Containers) == 0 {
		return nil
	}

	// Compressed, because a day of samples for many containers takes megabytes.
	var data bytes.Buffer
	zip := gzip.NewWriter(&data)
	if err := json.NewEncoder(zip).Encode(snap); err != nil {
		return err
	}
	if err := zip.Close(); err != nil {
		return err
	}

	path := getSnapshotPath()
	tmpPath := path + ".tmp"
	if err := os.WriteFile(tmpPath, data.Bytes(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmpPath, path)
}

// RestoreSnapshotFromFile loads previously checkpointed ring buffer points back into memory
func RestoreSnapshotFromFile() {
	path := getSnapshotPath()
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}

	// Snapshots from version 1.1.0 and older are not compressed.
	var in io.Reader = bytes.NewReader(data)
	if zip, err := gzip.NewReader(bytes.NewReader(data)); err == nil {
		in = zip
	}
	var snap SnapshotData
	if err := json.NewDecoder(in).Decode(&snap); err != nil {
		log.Printf("Could not read the saved metrics: %v", err)
		return
	}
	Registry.RestoreSnapshot(snap)
}

func systemStatsBroadcaster() {
	for {
		if sysStatsSubscribers.Load() <= 0 {
			<-sysStatsWakeCh
			continue
		}

		updateSystemStatsSnapshot()

		timer := time.NewTimer(time.Second)
		<-timer.C
	}
}

func updateSystemStatsSnapshot() {
	sysStatsRefreshMu.Lock()
	defer sysStatsRefreshMu.Unlock()

	totalMemory, memUsed := systemMemory()

	cpuVal := 0.0
	if sample, err := sampleCPUPercentDelta(systemSampleInterval); err == nil {
		cpuVal = smoothCPU(sample)
	}

	if cachedLogicalCPUs == 0 {
		cachedLogicalCPUs = systemLogicalCPUs()
	}

	if time.Since(lastDiskCheck) >= 30*time.Second || lastDiskCheck.IsZero() {
		if usage, err := disk.Usage("/"); err == nil {
			cachedDiskPercent = usage.UsedPercent
		}
		lastDiskCheck = time.Now()
	}

	sysStatsMu.Lock()
	latestSystemStats = map[string]interface{}{
		"cpu":          cpuVal,
		"memory":       memUsed,
		"total_memory": totalMemory,
		"cores":        cachedLogicalCPUs,
		"disk_percent": cachedDiskPercent,
	}
	lastSysStatsAt = time.Now()
	sysStatsMu.Unlock()
	sysStatsSeq.Add(1)
}

func currentSystemSnapshot() (cpu float64, memory uint64, ok bool) {
	sysStatsMu.RLock()
	snapshot := latestSystemStats
	age := time.Since(lastSysStatsAt)
	sysStatsMu.RUnlock()
	if snapshot == nil || age > 30*time.Second {
		return 0, 0, false
	}
	cpu, _ = snapshot["cpu"].(float64)
	return cpu, numericFromSnapshot(snapshot["memory"]), true
}

func numericFromSnapshot(value interface{}) uint64 {
	switch v := value.(type) {
	case uint64:
		return v
	case int:
		return uint64(v)
	case int64:
		return uint64(v)
	case float64:
		return uint64(v)
	default:
		return 0
	}
}

// SetLiveContainerStatProvider registers an optional callback for reusing fresh active
// live-stream readings instead of polling ContainerStats redundantly.
func SetLiveContainerStatProvider(fn func(id string) (cpu float64, mem int64, ok bool)) {
	liveProviderMu.Lock()
	liveStatProviderFn = fn
	liveProviderMu.Unlock()
}

func getLiveContainerStat(id string) (float64, int64, bool) {
	liveProviderMu.RLock()
	fn := liveStatProviderFn
	liveProviderMu.RUnlock()
	if fn == nil {
		return 0, 0, false
	}
	return fn(id)
}

func collectStats(cli *client.Client) {
	if !collectMu.TryLock() {
		return
	}
	defer collectMu.Unlock()

	now := time.Now()
	cpuVal, memUsed, ok := currentSystemSnapshot()
	if !ok {
		updateSystemStatsSnapshot()
		cpuVal, memUsed, _ = currentSystemSnapshot()
	}
	if memUsed > 0 || cpuVal > 0 {
		// Push high-resolution data to in-memory ring buffer (0 disk writes)
		Registry.PushSystem(cpuVal, int64(memUsed), now)

		// Accumulate into hourly aggregation buffer
		hourlySystemAgg.Lock()
		hourlySystemAgg.data.add(cpuVal, memUsed)
		hourlySystemAgg.Unlock()
	}

	if cli == nil {
		return
	}

	res, err := containers.Running(context.Background(), cli)
	if err != nil {
		return
	}
	runningIDs := make(map[string]bool)
	idQueue := make([]string, 0, len(res))
	for _, ctr := range res {
		id, _ := ctr["ID"].(string)
		if id == "" {
			id, _ = ctr["Id"].(string)
		}
		state, _ := ctr["State"].(string)
		if state != "running" || id == "" {
			continue
		}
		runningIDs[id] = true
		idQueue = append(idQueue, id)
	}

	if len(idQueue) > 0 {
		const maxStatWorkers = 4
		workers := maxStatWorkers
		if len(idQueue) < workers {
			workers = len(idQueue)
		}
		jobs := make(chan string, len(idQueue))
		for _, id := range idQueue {
			jobs <- id
		}
		close(jobs)

		var wg sync.WaitGroup
		wg.Add(workers)
		for i := 0; i < workers; i++ {
			go func() {
				defer wg.Done()
				for id := range jobs {
					collectSingleContainerStat(cli, id, now)
				}
			}()
		}
		wg.Wait()
	}

	prevStatsMu.Lock()
	for id := range prevStats {
		if !runningIDs[id] {
			delete(prevStats, id)
		}
	}
	prevStatsMu.Unlock()
}

type dockerContainerStatPayload struct {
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
		Stats struct {
			Cache        uint64 `json:"cache"`
			InactiveFile uint64 `json:"inactive_file"`
		} `json:"stats"`
	} `json:"memory_stats"`
	Networks map[string]struct {
		RxBytes uint64 `json:"rx_bytes"`
		TxBytes uint64 `json:"tx_bytes"`
	} `json:"networks"`
	BlkioStats struct {
		IoServiceBytesRecursive []struct {
			Op    string `json:"op"`
			Value uint64 `json:"value"`
		} `json:"io_service_bytes_recursive"`
	} `json:"blkio_stats"`
}

func computeCPUPercentFromPayload(s dockerContainerStatPayload, prevTotal uint64, prevSystem uint64, hasPrev bool) float64 {
	totalBefore := prevTotal
	systemBefore := prevSystem
	usablePrev := hasPrev
	if s.PreCPUStats.SystemUsage > 0 && s.CPUStats.SystemUsage > s.PreCPUStats.SystemUsage {
		totalBefore = s.PreCPUStats.CPUUsage.TotalUsage
		systemBefore = s.PreCPUStats.SystemUsage
		usablePrev = true
	}
	if !usablePrev {
		return 0.0
	}
	cpuDelta := float64(s.CPUStats.CPUUsage.TotalUsage) - float64(totalBefore)
	systemDelta := float64(s.CPUStats.SystemUsage) - float64(systemBefore)
	onlineCPUs := float64(s.CPUStats.OnlineCPUs)
	if onlineCPUs == 0 {
		onlineCPUs = float64(runtime.NumCPU())
	}
	if systemDelta > 0 && cpuDelta > 0 {
		return (cpuDelta / systemDelta) * onlineCPUs * 100.0
	}
	return 0.0
}

func fetchRawContainerStat(ctx context.Context, cli *client.Client, id string) (dockerContainerStatPayload, bool) {
	statsResp, err := cli.ContainerStats(ctx, id, client.ContainerStatsOptions{Stream: false})
	if err != nil {
		return dockerContainerStatPayload{}, false
	}
	defer statsResp.Body.Close()

	var s dockerContainerStatPayload
	if err := json.NewDecoder(statsResp.Body).Decode(&s); err != nil {
		return dockerContainerStatPayload{}, false
	}
	return s, true
}

func extractMemoryUsed(s dockerContainerStatPayload) uint64 {
	return dockerutil.MemoryUsed(s.MemoryStats.Usage, s.MemoryStats.Stats.Cache, s.MemoryStats.Stats.InactiveFile)
}

func collectSingleContainerStat(cli *client.Client, id string, now time.Time) {
	if cpu, mem, ok := getLiveContainerStat(id); ok {
		recordContainerStat(id, cpu, uint64(mem), now)
		return
	}

	s, ok := fetchRawContainerStat(context.Background(), cli, id)
	if !ok {
		return
	}

	prevStatsMu.Lock()
	prev, hasPrev := prevStats[id]
	cpuPercent := computeCPUPercentFromPayload(s, prev.TotalUsage, prev.SystemUsage, hasPrev)
	prevStats[id] = struct {
		TotalUsage  uint64
		SystemUsage uint64
	}{
		TotalUsage:  s.CPUStats.CPUUsage.TotalUsage,
		SystemUsage: s.CPUStats.SystemUsage,
	}
	prevStatsMu.Unlock()

	memUsed := extractMemoryUsed(s)
	recordContainerStat(id, cpuPercent, memUsed, now)
}

func recordContainerStat(id string, cpuPercent float64, memUsed uint64, now time.Time) {
	// Push to in-memory ring buffer (0 disk writes)
	Registry.PushContainer(id, cpuPercent, int64(memUsed), now)

	fleetStatsMu.Lock()
	entry := liveFleetStats[id] // keep the last network and disk totals
	entry.CPU = cpuPercent
	entry.Memory = int64(memUsed)
	entry.UpdatedAt = now
	liveFleetStats[id] = entry
	if len(id) > 12 {
		liveFleetStats[id[:12]] = entry
	}
	fleetStatsMu.Unlock()

	// Accumulate into hourly aggregation buffer
	hourlyContainerAgg.Lock()
	aggItem, exists := hourlyContainerAgg.data[id]
	if !exists {
		aggItem = &usageAgg{}
		hourlyContainerAgg.data[id] = aggItem
	}
	aggItem.add(cpuPercent, memUsed)
	hourlyContainerAgg.Unlock()
}

// fleetStatsPause is the time between two live readings of all containers. Each
// reading costs Docker some work per container, so with many containers they
// come less often. It stays well under the 30 seconds that a reading is shown.
func fleetStatsPause(running int) time.Duration {
	return min(max(5*time.Second, time.Duration(running)*250*time.Millisecond), 15*time.Second)
}

func fleetStatsBroadcaster(cli *client.Client) {
	for {
		if fleetStatsSubscribers.Load() <= 0 {
			<-fleetStatsWakeCh
			continue
		}

		collectLiveFleetStats(cli)

		time.Sleep(fleetStatsPause(int(fleetStatsRunning.Load())))
	}
}

func collectLiveFleetStats(cli *client.Client) {
	if cli == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := containers.Running(ctx, cli)
	if err != nil {
		return
	}
	runningIDs := make([]string, 0, len(res))
	runningSet := make(map[string]bool, len(res))
	for _, ctr := range res {
		id, _ := ctr["ID"].(string)
		if id == "" {
			id, _ = ctr["Id"].(string)
		}
		state, _ := ctr["State"].(string)
		if state != "running" || id == "" {
			continue
		}
		runningIDs = append(runningIDs, id)
		runningSet[id] = true
		if len(id) > 12 {
			runningSet[id[:12]] = true
		}
	}

	fleetStatsRunning.Store(int32(len(runningIDs)))

	nextMap := make(map[string]FleetContainerStat, len(runningIDs)*2)
	if len(runningIDs) > 0 {
		const maxWorkers = 4
		workers := maxWorkers
		if len(runningIDs) < workers {
			workers = len(runningIDs)
		}
		jobs := make(chan string, len(runningIDs))
		for _, id := range runningIDs {
			jobs <- id
		}
		close(jobs)

		var mapMu sync.Mutex
		var wg sync.WaitGroup
		wg.Add(workers)
		now := time.Now()
		for i := 0; i < workers; i++ {
			go func() {
				defer wg.Done()
				for id := range jobs {
					entry, ok := sampleLiveFleetContainerFull(ctx, cli, id, now)
					if !ok {
						continue
					}
					mapMu.Lock()
					nextMap[id] = entry
					if len(id) > 12 {
						nextMap[id[:12]] = entry
					}
					mapMu.Unlock()
				}
			}()
		}
		wg.Wait()
	}

	fleetPrevStatsMu.Lock()
	for id := range fleetPrevStats {
		if !runningSet[id] {
			delete(fleetPrevStats, id)
		}
	}
	fleetPrevStatsMu.Unlock()

	fleetStatsMu.Lock()
	liveFleetStats = nextMap
	fleetStatsMu.Unlock()
	fleetStatsSeq.Add(1)
}

func sampleLiveFleetContainer(ctx context.Context, cli *client.Client, id string) (float64, int64, bool) {
	if cpu, mem, ok := getLiveContainerStat(id); ok {
		return cpu, mem, true
	}

	s, ok := fetchRawContainerStat(ctx, cli, id)
	if !ok {
		return 0, 0, false
	}

	fleetPrevStatsMu.Lock()
	prev, hasPrev := fleetPrevStats[id]
	cpuPercent := computeCPUPercentFromPayload(s, prev.TotalUsage, prev.SystemUsage, hasPrev)
	fleetPrevStats[id] = struct {
		TotalUsage  uint64
		SystemUsage uint64
	}{
		TotalUsage:  s.CPUStats.CPUUsage.TotalUsage,
		SystemUsage: s.CPUStats.SystemUsage,
	}
	fleetPrevStatsMu.Unlock()

	return cpuPercent, int64(extractMemoryUsed(s)), true
}

func sampleLiveFleetContainerFull(ctx context.Context, cli *client.Client, id string, now time.Time) (FleetContainerStat, bool) {
	if cpu, mem, ok := getLiveContainerStat(id); ok {
		entry := FleetContainerStat{CPU: cpu, Memory: mem, UpdatedAt: now}
		if io, ok := getLiveContainerIO(id); ok {
			entry.NetRx, entry.NetTx = io.NetRx, io.NetTx
			entry.BlkRead, entry.BlkWrite = io.BlkRead, io.BlkWrite
		}
		return entry, true
	}

	s, ok := fetchRawContainerStat(ctx, cli, id)
	if !ok {
		return FleetContainerStat{}, false
	}

	fleetPrevStatsMu.Lock()
	prev, hasPrev := fleetPrevStats[id]
	cpuPercent := computeCPUPercentFromPayload(s, prev.TotalUsage, prev.SystemUsage, hasPrev)
	fleetPrevStats[id] = struct {
		TotalUsage  uint64
		SystemUsage uint64
	}{
		TotalUsage:  s.CPUStats.CPUUsage.TotalUsage,
		SystemUsage: s.CPUStats.SystemUsage,
	}
	fleetPrevStatsMu.Unlock()

	var netRx, netTx uint64
	for _, n := range s.Networks {
		netRx += n.RxBytes
		netTx += n.TxBytes
	}
	var blkRead, blkWrite uint64
	for _, io := range s.BlkioStats.IoServiceBytesRecursive {
		switch io.Op {
		case "Read", "read":
			blkRead += io.Value
		case "Write", "write":
			blkWrite += io.Value
		}
	}

	return FleetContainerStat{
		CPU:       cpuPercent,
		Memory:    int64(extractMemoryUsed(s)),
		NetRx:     netRx,
		NetTx:     netTx,
		BlkRead:   blkRead,
		BlkWrite:  blkWrite,
		UpdatedAt: now,
	}, true
}
