package stats

import (
	"sync"
	"time"
)

// MetricPoint represents a single point in time for a metric
type MetricPoint struct {
	Timestamp time.Time `json:"timestamp"`
	CPU       float64   `json:"cpu"`
	Memory    int64     `json:"memory"`
}

// storedPoint is a MetricPoint in little more than half the memory. The time is
// in Unix seconds.
type storedPoint struct {
	at     int64
	cpu    float64
	memory int64
}

func (p storedPoint) metric() MetricPoint {
	return MetricPoint{Timestamp: time.Unix(p.at, 0), CPU: p.cpu, Memory: p.memory}
}

// historyPoints is 24 hours of one-minute samples.
const historyPoints = 24 * 60

// RingBuffer is a thread-safe circular buffer for storing metric points in
// memory. It grows as points arrive, so a short-lived container stays small.
type RingBuffer struct {
	capacity int
	points   []storedPoint
	oldest   int // index of the oldest point once the buffer is full
	mu       sync.RWMutex
}

// NewRingBuffer creates a ring buffer with a fixed maximum capacity
func NewRingBuffer(capacity int) *RingBuffer {
	if capacity <= 0 {
		capacity = historyPoints
	}
	return &RingBuffer{capacity: capacity}
}

// add stores a point and drops the oldest one when full. The caller holds mu.
func (rb *RingBuffer) add(m MetricPoint) {
	p := storedPoint{at: m.Timestamp.Unix(), cpu: m.CPU, memory: m.Memory}
	if len(rb.points) < rb.capacity {
		rb.points = append(rb.points, p)
		return
	}
	rb.points[rb.oldest] = p
	rb.oldest = (rb.oldest + 1) % rb.capacity
}

// Push appends a new data point, overwriting the oldest point if full
func (rb *RingBuffer) Push(cpu float64, memory int64, ts time.Time) {
	rb.mu.Lock()
	defer rb.mu.Unlock()
	rb.add(MetricPoint{Timestamp: ts, CPU: cpu, Memory: memory})
}

// Last returns the most recent data point
func (rb *RingBuffer) Last() (MetricPoint, bool) {
	rb.mu.RLock()
	defer rb.mu.RUnlock()

	n := len(rb.points)
	if n == 0 {
		return MetricPoint{}, false
	}
	return rb.points[(rb.oldest+n-1)%n].metric(), true
}

// filter returns the points that keep accepts, in chronological order.
func (rb *RingBuffer) filter(keep func(MetricPoint) bool) []MetricPoint {
	rb.mu.RLock()
	defer rb.mu.RUnlock()

	var result []MetricPoint
	for i := range rb.points {
		if p := rb.points[(rb.oldest+i)%len(rb.points)].metric(); keep(p) {
			result = append(result, p)
		}
	}
	return result
}

// GetSince returns all points recorded after the given time in chronological order
func (rb *RingBuffer) GetSince(since time.Time) []MetricPoint {
	return rb.filter(func(p MetricPoint) bool { return !p.Timestamp.Before(since) })
}

// GetRange returns all points between from and to in chronological order
func (rb *RingBuffer) GetRange(from, to time.Time) []MetricPoint {
	return rb.filter(func(p MetricPoint) bool { return !p.Timestamp.Before(from) && !p.Timestamp.After(to) })
}

// GetAllPoints returns all current points stored in the ring buffer in chronological order
func (rb *RingBuffer) GetAllPoints() []MetricPoint {
	return rb.filter(func(MetricPoint) bool { return true })
}

// RestorePoints bulk-populates points into the ring buffer
func (rb *RingBuffer) RestorePoints(pts []MetricPoint) {
	rb.mu.Lock()
	defer rb.mu.Unlock()
	for _, p := range pts {
		rb.add(p)
	}
}

// RingBufferRegistry manages ring buffers for system metrics and individual containers
type RingBufferRegistry struct {
	systemBuffer     *RingBuffer
	containerBuffers map[string]*RingBuffer
	mu               sync.RWMutex
}

