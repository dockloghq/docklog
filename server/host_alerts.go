package server

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	"docklog/hosts"
	"docklog/services"
	"docklog/stats"

	"github.com/moby/moby/client"
)

const hostSampleTimeout = 10 * time.Second

type hostStats struct {
	CPU         float64 `json:"cpu"`
	Memory      float64 `json:"memory"`
	TotalMemory float64 `json:"total_memory"`
	DiskPercent float64 `json:"disk_percent"`
}

func (v hostStats) addTo(sample *services.HostSample) {
	sample.CPU, sample.Disk = v.CPU, v.DiskPercent
	if v.TotalMemory > 0 {
		sample.Memory = v.Memory / v.TotalMemory * 100
	}
}

// sampleHosts asks this server and every other host how they are doing.
func (s *Server) sampleHosts(ctx context.Context, others *hosts.List) []services.HostSample {
	ctx, cancel := context.WithTimeout(ctx, hostSampleTimeout)
	defer cancel()
	list := others.All()
	samples := make([]services.HostSample, len(list)+1)
	var wait sync.WaitGroup
	wait.Go(func() { samples[0] = s.sampleThisHost(ctx) })
	for i, host := range list {
		wait.Go(func() { samples[i+1] = sampleHost(ctx, host) })
	}
	wait.Wait()
	return samples
}

func (s *Server) sampleThisHost(ctx context.Context) services.HostSample {
	sample := services.HostSample{ListName: hosts.LocalName()}
	if s.deps.Alerts != nil {
		sample.Name = s.deps.Alerts.HostName()
	}
	if s.deps.Docker != nil {
		if _, err := s.deps.Docker.Ping(ctx, client.PingOptions{}); err != nil {
			sample.Problem = "has no working Docker"
			return sample
		}
	}
	data, ok := stats.LatestSystemStats()
	if !ok {
		sample.Problem = "reports no values"
		return sample
	}
	number := func(key string) float64 {
		switch v := data[key].(type) {
		case float64:
			return v
		case uint64:
			return float64(v)
		}
		return 0
	}
	hostStats{number("cpu"), number("memory"), number("total_memory"), number("disk_percent")}.addTo(&sample)
	return sample
}

func sampleHost(ctx context.Context, host hosts.Host) services.HostSample {
	sample := services.HostSample{Name: host.Name, ListName: host.Name}
	token, err := host.Token(systemUser)
	if err != nil {
		sample.Problem = "could not be asked"
		return sample
	}
	var values hostStats
	response, err := askHost(ctx, host, "system/stats", token, &values)
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		sample.Problem = "has not answered in time"
	case err != nil:
		sample.Problem = "has not been reachable"
	case response.StatusCode == http.StatusUnauthorized:
		sample.Problem = "has refused the shared secret"
	case response.StatusCode != http.StatusOK:
		sample.Problem = "has not sent its values"
	default:
		values.addTo(&sample)
	}
	return sample
}
