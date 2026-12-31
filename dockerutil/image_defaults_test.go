package dockerutil

import (
	"reflect"
	"testing"
	"time"

	dockerspec "github.com/moby/docker-image-spec/specs-go/v1"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
)

func testImage() *dockerspec.DockerOCIImageConfig {
	return &dockerspec.DockerOCIImageConfig{
		ImageConfig: ocispec.ImageConfig{
			User: "app", WorkingDir: "/app", StopSignal: "SIGQUIT",
			Env:          []string{"VERSION=1", "LEVEL=info"},
			Entrypoint:   []string{"/entry"},
			Cmd:          []string{"serve"},
			Labels:       map[string]string{"version": "1", "com.docker.compose.project": "shop"},
			Volumes:      map[string]struct{}{"/data": {}},
			ExposedPorts: map[string]struct{}{"80/tcp": {}, "81/tcp": {}},
		},
		DockerOCIImageConfigExt: dockerspec.DockerOCIImageConfigExt{
			Healthcheck: &container.HealthConfig{Test: []string{"CMD", "old"}, Interval: time.Second},
		},
	}
}

func TestDropImageDefaultsKeepsUserSettings(t *testing.T) {
	cfg := &container.Config{
		User: "app", WorkingDir: "/mine", StopSignal: "SIGQUIT",
		Env:          []string{"LEVEL=debug", "VERSION=1", "MINE=1"},
		Labels:       map[string]string{"version": "1", "mine": "1", "com.docker.compose.project": "shop"},
		Volumes:      map[string]struct{}{"/data": {}, "/own": {}},
		ExposedPorts: network.PortSet{network.MustParsePort("80/tcp"): {}, network.MustParsePort("81/tcp"): {}, network.MustParsePort("90/tcp"): {}},
		Healthcheck:  &container.HealthConfig{Test: []string{"CMD", "old"}, Interval: time.Minute},
	}
	host := &container.HostConfig{PortBindings: network.PortMap{network.MustParsePort("80/tcp"): nil}}
	dropImageDefaults(cfg, host, testImage())

	want := &container.Config{
		WorkingDir:   "/mine",
		Env:          []string{"LEVEL=debug", "MINE=1"},
		Labels:       map[string]string{"mine": "1", "com.docker.compose.project": "shop"},
		Volumes:      map[string]struct{}{"/own": {}},
		ExposedPorts: network.PortSet{network.MustParsePort("80/tcp"): {}, network.MustParsePort("90/tcp"): {}},
		Healthcheck:  &container.HealthConfig{Interval: time.Minute},
	}
	// The command is covered below; here both sides are empty next to an image one.
	if !reflect.DeepEqual(cfg, want) {
		t.Errorf("got  %+v\nwant %+v", cfg, want)
	}
}

func TestDropImageDefaultsStartCommand(t *testing.T) {
	entry, serve, own := []string{"/entry"}, []string{"serve"}, []string{"own"}
	for name, tc := range map[string]struct{ entrypoint, cmd, wantEntrypoint, wantCmd []string }{
		"both from the image":              {entry, serve, nil, nil},
		"own command":                      {entry, own, nil, own},
		"own entrypoint, no command":       {own, nil, own, nil},
		"own entrypoint, command as image": {own, serve, own, serve},
		"image entrypoint, no command":     {entry, nil, entry, nil},
		"entrypoint switched off":          {[]string{}, serve, []string{}, nil},
	} {
		cfg := &container.Config{Entrypoint: tc.entrypoint, Cmd: tc.cmd}
		dropImageDefaults(cfg, &container.HostConfig{}, testImage())
		if !reflect.DeepEqual(cfg.Entrypoint, tc.wantEntrypoint) || !reflect.DeepEqual(cfg.Cmd, tc.wantCmd) {
			t.Errorf("%s: entrypoint=%#v cmd=%#v", name, cfg.Entrypoint, cfg.Cmd)
		}
	}
}