var Registry = &RingBufferRegistry{
	systemBuffer:     NewRingBuffer(historyPoints),
	containerBuffers: make(map[string]*RingBuffer),
}

// SnapshotData represents the serialized checkpoint of ring buffers
type SnapshotData struct {
	Timestamp  time.Time                `json:"timestamp"`
	System     []MetricPoint            `json:"system"`
	Containers map[string][]MetricPoint `json:"containers"`
}

// ExportSnapshot extracts all points within 24h for serialization
func (r *RingBufferRegistry) ExportSnapshot() SnapshotData {
	r.mu.RLock()
	defer r.mu.RUnlock()

	snap := SnapshotData{
		Timestamp:  time.Now().UTC(),
		System:     r.systemBuffer.GetAllPoints(),
		Containers: make(map[string][]MetricPoint),
	}

	for id, buf := range r.containerBuffers {
		pts := buf.GetAllPoints()
		if len(pts) > 0 {
			snap.Containers[id] = pts
		}
	}

	return snap
}

// RestoreSnapshot restores points from a saved snapshot (filtering out points older than 24h)
func (r *RingBufferRegistry) RestoreSnapshot(snap SnapshotData) {
	cutoff := time.Now().Add(-24 * time.Hour)

	var validSys []MetricPoint
	for _, p := range snap.System {
		if p.Timestamp.After(cutoff) {
			validSys = append(validSys, p)
		}
	}
	if len(validSys) > 0 {
		r.systemBuffer.RestorePoints(validSys)
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	for id, pts := range snap.Containers {
		var validPts []MetricPoint
		for _, p := range pts {
			if p.Timestamp.After(cutoff) {
				validPts = append(validPts, p)
			}
		}
		if len(validPts) > 0 {
			buf := NewRingBuffer(historyPoints)
			buf.RestorePoints(validPts)
			r.containerBuffers[id] = buf
		}
	}
}

func (r *RingBufferRegistry) PushSystem(cpu float64, memory int64, ts time.Time) {
	r.systemBuffer.Push(cpu, memory, ts)
}

func (r *RingBufferRegistry) GetSystemSince(since time.Time) []MetricPoint {
	return r.systemBuffer.GetSince(since)
}

func (r *RingBufferRegistry) PushContainer(containerID string, cpu float64, memory int64, ts time.Time) {
	r.mu.Lock()
	buf, ok := r.containerBuffers[containerID]
	if !ok {
		buf = NewRingBuffer(historyPoints)
		r.containerBuffers[containerID] = buf
	}
	r.mu.Unlock()

	buf.Push(cpu, memory, ts)
}

func (r *RingBufferRegistry) GetContainerSince(containerID string, since time.Time) []MetricPoint {
	r.mu.RLock()
	buf, ok := r.containerBuffers[containerID]
	r.mu.RUnlock()
	if !ok {
		return nil
	}
	return buf.GetSince(since)
}

func (r *RingBufferRegistry) GetContainerRange(containerID string, from, to time.Time) []MetricPoint {
	r.mu.RLock()
	buf, ok := r.containerBuffers[containerID]
	r.mu.RUnlock()
	if !ok {
		return nil
	}
	return buf.GetRange(from, to)
}

func (r *RingBufferRegistry) GetContainerLast(containerID string) (MetricPoint, bool) {
	r.mu.RLock()
	buf, ok := r.containerBuffers[containerID]
	r.mu.RUnlock()
	if !ok {
		return MetricPoint{}, false
	}
	return buf.Last()
}

// PruneRemovedContainers frees ring buffers for containers that have been deleted from Docker.
func (r *RingBufferRegistry) PruneRemovedContainers(existingIDs map[string]bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for id := range r.containerBuffers {
		if !existingIDs[id] {
			delete(r.containerBuffers, id)
		}
	}
}
