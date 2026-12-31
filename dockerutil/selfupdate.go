package dockerutil

import (
	"context"
	"fmt"
	"strings"
	"time"

	cerrdefs "github.com/containerd/errdefs"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

// SelfUpdateCommand is the hidden CLI command run by the updater container.
const SelfUpdateCommand = "self-update-apply"

const (
	selfUpdateDelay   = 2 * time.Second
	selfUpdateSettle  = 10 * time.Second
	selfUpdateTimeout = 5 * time.Minute
)

// PrepareSelfUpdate creates, but does not start, a short-lived container that
// replaces self. A process cannot do this for its own container, because
// stopping the container also stops the process before it can start the
// replacement.
//
// Call it before pulling: the helper runs the current image, so it always knows
// SelfUpdateCommand, and Docker may delete that image once its tag moves.
func PrepareSelfUpdate(ctx context.Context, cli *client.Client, self container.InspectResponse, executable string) (string, error) {
	if self.Config == nil || self.HostConfig == nil {
		return "", fmt.Errorf("container configuration is incomplete")
	}
	if self.HostConfig.AutoRemove {
		return "", ErrAutoRemove
	}

	image := self.Image
	if _, err := cli.ImageInspect(ctx, image); cerrdefs.IsNotFound(err) {
		image = self.Config.Image
	}
	// Same Docker access as DockLog, but no ports, restarts or resource claims.
	created, err := cli.ContainerCreate(ctx, client.ContainerCreateOptions{
		Name: strings.TrimPrefix(self.Name, "/") + "-updater",
		Config: &container.Config{
			Image:       image,
			User:        self.Config.User,
			Env:         self.Config.Env,
			WorkingDir:  self.Config.WorkingDir,
			Entrypoint:  []string{executable},
			Cmd:         []string{SelfUpdateCommand, self.ID},
			Healthcheck: &container.HealthConfig{Test: []string{"NONE"}},
		},
		HostConfig: &container.HostConfig{
			Binds:       self.HostConfig.Binds,
			Mounts:      self.HostConfig.Mounts,
			NetworkMode: self.HostConfig.NetworkMode,
			ExtraHosts:  self.HostConfig.ExtraHosts,
			GroupAdd:    self.HostConfig.GroupAdd,
			SecurityOpt: self.HostConfig.SecurityOpt,
			Privileged:  self.HostConfig.Privileged,
			UsernsMode:  self.HostConfig.UsernsMode,
			AutoRemove:  true,
		},
	})
	if err != nil {
		return "", fmt.Errorf("create updater container: %w", err)
	}
	return created.ID, nil
}

// CancelSelfUpdate removes an updater that was prepared but will not run.
func CancelSelfUpdate(ctx context.Context, cli *client.Client, updaterID string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	_, _ = cli.ContainerRemove(ctx, updaterID, client.ContainerRemoveOptions{Force: true})
}

// RunSelfUpdate is the updater container's job: swap the DockLog container and
// restore the previous one if the new version does not stay up.
func RunSelfUpdate(containerID string) error {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return err
	}
	defer cli.Close()

	// Let DockLog finish answering the request that started the update.
	time.Sleep(selfUpdateDelay)

	ctx, cancel := context.WithTimeout(context.Background(), selfUpdateTimeout)
	defer cancel()
	res, err := cli.ContainerInspect(ctx, containerID, client.ContainerInspectOptions{})
	if err != nil {
		return fmt.Errorf("inspect DockLog container: %w", err)
	}
	_, err = RecreateContainer(ctx, cli, res.Container, RecreateOptions{SettleTime: selfUpdateSettle})
	return err
}
