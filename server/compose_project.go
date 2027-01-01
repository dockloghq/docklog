package server

import (
	"context"
	"fmt"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"

	"docklog/containers"
	"docklog/dockerutil"
	"docklog/registries"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/mount"
	"github.com/moby/moby/client"
	"gopkg.in/yaml.v3"
)

const (
	labelProject     = "com.docker.compose.project"
	labelService     = "com.docker.compose.service"
	labelWorkingDir  = "com.docker.compose.project.working_dir"
	labelConfigFiles = "com.docker.compose.project.config_files"
	labelEnvFiles    = "com.docker.compose.project.environment_file"
	labelDependsOn   = "com.docker.compose.depends_on"

	maskedValue = "••••••••"
)

var composeProjectName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,62}$`)

type composeMember struct {
	ID, Name, Service string
	DependsOn         []string
}

// composeProject is what the labels of its containers say about a project.
type composeProject struct {
	Name    string
	Members []composeMember
	// Hidden is set when the project has containers that this user cannot see,
	// or that DockLog never touches, such as DockLog itself.
	Hidden bool
	// Mixed is set when the containers were started from different files.
	Mixed       bool
	WorkingDir  string
	ConfigFiles []string
	EnvFiles    []string
}

func findComposeProject(ctx context.Context, cli *client.Client, visible scope, name string) (composeProject, error) {
	project := composeProject{Name: name}
	list, err := cli.ContainerList(ctx, client.ContainerListOptions{All: true})
	if err != nil {
		return project, err
	}
	source := ""
	for _, ctr := range list.Items {
		if ctr.Labels[labelProject] != name || strings.EqualFold(ctr.Labels["com.docker.compose.oneoff"], "true") {
			continue
		}
		member := composeMember{ID: ctr.ID, Service: ctr.Labels[labelService], DependsOn: dependencies(ctr.Labels[labelDependsOn])}
		if len(ctr.Names) > 0 {
			member.Name = strings.TrimPrefix(ctr.Names[0], "/")
		}
		if containers.IsExcludedContainer(member.Name, ctr.Image) || !visible.allows(member.Name) {
			project.Hidden = true
			continue
		}
		from := ctr.Labels[labelWorkingDir] + "\n" + ctr.Labels[labelConfigFiles] + "\n" + ctr.Labels[labelEnvFiles]
		if len(project.Members) == 0 {
			source = from
			project.WorkingDir = ctr.Labels[labelWorkingDir]
			project.ConfigFiles = labelPaths(project.WorkingDir, ctr.Labels[labelConfigFiles])
			project.EnvFiles = labelPaths(project.WorkingDir, ctr.Labels[labelEnvFiles])
		} else if from != source {
			project.Mixed = true
		}
		project.Members = append(project.Members, member)
	}
	sort.Slice(project.Members, func(i, j int) bool { return project.Members[i].Name < project.Members[j].Name })
	return project, nil
}

func labelPaths(workingDir, raw string) []string {
	var paths []string
	for _, p := range strings.Split(raw, ",") {
		if p = strings.TrimSpace(p); p == "" {
			continue
		}
		if !path.IsAbs(p) {
			p = path.Join(workingDir, p)
		}
		paths = append(paths, path.Clean(p))
	}
	return paths
}

// dependencies reads "db:service_healthy:false,cache:service_started:false".
func dependencies(raw string) []string {
	var services []string
	for _, part := range strings.Split(raw, ",") {
		if service, _, _ := strings.Cut(part, ":"); service != "" {
			services = append(services, service)
		}
	}
	return services
}

// inStartOrder puts a service after the ones it depends on.
func inStartOrder(members []composeMember) []composeMember {
	byService := map[string][]composeMember{}
	for _, m := range members {
		byService[m.Service] = append(byService[m.Service], m)
	}
	var ordered []composeMember
	done := map[string]bool{}
	var visit func(m composeMember)
	visit = func(m composeMember) {
		if done[m.ID] {
			return
		}
		done[m.ID] = true
		for _, service := range m.DependsOn {
			for _, dependency := range byService[service] {
				visit(dependency)
			}
		}
		ordered = append(ordered, m)
	}
	for _, m := range members {
		visit(m)
	}
	return ordered
}

// checkComposeYAML accepts only text that is a Compose file. It also keeps
// DockLog from showing any other file that a container label points to.
func checkComposeYAML(raw string) error {
	var doc struct {
		Services map[string]any `yaml:"services"`
		Include  []any          `yaml:"include"`
	}
	if err := yaml.Unmarshal([]byte(raw), &doc); err != nil {
		// The message of the parser can quote the file.
		if line := regexp.MustCompile(`line \d+`).FindString(err.Error()); line != "" {
			return fmt.Errorf("This is not valid YAML. Check %s.", line)
		}
		return fmt.Errorf("This is not a Compose file.")
	}
	if len(doc.Services) == 0 && len(doc.Include) == 0 {
		return fmt.Errorf("A Compose file needs at least one entry under \"services\".")
	}
	return nil
}

// unsafeMounts are directories whose files the helper container needs itself.
var unsafeMounts = []string{"/", "/bin", "/dev", "/etc", "/lib", "/lib64", "/proc", "/run", "/sbin", "/sys", "/tmp", "/usr",
	"/usr/bin", "/usr/lib", "/usr/libexec", "/usr/local", "/usr/local/bin", "/usr/local/lib", "/usr/sbin", "/var", "/var/run"}

// fileProblem says why the files of a project cannot be opened, or "".
func (p composeProject) fileProblem() string {
	switch {
	case p.Hidden:
		return "This project also has containers that DockLog does not manage, such as DockLog itself. Change its Compose file on the server."
	case p.Mixed:
		return "The containers of this project were started from different Compose files. Change them on the server."
	case p.WorkingDir == "" || len(p.ConfigFiles) == 0:
		return "The containers do not say where their Compose file is."
	}
	for _, file := range p.ConfigFiles {
		if ext := path.Ext(file); ext != ".yml" && ext != ".yaml" {
			return "The containers do not name a .yml or .yaml file."
		}
	}
	for _, dir := range p.dirs() {
		if !path.IsAbs(dir) || slices.Contains(unsafeMounts, dir) {
			return "DockLog does not open Compose files in the directory " + dir + "."
		}
	}
	return ""
}

// dirs lists the directories on the host that hold the files of the project.
func (p composeProject) dirs() []string {
	dirs := []string{path.Clean(p.WorkingDir)}
	for _, file := range slices.Concat(p.ConfigFiles, p.EnvFiles) {
		if dir := path.Dir(file); !slices.Contains(dirs, dir) {
			dirs = append(dirs, dir)
		}
	}
	return dirs
}

// composeArgs are the options of "docker compose" that select the project.
func (p composeProject) composeArgs() []string {
	args := []string{"-p", p.Name, "--project-directory", p.WorkingDir}
	for _, file := range p.ConfigFiles {
		args = append(args, "-f", file)
	}
	for _, file := range p.EnvFiles {
		args = append(args, "--env-file", file)
	}
	return args
}

// describeProject writes a Compose file from the settings of the containers, for
// users who may not open the real one. It follows the rules of the container
// page: values of variables and commands show only to those who may see them.
func describeProject(ctx context.Context, cli *client.Client, members []composeMember, showValues, showCommands bool) (string, error) {
	services, networks, volumes := map[string]any{}, map[string]any{}, map[string]any{}
	external := map[string]any{"external": true}

	for _, member := range members {
		res, err := cli.ContainerInspect(ctx, member.ID, client.ContainerInspectOptions{})
		if err != nil || res.Container.Config == nil {
			continue
		}
		ctr, cfg := res.Container, res.Container.Config
		service := map[string]any{"image": cfg.Image, "container_name": member.Name}
		if showCommands && len(cfg.Cmd) > 0 {
			service["command"] = cfg.Cmd
		}
		if len(cfg.Env) > 0 {
			env := slices.Clone(cfg.Env)
			if !showValues {
				for i, item := range env {
					key, _, _ := strings.Cut(item, "=")
					env[i] = key + "=" + maskedValue
				}
			}
			sort.Strings(env)
			service["environment"] = env
		}
		if ctr.HostConfig != nil {
			switch policy := ctr.HostConfig.RestartPolicy; {
			case policy.Name == "" || policy.Name == container.RestartPolicyDisabled:
			case policy.MaximumRetryCount > 0:
				service["restart"] = fmt.Sprintf("%s:%d", policy.Name, policy.MaximumRetryCount)
			default:
				service["restart"] = string(policy.Name)
			}
			var ports []string
			for port, bindings := range ctr.HostConfig.PortBindings {
				for _, binding := range bindings {
					published := binding.HostPort + ":" + port.String()
					if binding.HostIP.IsValid() && !binding.HostIP.IsUnspecified() {
						ip := binding.HostIP.String()
						if binding.HostIP.Is6() {
							ip = "[" + ip + "]"
						}
						published = ip + ":" + published
					}
					ports = append(ports, strings.TrimSuffix(published, "/tcp"))
				}
			}
			if len(ports) > 0 {
				sort.Strings(ports)
				service["ports"] = ports
			}
		}
		var mounts []string
		for _, m := range ctr.Mounts {
			from := m.Source
			if m.Type == mount.TypeVolume {
				from = m.Name
				volumes[m.Name] = external
			}
			if from == "" || m.Destination == "" {
				continue
			}
			entry := from + ":" + m.Destination
			if !m.RW {
				entry += ":ro"
			}
			mounts = append(mounts, entry)
		}
		if len(mounts) > 0 {
			sort.Strings(mounts)
			service["volumes"] = mounts
		}
		if ctr.NetworkSettings != nil {
			var names []string
			for name := range ctr.NetworkSettings.Networks {
				if name != "bridge" && name != "host" && name != "none" {
					names = append(names, name)
					networks[name] = external
				}
			}
			if len(names) > 0 {
				sort.Strings(names)
				service["networks"] = names
			}
		}
		name := member.Service
		if _, taken := services[name]; name == "" || taken {
			name = member.Name
		}
		services[name] = service
	}
	if len(services) == 0 {
		return "", fmt.Errorf("no container could be read")
	}
	doc := map[string]any{"services": services}
	if len(networks) > 0 {
		doc["networks"] = networks
	}
	if len(volumes) > 0 {
		doc["volumes"] = volumes
	}
	out, err := yaml.Marshal(doc)
	return string(out), err
}

// updateMember pulls the image of a container and, if it is a newer one,
// replaces the container. It reports whether it did.
func updateMember(ctx context.Context, cli *client.Client, id string, hideEvents func(id string)) (bool, error) {
	found, err := cli.ContainerInspect(ctx, id, client.ContainerInspectOptions{})
	if err != nil {
		return false, err
	}
	ctr := found.Container
	if ctr.Config == nil || ctr.Config.Image == "" {
		return false, fmt.Errorf("the image is not known")
	}
	if ctr.HostConfig != nil && ctr.HostConfig.AutoRemove {
		return false, dockerutil.ErrAutoRemove
	}
	reader, err := cli.ImagePull(ctx, ctr.Config.Image, client.ImagePullOptions{RegistryAuth: registries.AuthFor(ctr.Config.Image)})
	if err != nil {
		return false, fmt.Errorf("pull %s: %w", ctr.Config.Image, err)
	}
	err = reader.Wait(ctx)
	reader.Close()
	if err != nil {
		return false, fmt.Errorf("pull %s: %w", ctr.Config.Image, err)
	}
	if image, err := cli.ImageInspect(ctx, ctr.Config.Image); err == nil && image.ID == ctr.Image {
		return false, nil
	}
	hideEvents(ctr.ID)
	_, err = dockerutil.RecreateContainer(ctx, cli, ctr, dockerutil.RecreateOptions{OnCreate: hideEvents})
	return err == nil, err
}
