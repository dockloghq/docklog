package dockerutil

import (
	"slices"
	"strings"

	dockerspec "github.com/moby/docker-image-spec/specs-go/v1"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
)

// dropImageDefaults clears the settings a container only has because its image
// set them. Docker copies them into the container when it is created, so
// passing them on would override the defaults of a newer image.
//
// Docker does not record who set a value: one the user set to exactly the
// image's default counts as the image's.
func dropImageDefaults(cfg *container.Config, host *container.HostConfig, image *dockerspec.DockerOCIImageConfig) {
	cfg.Env = slices.DeleteFunc(slices.Clone(cfg.Env), func(env string) bool {
		return slices.Contains(image.Env, env)
	})

	// Docker takes the image's command only along with the image's entrypoint,
	// so a command next to the user's own entrypoint is the user's too.
	sameEntrypoint := slices.Equal(cfg.Entrypoint, image.Entrypoint)
	sameCmd := slices.Equal(cfg.Cmd, image.Cmd)
	if sameCmd && (sameEntrypoint || len(cfg.Entrypoint) == 0) {
		cfg.Cmd = nil
	}
	// With the entrypoint cleared, an empty command would become the image's.
	if sameEntrypoint && (sameCmd || len(cfg.Cmd) > 0) {
		cfg.Entrypoint = nil
	}

	if cfg.User == image.User {
		cfg.User = ""
	}
	if cfg.WorkingDir == image.WorkingDir {
		cfg.WorkingDir = ""
	}
	if cfg.StopSignal == image.StopSignal {
		cfg.StopSignal = ""
	}
	if slices.Equal(cfg.Shell, image.Shell) {
		cfg.Shell = nil
	}
	cfg.Healthcheck = userHealthcheck(cfg.Healthcheck, image.Healthcheck)

	labels := make(map[string]string, len(cfg.Labels))
	for key, value := range cfg.Labels {
		// Images built by Compose carry its labels too, but the container's
		// own ones are what ties it to its project.
		if v, ok := image.Labels[key]; ok && v == value && !strings.HasPrefix(key, "com.docker.compose.") {
			continue
		}
		labels[key] = value
	}
	cfg.Labels = labels

	volumes := make(map[string]struct{}, len(cfg.Volumes))
	for path := range cfg.Volumes {
		if _, ok := image.Volumes[path]; !ok {
			volumes[path] = struct{}{}
		}
	}
	cfg.Volumes = volumes

	imagePorts := map[network.Port]bool{}
	for value := range image.ExposedPorts {
		if port, err := network.ParsePort(value); err == nil {
			imagePorts[port] = true
		}
	}
	ports := network.PortSet{}
	for port := range cfg.ExposedPorts {
		if _, published := host.PortBindings[port]; published || !imagePorts[port] {
			ports[port] = struct{}{}
		}
	}
	cfg.ExposedPorts = ports
}

// userHealthcheck keeps the fields that differ from the image. Docker fills the
// empty ones from the new image, one by one.
func userHealthcheck(current, image *container.HealthConfig) *container.HealthConfig {
	if current == nil || image == nil {
		return current
	}
	own := *current
	if slices.Equal(own.Test, image.Test) {
		own.Test = nil
	}
	if own.Interval == image.Interval {
		own.Interval = 0
	}
	if own.Timeout == image.Timeout {
		own.Timeout = 0
	}
	if own.StartPeriod == image.StartPeriod {
		own.StartPeriod = 0
	}
	if own.StartInterval == image.StartInterval {
		own.StartInterval = 0
	}
	if own.Retries == image.Retries {
		own.Retries = 0
	}
	if own.Test == nil && own.Interval == 0 && own.Timeout == 0 && own.StartPeriod == 0 && own.StartInterval == 0 && own.Retries == 0 {
		return nil
	}
	return &own
}
