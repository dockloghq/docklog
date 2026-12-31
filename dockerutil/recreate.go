package dockerutil

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/mount"
	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/client"
)

const rollbackTimeout = 90 * time.Second

// ErrAutoRemove is returned for containers started with --rm: Docker deletes
// them as soon as they stop, so there would be nothing left to roll back to.
var ErrAutoRemove = errors.New("container was started with --rm and cannot be recreated safely")

// RecreateOptions tunes RecreateContainer.
type RecreateOptions struct {
	// SettleTime is how long the replacement must stay running before the old
	// container is removed. Zero skips the check.
	SettleTime time.Duration
	// OnCreate, if set, is told the id of the replacement before it starts.
	OnCreate func(id string)
}

// RecreateResult describes the replacement container.
type RecreateResult struct {
	ID      string
	Name    string
	Warning string
}

// RecreateContainer replaces a container with a new one built from the same
// configuration. Settings that came from the old image follow the current image
// instead. The old container is renamed and kept until the replacement works;
// on any failure it is restored under its original name.
func RecreateContainer(ctx context.Context, cli *client.Client, old container.InspectResponse, opts RecreateOptions) (RecreateResult, error) {
	name := strings.TrimPrefix(old.Name, "/")
	result := RecreateResult{Name: name}
	if old.ID == "" || name == "" || old.Config == nil || old.HostConfig == nil {
		return result, errors.New("container configuration is incomplete")
	}
	if old.HostConfig.AutoRemove {
		return result, ErrAutoRemove
	}

	config, host := replacementConfig(old), replacementHostConfig(old)
	// Read the old image before anything changes: Docker may delete it together
	// with the old container.
	if image, err := cli.ImageInspect(ctx, old.Image); err == nil && image.Config != nil {
		dropImageDefaults(config, host, image.Config)
	} else {
		result.Warning = "The settings of the old image could not be read, so its variables and start command were kept."
	}

	wasRunning := old.State != nil && old.State.Running
	backupName := fmt.Sprintf("%s-docklog-backup-%d", name, time.Now().Unix())
	createdID := ""

	fail := func(step string, cause error) (RecreateResult, error) {
		// The caller's context may be what failed, so roll back on a fresh one.
		rbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), rollbackTimeout)
		defer cancel()

		var problems []error
		if createdID != "" {
			if _, err := cli.ContainerRemove(rbCtx, createdID, client.ContainerRemoveOptions{Force: true}); err != nil {
				problems = append(problems, fmt.Errorf("remove replacement: %w", err))
			}
		}
		// Rename even if the rename step reported an error: it may have been applied.
		current, err := cli.ContainerInspect(rbCtx, old.ID, client.ContainerInspectOptions{})
		if err != nil {
			problems = append(problems, fmt.Errorf("inspect original: %w", err))
		} else if strings.TrimPrefix(current.Container.Name, "/") != name {
			if _, err := cli.ContainerRename(rbCtx, old.ID, client.ContainerRenameOptions{NewName: name}); err != nil {
				problems = append(problems, fmt.Errorf("restore name: %w", err))
			}
		}
		if wasRunning {
			if _, err := cli.ContainerStart(rbCtx, old.ID, client.ContainerStartOptions{}); err != nil {
				problems = append(problems, fmt.Errorf("restart original: %w", err))
			}
		}
		if len(problems) > 0 {
			return result, fmt.Errorf("%s: %w (rollback incomplete, original container is %s: %v)", step, cause, shortID(old.ID), errors.Join(problems...))
		}
		return result, fmt.Errorf("%s: %w (original container restored)", step, cause)
	}

	if wasRunning {
		if _, err := cli.ContainerStop(ctx, old.ID, client.ContainerStopOptions{}); err != nil {
			return fail("stop container", err)
		}
	}
	if _, err := cli.ContainerRename(ctx, old.ID, client.ContainerRenameOptions{NewName: backupName}); err != nil {
		return fail("set old container aside", err)
	}

	primary, extra := splitNetworks(old)
	created, err := cli.ContainerCreate(ctx, client.ContainerCreateOptions{
		Name:             name,
		Config:           config,
		HostConfig:       host,
		NetworkingConfig: primary,
	})
	if err != nil {
		return fail("create replacement", err)
	}
	createdID = created.ID
	if opts.OnCreate != nil {
		opts.OnCreate(createdID)
	}

	for _, n := range extra {
		if _, err := cli.NetworkConnect(ctx, n.name, client.NetworkConnectOptions{Container: createdID, EndpointConfig: n.endpoint}); err != nil {
			return fail("connect network "+n.name, err)
		}
	}

	if wasRunning {
		if _, err := cli.ContainerStart(ctx, createdID, client.ContainerStartOptions{}); err != nil {
			return fail("start replacement", err)
		}
		if err := waitSettled(ctx, cli, createdID, opts.SettleTime); err != nil {
			return fail("check replacement", err)
		}
	}

	result.ID = createdID
	if _, err := cli.ContainerRemove(ctx, old.ID, client.ContainerRemoveOptions{}); err != nil {
		result.Warning = strings.TrimSpace(fmt.Sprintf("%s The old container could not be removed and is still present as %s: %v", result.Warning, backupName, err))
	}
	return result, nil
}

