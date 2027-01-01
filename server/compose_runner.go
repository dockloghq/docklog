package server

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"docklog/config"
	"docklog/containers"
	"docklog/db"
	"docklog/registries"

	"github.com/moby/moby/api/pkg/stdcopy"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/mount"
	"github.com/moby/moby/client"
)

const (
	composeFileName   = "docker-compose.yml"
	maxComposeFile    = 512 * 1024 // also in readScript
	composeReadTime   = 30 * time.Second
	composeDeployTime = 10 * time.Minute
	helperNewFile     = "/tmp/docklog-new.yml"
	helperSignIns     = "/tmp/docklog-registries.json" // also in composeSetup
)

// Compose must see the directory of a project under the same path as the host
// does. Otherwise "./data", "env_file" and ".env" point to other places, and a
// deploy would start the services with empty folders and passwords. So DockLog
// runs the scripts below in a short-lived container of its own image that has
// just the directories of the project. Outside Docker it runs them directly.

const readScript = `[ -f "$1" ] || { echo "The file is not there any more." >&2; exit 44; }
[ "$(wc -c < "$1")" -le 524288 ] || { echo "The file is larger than 512 KB." >&2; exit 45; }
cat "$1"`

// writeScript replaces a file, but only if it is still the one that was opened
// and Compose accepts the new one. It writes into the existing file, so that the
// owner and the permissions stay.
// Arguments: file, new file, expected SHA-256, "deploy" or "save", then the
// options of docker compose.
const writeScript = composeSetup + `
file="$1" new="$2" want="$3" mode="$4"; shift 4
sum() { if command -v sha256sum >/dev/null; then sha256sum; else shasum -a 256; fi | cut -d' ' -f1; }
[ "$(sum < "$file")" = "$want" ] || { echo "The file was changed on the server since you opened it. Close it and open it again." >&2; exit 40; }
old=$(mktemp) && spare="$file.docklog-tmp"
trap 'rm -f "$old" "$spare"' EXIT
cat "$file" > "$old"
# Shows that there is room for the new file before the old one is touched.
(umask 077; cat "$new" > "$spare") || exit 41
rm -f "$spare"
cat "$new" > "$file" || { cat "$old" > "$file"; exit 41; }
check "$@" || { cat "$old" > "$file"; echo "The file was not changed." >&2; exit 42; }
[ "$mode" = deploy ] || exit 0
complete || { cat "$old" > "$file"; echo "The file was not changed." >&2; exit 43; }
up "$@"`

const deployScript = composeSetup + `
check "$@" && complete && up "$@"`

const checkScript = composeSetup + `
check "$@"`

const downScript = composeSetup + `
dc "$@" down --remove-orphans 2>&1`

const composeSetup = `set -u
if [ -n "${DOCKLOG_HELPER:-}" ]; then unset DOCKLOG_HELPER HOME HOSTNAME; export DOCKER_CONFIG=/tmp/docker; fi
if [ -f /tmp/docklog-registries.json ]; then mkdir -p /tmp/docker && mv /tmp/docklog-registries.json /tmp/docker/config.json; fi
dc() { docker compose --ansi never --progress plain "$@"; }
check() { notes=$(dc "$@" config -q 2>&1) || { printf '%s\n' "$notes" >&2; return 1; }; [ -z "$notes" ] || printf '%s\n' "$notes"; }
complete() {
  case "$notes" in *"variable is not set"*|*"lacks HOME"*)
    echo "Not deployed: the file uses variables, or the ~ folder, that DockLog does not know. Set the variables in the .env file next to it, and write folders with their full path." >&2
    return 1;;
  esac
}
up() { dc "$@" up -d --remove-orphans 2>&1 || exit 46; }
`

type composeRunner struct {
	cli *client.Client
}

// scriptError is a script that ran and failed. Its text is for the user only: it
// can hold parts of the file, so it must not go to the audit log.
type scriptError struct {
	Code   int
	Output string
}

func (e scriptError) Error() string { return e.Output }

