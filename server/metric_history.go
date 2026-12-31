package server

import (
	"time"

	"docklog/db"
	"docklog/stats"
)

// metricPoint is one sample, or an average over a longer time with its peak.
type metricPoint struct {
	CPU       float64  `json:"cpu"`
	Memory    int64    `json:"memory"`
	CPUMax    *float64 `json:"cpu_max,omitempty"`
	MemoryMax *int64   `json:"memory_max,omitempty"`
	Timestamp string   `json:"timestamp"`
}

// recentPoints turns samples from memory into newest-first history.
func recentPoints(samples []stats.MetricPoint) []metricPoint {
	points := make([]metricPoint, 0, len(samples))
	for i := len(samples) - 1; i >= 0; i-- {
		p := samples[i]
		points = append(points, metricPoint{CPU: p.CPU, Memory: p.Memory, Timestamp: p.Timestamp.UTC().Format(time.RFC3339)})
	}
	return points
}

// storedPoints reads averages from table, newest first.
func storedPoints(table, where string, args ...interface{}) ([]metricPoint, error) {
	rows, err := db.DB.Query("SELECT cpu, memory, cpu_max, memory_max, timestamp FROM "+table+" WHERE "+where+" ORDER BY timestamp DESC", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var points []metricPoint
	for rows.Next() {
		var p metricPoint
		if err := rows.Scan(&p.CPU, &p.Memory, &p.CPUMax, &p.MemoryMax, &p.Timestamp); err != nil {
			continue
		}
		if t, err := time.Parse("2006-01-02 15:04:05", p.Timestamp); err == nil {
			p.Timestamp = t.UTC().Format(time.RFC3339)
		}
		points = append(points, p)
	}
	return points, rows.Err()
}