func waitSettled(ctx context.Context, cli *client.Client, id string, settle time.Duration) error {
	deadline := time.Now().Add(settle)
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(min(time.Second, settle)):
		}
		res, err := cli.ContainerInspect(ctx, id, client.ContainerInspectOptions{})
		if err != nil {
			return err
		}
		state := res.Container.State
		if state == nil || !state.Running || state.Restarting || res.Container.RestartCount > 0 {
			return errors.New("replacement container exited right after starting")
		}
	}
	return nil
}

func replacementConfig(old container.InspectResponse) *container.Config {
	cfg := *old.Config
	// Docker defaults the hostname to the container ID; let the new one get its own.
	if cfg.Hostname == shortID(old.ID) {
		cfg.Hostname = ""
	}
	return &cfg
}

// replacementHostConfig re-attaches volumes that only appear in the mount list
// (anonymous volumes from the image), which Docker would otherwise create empty.
func replacementHostConfig(old container.InspectResponse) *container.HostConfig {
	host := *old.HostConfig
	host.Binds = append([]string(nil), old.HostConfig.Binds...)

	covered := map[string]bool{}
	for _, bind := range host.Binds {
		if parts := strings.Split(bind, ":"); len(parts) > 1 {
			covered[parts[1]] = true
		}
	}
	for _, m := range host.Mounts {
		// An unnamed volume mount gets a fresh volume, so pin it to the current one.
		covered[m.Target] = true
	}
	if len(host.Mounts) > 0 {
		host.Mounts = append([]mount.Mount(nil), host.Mounts...)
		for i, m := range host.Mounts {
			if m.Type != mount.TypeVolume || m.Source != "" {
				continue
			}
			for _, point := range old.Mounts {
				if point.Type == mount.TypeVolume && point.Destination == m.Target {
					host.Mounts[i].Source = point.Name
				}
			}
		}
	}
	for _, point := range old.Mounts {
		if point.Type != mount.TypeVolume || point.Name == "" || covered[point.Destination] {
			continue
		}
		bind := point.Name + ":" + point.Destination
		if !point.RW {
			bind += ":ro"
		}
		host.Binds = append(host.Binds, bind)
	}
	return &host
}

type namedEndpoint struct {
	name     string
	endpoint *network.EndpointSettings
}

// splitNetworks returns the network to create the container on and those to
// connect afterwards. Docker before API 1.44 accepts only one at create time.
func splitNetworks(old container.InspectResponse) (*network.NetworkingConfig, []namedEndpoint) {
	mode := old.HostConfig.NetworkMode
	if old.NetworkSettings == nil || mode.IsHost() || mode.IsNone() || mode.IsContainer() {
		return nil, nil
	}

	primaryName := string(mode)
	if primaryName == "" || mode.IsDefault() {
		primaryName = "bridge"
	}
	var primary *network.NetworkingConfig
	var extra []namedEndpoint
	for name, ep := range old.NetworkSettings.Networks {
		if ep == nil {
			continue
		}
		isPrimary := name == primaryName || (ep.NetworkID != "" && ep.NetworkID == primaryName)
		if name == "bridge" {
			// The default bridge accepts no aliases or fixed addresses.
			if !isPrimary {
				extra = append(extra, namedEndpoint{name: name, endpoint: &network.EndpointSettings{}})
			}
			continue
		}
		clean := userEndpointSettings(ep, shortID(old.ID))
		if isPrimary {
			primary = &network.NetworkingConfig{EndpointsConfig: map[string]*network.EndpointSettings{primaryName: clean}}
			continue
		}
		extra = append(extra, namedEndpoint{name: name, endpoint: clean})
	}
	sort.Slice(extra, func(i, j int) bool { return extra[i].name < extra[j].name })
	return primary, extra
}

// userEndpointSettings keeps what the user configured and drops the values
// Docker assigned at runtime.
func userEndpointSettings(ep *network.EndpointSettings, oldShortID string) *network.EndpointSettings {
	src := ep.Copy()
	clean := &network.EndpointSettings{
		IPAMConfig: src.IPAMConfig,
		Links:      src.Links,
		DriverOpts: src.DriverOpts,
		GwPriority: src.GwPriority,
	}
	for _, alias := range src.Aliases {
		if alias != oldShortID {
			clean.Aliases = append(clean.Aliases, alias)
		}
	}
	return clean
}

func shortID(id string) string {
	if len(id) > 12 {
		return id[:12]
	}
	return id
}