type composeRun struct {
	script   string
	args     []string
	dirs     []string
	readOnly bool
	// newFile, if set, is there for the script under the path that run passes as
	// the second argument.
	newFile []byte
	docker  bool
}

var runsInDocker = func() bool {
	_, err := os.Stat("/.dockerenv")
	return err == nil
}

func (r composeRunner) self(ctx context.Context) (container.InspectResponse, bool, error) {
	if !runsInDocker() {
		return container.InspectResponse{}, false, nil
	}
	hostname, _ := os.Hostname()
	found, err := r.cli.ContainerInspect(ctx, hostname, client.ContainerInspectOptions{})
	if err != nil {
		return container.InspectResponse{}, true, errors.New("DockLog cannot find its own container. Remove \"hostname\" and host networking from its settings to use Compose files.")
	}
	return found.Container, true, nil
}

func (r composeRunner) run(ctx context.Context, job composeRun) (string, error) {
	self, inDocker, err := r.self(ctx)
	if err != nil {
		return "", err
	}
	if !inDocker {
		return r.runHere(ctx, job)
	}
	return r.runInHelper(ctx, self, job)
}

func (r composeRunner) runHere(ctx context.Context, job composeRun) (string, error) {
	if job.newFile != nil {
		file, err := os.CreateTemp("", "docklog-*.yml")
		if err != nil {
			return "", err
		}
		defer os.Remove(file.Name())
		_, err = file.Write(job.newFile)
		if err = errors.Join(err, file.Close()); err != nil {
			return "", err
		}
		job.args = slices.Insert(slices.Clone(job.args), 1, file.Name())
	}
	cmd := exec.CommandContext(ctx, "sh", append([]string{"-c", job.script, "sh"}, job.args...)...)
	cmd.Dir = job.dirs[0]
	// DockLog's own settings hold secrets and must not fill in ${...} in a file.
	cmd.Env = []string{"PWD=" + cmd.Dir}
	for _, name := range []string{"PATH", "HOME", "DOCKER_HOST", "DOCKER_CONTEXT", "DOCKER_CONFIG", "DOCKER_CERT_PATH", "DOCKER_TLS_VERIFY"} {
		if value, ok := os.LookupEnv(name); ok {
			cmd.Env = append(cmd.Env, name+"="+value)
		}
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		return "", errTooSlow
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return "", scriptError{exit.ExitCode(), joinOutput(stdout.String(), stderr.String())}
	}
	return stdout.String(), err
}

var errTooSlow = errors.New("Docker took too long.")

