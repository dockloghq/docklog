package server

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"docklog/cli"
	"docklog/hosts"
	"docklog/models"
	"docklog/services"

	"github.com/labstack/echo/v4"
)

// metricsTimeout is shorter than the ten seconds that Prometheus waits.
const metricsTimeout = 7 * time.Second

// registerMetricsRoute serves the values of all hosts for Prometheus. It needs
// a token like the API, and shows the containers that its user may see.
func (s *Server) registerMetricsRoute(others *hosts.List) {
	metrics := s.echo.Group("/metrics")
	s.setupAPIMiddleware(metrics)
	metrics.GET("", func(c echo.Context) error {
		ctx, cancel := context.WithTimeout(c.Request().Context(), metricsTimeout)
		defer cancel()
		user := requestClaims(c)
		list := others.All()
		rows := make([][]models.Container, len(list)+1)
		var samples []services.HostSample
		var wait sync.WaitGroup
		wait.Go(func() { samples = s.sampleHosts(ctx, others) })
		if s.deps.Docker != nil {
			wait.Go(func() { rows[0], _ = s.listContainers(ctx, scopeOf(user)) })
		}
		for i, host := range list {
			wait.Go(func() {
				token, err := host.Token(user)
				if err != nil {
					return
				}
				// A host that does not answer is reported as down.
				if response, err := askHost(ctx, host, "containers", token, &rows[i+1]); err != nil || response.StatusCode != http.StatusOK {
					rows[i+1] = nil
				}
			})
		}
		wait.Wait()

		names := []string{hosts.LocalName()}
		for _, host := range list {
			names = append(names, host.Name)
		}
		return c.Blob(http.StatusOK, "text/plain; version=0.0.4; charset=utf-8", []byte(metricsText(names, samples, rows)))
	})
}

var labelEscaper = strings.NewReplacer(`\`, `\\`, "\n", `\n`, `"`, `\"`)

// metricsText writes the text format of Prometheus. rows holds the containers
// of each host in names.
func metricsText(names []string, samples []services.HostSample, rows [][]models.Container) string {
	var out strings.Builder
	head := func(name, kind, help string) {
		out.WriteString("# HELP " + name + " " + help + "\n# TYPE " + name + " " + kind + "\n")
	}
	line := func(name string, value float64, labels ...string) {
		out.WriteString(name + "{")
		for i := 0; i < len(labels); i += 2 {
			if i > 0 {
				out.WriteByte(',')
			}
			out.WriteString(labels[i] + `="` + labelEscaper.Replace(labels[i+1]) + `"`)
		}
		out.WriteString("} " + strconv.FormatFloat(value, 'g', -1, 64) + "\n")
	}
	flag := func(on bool) float64 {
		if on {
			return 1
		}
		return 0
	}

	head("docklog_info", "gauge", "The version of DockLog.")
	line("docklog_info", 1, "version", cli.Version)

	head("docklog_host_up", "gauge", "Whether the host and its Docker answer.")
	for _, sample := range samples {
		line("docklog_host_up", flag(sample.Problem == ""), "host", sample.ListName)
	}
	for _, metric := range []struct {
		name, help string
		value      func(services.HostSample) float64
	}{
		{"docklog_host_cpu_percent", "CPU use of the host.", func(v services.HostSample) float64 { return v.CPU }},
		{"docklog_host_memory_percent", "Memory use of the host.", func(v services.HostSample) float64 { return v.Memory }},
		{"docklog_host_disk_percent", "Disk use of the host.", func(v services.HostSample) float64 { return v.Disk }},
	} {
		head(metric.name, "gauge", metric.help)
		for _, sample := range samples {
			if sample.Problem == "" {
				line(metric.name, metric.value(sample), "host", sample.ListName)
			}
		}
	}

	each := func(name, kind, help string, value func(models.Container) (float64, bool), extra func(models.Container) []string) {
		head(name, kind, help)
		for i, list := range rows {
			for _, ctr := range list {
				if v, ok := value(ctr); ok {
					labels := []string{"host", names[i], "name", ctr.Name}
					if extra != nil {
						labels = append(labels, extra(ctr)...)
					}
					line(name, v, labels...)
				}
			}
		}
	}
	running := func(value func(models.Container) float64) func(models.Container) (float64, bool) {
		return func(ctr models.Container) (float64, bool) { return value(ctr), ctr.State == "running" }
	}
	each("docklog_container_running", "gauge", "Whether the container is running.",
		func(ctr models.Container) (float64, bool) { return flag(ctr.State == "running"), true },
		func(ctr models.Container) []string {
			return []string{"image", ctr.Image, "project", ctr.ComposeProject}
		})
	each("docklog_container_healthy", "gauge", "Result of the health check, for containers that have one.",
		func(ctr models.Container) (float64, bool) { return flag(ctr.Health == "healthy"), ctr.Health != "" }, nil)
	each("docklog_container_cpu_percent", "gauge", "CPU use as DockLog shows it.",
		running(func(ctr models.Container) float64 { return ctr.CPU }), nil)
	each("docklog_container_memory_bytes", "gauge", "Memory in use.",
		running(func(ctr models.Container) float64 { return float64(ctr.Memory) }), nil)
	each("docklog_container_memory_limit_bytes", "gauge", "Memory limit, for containers that have one.",
		func(ctr models.Container) (float64, bool) { return float64(ctr.MemLimit), ctr.MemLimit > 0 }, nil)
	return out.String()
}
