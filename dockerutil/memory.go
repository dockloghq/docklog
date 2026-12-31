package dockerutil

// MemoryUsed returns container memory without the reclaimable page cache, the
// way `docker stats` shows it. cgroup v1 reports the cache as "cache", cgroup v2
// only as "inactive_file".
func MemoryUsed(usage, cache, inactiveFile uint64) uint64 {
	if cache == 0 {
		cache = inactiveFile
	}
	if usage > cache {
		return usage - cache
	}
	return usage
}