func (r composeRunner) runInHelper(ctx context.Context, self container.InspectResponse, job composeRun) (string, error) {
	if self.HostConfig == nil {
		return "", errors.New("DockLog cannot read the settings of its own container.")
	}
	host := &container.HostConfig{
		NetworkMode: "none",
		SecurityOpt: self.HostConfig.SecurityOpt,
		UsernsMode:  self.HostConfig.UsernsMode,
		LogConfig:   container.LogConfig{Type: "none"},
	}
	env := []string{"DOCKLOG_HELPER=1"}
	if job.docker {
		host.NetworkMode = self.HostConfig.NetworkMode
		if host.NetworkMode.IsContainer() {
			host.NetworkMode = container.NetworkMode("container:" + self.ID)
		}
		host.ExtraHosts = self.HostConfig.ExtraHosts
		address := os.Getenv("DOCKER_HOST")
		socket, isSocket := strings.CutPrefix(address, "unix://")
		if address == "" {
			socket, isSocket = "/var/run/docker.sock", true
		} else {
			env = append(env, "DOCKER_HOST="+address)
		}
		if isSocket {
			source, ok := hostPathOf(self.Mounts, socket)
			if !ok {
				return "", errors.New("DockLog cannot find where the Docker socket is on the server.")
			}
			host.Mounts = append(host.Mounts, mount.Mount{Type: mount.TypeBind, Source: source, Target: socket})
		}
	}
	// A mount, unlike a bind, fails when the directory is not there, instead of
	// making an empty one on the host.
	for _, dir := range job.dirs {
		host.Mounts = append(host.Mounts, mount.Mount{Type: mount.TypeBind, Source: dir, Target: dir, ReadOnly: job.readOnly})
	}
	args := job.args
	if job.newFile != nil {
		args = slices.Insert(slices.Clone(args), 1, helperNewFile)
	}

	created, err := r.cli.ContainerCreate(ctx, client.ContainerCreateOptions{
		Name: containers.ComposeHelperPrefix + randomSuffix(),
		Config: &container.Config{
			Image:        self.Image,
			User:         "0:0",
			Env:          env,
			WorkingDir:   job.dirs[0],
			Entrypoint:   []string{"sh", "-c", job.script, "sh"},
			Cmd:          args,
			AttachStdout: true,
			AttachStderr: true,
			Healthcheck:  &container.HealthConfig{Test: []string{"NONE"}},
			Labels:       map[string]string{"docklog.helper": "compose"},
		},
		HostConfig: host,
	})
	if err != nil {
		return "", helperError(err)
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()
		// The image declares a volume, so the helper gets one of its own.
		_, _ = r.cli.ContainerRemove(cleanup, created.ID, client.ContainerRemoveOptions{Force: true, RemoveVolumes: true})
	}()
	if signIns := registries.ConfigFile(); job.docker && signIns != nil {
		if err := r.copyIn(ctx, created.ID, helperSignIns, signIns); err != nil {
			return "", helperError(err)
		}
	}
	if job.newFile != nil {
		if err := r.copyIn(ctx, created.ID, helperNewFile, job.newFile); err != nil {
			return "", helperError(err)
		}
	}

	attached, err := r.cli.ContainerAttach(ctx, created.ID, client.ContainerAttachOptions{Stream: true, Stdout: true, Stderr: true})
	if err != nil {
		return "", helperError(err)
	}
	defer attached.Close()
	wait := r.cli.ContainerWait(ctx, created.ID, client.ContainerWaitOptions{Condition: container.WaitConditionNextExit})
	if _, err := r.cli.ContainerStart(ctx, created.ID, client.ContainerStartOptions{}); err != nil {
		return "", helperError(err)
	}
	var stdout, stderr bytes.Buffer
	copied := make(chan error, 1)
	go func() {
		_, err := stdcopy.StdCopy(&stdout, &stderr, attached.Reader)
		copied <- err
	}()
	select {
	case err = <-copied:
	case <-ctx.Done():
		return "", errTooSlow
	}
	if err != nil {
		return "", helperError(err)
	}
	select {
	case result := <-wait.Result:
		if result.StatusCode != 0 {
			return "", scriptError{int(result.StatusCode), joinOutput(stdout.String(), stderr.String())}
		}
		return stdout.String(), nil
	case err := <-wait.Error:
		if ctx.Err() != nil {
			return "", errTooSlow
		}
		return "", helperError(err)
	}
}

func (r composeRunner) copyIn(ctx context.Context, id, name string, data []byte) error {
	var archive bytes.Buffer
	w := tar.NewWriter(&archive)
	err := w.WriteHeader(&tar.Header{Name: path.Base(name), Mode: 0o600, Size: int64(len(data))})
	if err == nil {
		_, err = w.Write(data)
	}
	if err = errors.Join(err, w.Close()); err != nil {
		return err
	}
	_, err = r.cli.CopyToContainer(ctx, id, client.CopyToContainerOptions{DestinationPath: path.Dir(name), Content: &archive})
	return err
}

func helperError(err error) error {
	if strings.Contains(err.Error(), "bind source path does not exist") {
		return errors.New("The directory of this project is not on the server any more.")
	}
	return fmt.Errorf("Docker refused the helper container: %w", err)
}

func joinOutput(parts ...string) string {
	return strings.TrimSpace(strings.Join(parts, "\n"))
}

func randomSuffix() string {
	data := make([]byte, 6)
	_, _ = io.ReadFull(rand.Reader, data)
	return hex.EncodeToString(data)
}

func fileVersion(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

// hostPathOf turns a path inside DockLog's container into the one on the host.
func hostPathOf(mounts []container.MountPoint, inside string) (string, bool) {
	best, found := container.MountPoint{}, false
	for _, m := range mounts {
		if (inside == m.Destination || strings.HasPrefix(inside, strings.TrimSuffix(m.Destination, "/")+"/")) &&
			(!found || len(m.Destination) > len(best.Destination)) {
			best, found = m, true
		}
	}
	if !found || best.Source == "" {
		return "", false
	}
	return path.Join(best.Source, strings.TrimPrefix(inside, best.Destination)), true
}

// stacksDir holds the Compose files that were made in DockLog, as DockLog sees it.
func stacksDir() string {
	dir := strings.TrimSpace(os.Getenv("COMPOSE_STACKS_DIR"))
	if dir == "" {
		dir = filepath.Join(filepath.Dir(db.ServerPath(config.AuthDisabled)), "compose_stacks")
	}
	if abs, err := filepath.Abs(dir); err == nil {
		return abs
	}
	return dir
}

func ownStackFile(project string) string {
	return filepath.Join(stacksDir(), project, composeFileName)
}

func hasOwnStack(project string) bool {
	info, err := os.Stat(ownStackFile(project))
	return err == nil && info.Mode().IsRegular()
}

func ownStacks() []string {
	entries, _ := os.ReadDir(stacksDir())
	names := []string{}
	for _, entry := range entries {
		if entry.IsDir() && composeProjectName.MatchString(entry.Name()) && hasOwnStack(entry.Name()) {
			names = append(names, entry.Name())
		}
	}
	return names
}

// ownStackOnHost is a stack made in DockLog, with its paths on the host.
func (r composeRunner) ownStackOnHost(ctx context.Context, name string) (composeProject, error) {
	dir := filepath.Join(stacksDir(), name)
	self, inDocker, err := r.self(ctx)
	if err != nil {
		return composeProject{}, err
	}
	if inDocker {
		host, ok := hostPathOf(self.Mounts, dir)
		if !ok {
			return composeProject{}, errors.New("The folder for Compose files (" + stacksDir() + ") is not in a volume, so its files would be lost. Mount /app/data.")
		}
		dir = host
	}
	return composeProject{Name: name, WorkingDir: dir, ConfigFiles: []string{path.Join(dir, composeFileName)}}, nil
}

func (r composeRunner) read(ctx context.Context, file string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, composeReadTime)
	defer cancel()
	content, err := r.run(ctx, composeRun{script: readScript, args: []string{file}, dirs: []string{path.Dir(file)}, readOnly: true})
	if err != nil {
		return "", err
	}
	if checkComposeYAML(content) != nil {
		// Do not say what is in it: a label can point to any file.
		return "", errors.New("The file that the containers name is not a Compose file.")
	}
	return content, nil
}

func (r composeRunner) write(ctx context.Context, p composeProject, file, content, version string, deploy bool) (string, error) {
	mode := "save"
	if deploy {
		mode = "deploy"
	}
	return r.runLong(ctx, composeRun{
		script: writeScript, args: append([]string{file, version, mode}, p.composeArgs()...),
		dirs: p.dirs(), newFile: []byte(content), docker: true,
	})
}

func (r composeRunner) deploy(ctx context.Context, p composeProject) (string, error) {
	return r.runLong(ctx, composeRun{script: deployScript, args: p.composeArgs(), dirs: p.dirs(), docker: true})
}

func (r composeRunner) check(ctx context.Context, p composeProject) (string, error) {
	return r.runLong(ctx, composeRun{script: checkScript, args: p.composeArgs(), dirs: p.dirs(), readOnly: true})
}

func (r composeRunner) down(ctx context.Context, p composeProject) (string, error) {
	return r.runLong(ctx, composeRun{script: downScript, args: p.composeArgs(), dirs: p.dirs(), docker: true})
}

// runLong goes on when the browser is closed: stopping halfway through would
// leave the project without some of its containers.
func (r composeRunner) runLong(ctx context.Context, job composeRun) (string, error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), composeDeployTime)
	defer cancel()
	return r.run(ctx, job)
}
