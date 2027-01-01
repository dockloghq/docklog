package server

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"docklog/audit"
	"docklog/config"
	"docklog/middleware"

	"github.com/labstack/echo/v4"
	"github.com/moby/moby/client"
)

// composeActions maps each action to the permissions it needs, the same ones as
// for a single container.
var composeActions = map[string][]string{
	"start":         {"start"},
	"stop":          {"stop"},
	"restart":       {"restart"},
	"remove":        {"remove"},
	"deploy_latest": {"start", "remove"},
}

// composeFilesDenied says why a user may not open, change or deploy Compose
// files, or "". Whoever can deploy a file can mount any folder of the server, so
// this is full access to it: only for administrators who hold every action
// permission, on servers that turned it on, and never without a sign-in.
func composeFilesDenied(c echo.Context) string {
	claims := requestClaims(c)
	switch {
	case !config.AllowCompose:
		return "Compose files are turned off on this server. Set ALLOW_COMPOSE=true to turn them on."
	case config.AuthDisabled:
		return "Compose files can be opened only when sign-in is turned on."
	case claims == nil || !claims.IsAdmin:
		return "Only administrators can open Compose files."
	}
	if _, err := exec.LookPath("docker"); err != nil {
		return "This DockLog has no Docker Compose. Use the normal image instead of the one whose tag ends in \"-agent\"."
	}
	if actionDenied(claims, "start", "stop", "restart", "remove") != "" {
		return "Compose files need the start, stop, restart and delete permissions, for your account and on this server."
	}
	return ""
}

func composeResource(c echo.Context) string { return "compose:" + c.Param("project") }

func (s *Server) requireComposeFiles(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		if reason := composeFilesDenied(c); reason != "" {
			s.auditRequest(c, "compose_file", composeResource(c), "Forbidden", reason)
			return jsonError(http.StatusForbidden, reason)
		}
		return next(c)
	}
}

// composeBusy holds the projects that are being changed.
var composeBusy sync.Map

func oneAtATime(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		name := c.Param("project")
		if _, busy := composeBusy.LoadOrStore(name, true); busy {
			return jsonError(http.StatusConflict, "This project is being changed already. Try again when that is done.")
		}
		defer composeBusy.Delete(name)
		return next(c)
	}
}

func (s *Server) registerComposeRoutes(r *echo.Group) {
	runner := composeRunner{cli: s.deps.Docker}

	r.GET("/compose", func(c echo.Context) error {
		denied := composeFilesDenied(c)
		stacks := []string{}
		if denied == "" {
			stacks = ownStacks()
		}
		return c.JSON(http.StatusOK, map[string]any{"can_edit": denied == "", "reason": denied, "stacks": stacks})
	})

	r.GET("/compose/:project", s.showCompose(runner))
	r.POST("/compose/:project/action", s.composeAction, oneAtATime)
	r.POST("/compose/:project", s.createStack(runner), s.requireComposeFiles, oneAtATime)
	r.PUT("/compose/:project", s.changeCompose(runner), s.requireComposeFiles, oneAtATime)
	r.DELETE("/compose/:project", s.deleteStack(runner), s.requireComposeFiles, oneAtATime)
}

func (s *Server) openProject(c echo.Context) (composeProject, error) {
	project, err := findComposeProject(c.Request().Context(), s.deps.Docker, scopeOf(requestClaims(c)), c.Param("project"))
	if err != nil {
		log.Printf("Could not list containers: %v", err)
		return project, jsonError(http.StatusServiceUnavailable, dockerNoAnswer)
	}
	return project, nil
}

// composeFiles finds the files of a project: those of a stack that was made in
// DockLog, or else those that the containers name.
func (s *Server) composeFiles(c echo.Context, runner composeRunner) (project composeProject, own bool, err error) {
	if project, err = s.openProject(c); err != nil {
		return project, false, err
	}
	if composeProjectName.MatchString(project.Name) && hasOwnStack(project.Name) {
		stack, err := runner.ownStackOnHost(c.Request().Context(), project.Name)
		if err != nil {
			return project, false, jsonError(http.StatusConflict, err.Error())
		}
		// Another project on this server can have the same name.
		if len(project.Members) == 0 && !project.Hidden || slices.Equal(project.ConfigFiles, stack.ConfigFiles) {
			stack.Members, stack.Hidden, stack.Mixed = project.Members, project.Hidden, project.Mixed
			project, own = stack, true
		}
	}
	if len(project.Members) == 0 && !own {
		return project, false, jsonError(http.StatusNotFound, "Compose project not found.")
	}
	return project, own, nil
}

func (s *Server) showCompose(runner composeRunner) echo.HandlerFunc {
	return func(c echo.Context) error {
		claims := requestClaims(c)
		reason := composeFilesDenied(c)

		if reason == "" {
			project, own, err := s.composeFiles(c, runner)
			if err != nil {
				return err
			}
			if reason = project.fileProblem(); reason == "" {
				file := c.QueryParam("file")
				if file == "" {
					file = project.ConfigFiles[0]
				}
				if !slices.Contains(project.ConfigFiles, file) {
					return jsonError(http.StatusBadRequest, "This file does not belong to the project.")
				}
				content, err := runner.read(c.Request().Context(), file)
				if err == nil {
					s.auditRequest(c, "compose_open", composeResource(c), "Success", "Opened "+file)
					source := "host_file"
					if own {
						source = "managed"
					}
					return c.JSON(http.StatusOK, map[string]any{
						"project": project.Name, "source": source, "editable": true, "content": content, "version": fileVersion(content),
						"file": file, "files": project.ConfigFiles, "working_dir": project.WorkingDir,
					})
				}
				reason = err.Error()
			}
		}

		// Without the file, show what the containers themselves say.
		project, err := s.openProject(c)
		if err != nil {
			return err
		}
		if len(project.Members) == 0 {
			return jsonError(http.StatusNotFound, "Compose project not found.")
		}
		showValues := middleware.ContainerActionEnvAllowed("shell") && claims != nil && (claims.IsAdmin || claims.CanShell)
		content, err := describeProject(c.Request().Context(), s.deps.Docker, project.Members, showValues, canSeeCommands(claims))
		if err != nil {
			return jsonError(http.StatusBadGateway, "The containers of this project could not be read.")
		}
		return c.JSON(http.StatusOK, map[string]any{
			"project": project.Name, "source": "reconstructed", "editable": false, "reason": reason, "content": content,
			"file": "", "files": project.ConfigFiles, "working_dir": project.WorkingDir,
		})
	}
}

func (s *Server) composeAction(c echo.Context) error {
	action := c.FormValue("action")
	permissions, known := composeActions[action]
	if !known {
		return jsonError(http.StatusBadRequest, "Invalid action specified.")
	}
	if reason := actionDenied(requestClaims(c), permissions...); reason != "" {
		s.auditRequest(c, action, composeResource(c), "Forbidden", reason)
		return jsonError(http.StatusForbidden, reason)
	}
	project, err := s.openProject(c)
	if err != nil {
		return err
	}
	if len(project.Members) == 0 {
		return jsonError(http.StatusNotFound, "Compose project not found.")
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(c.Request().Context()), composeDeployTime)
	defer cancel()
	cli := s.deps.Docker
	if action == "deploy_latest" {
		if err := refuseSharedNetwork(ctx, cli, project.Members); err != nil {
			return err
		}
	}

	members := inStartOrder(project.Members)
	if action == "stop" || action == "remove" {
		slices.Reverse(members)
	}
	type failure struct {
		Name  string `json:"name"`
		Error string `json:"error"`
	}
	failed := []failure{}
	changed := 0
	for _, member := range members {
		hideEvents := func(id string, window time.Duration) {
			if action != "deploy_latest" {
				audit.SuppressContainerEvent(id, action, window)
				return
			}
			audit.SuppressContainerEvent(id, "restart", window)
			audit.SuppressContainerEvent(id, "remove", window)
		}
		did := true
		var err error
		if action != "deploy_latest" {
			hideEvents(member.ID, 2*time.Minute)
		}
		switch action {
		case "start":
			err = startContainer(ctx, cli, member.ID)
		case "stop":
			_, err = cli.ContainerStop(ctx, member.ID, client.ContainerStopOptions{})
		case "restart":
			_, err = cli.ContainerRestart(ctx, member.ID, client.ContainerRestartOptions{})
		case "remove":
			_, err = cli.ContainerRemove(ctx, member.ID, client.ContainerRemoveOptions{Force: true})
		case "deploy_latest":
			did, err = updateMember(ctx, cli, member.ID, func(id string) { hideEvents(id, 3*time.Minute) })
		}
		if err != nil {
			audit.AllowContainerEvent(member.ID, action)
			failed = append(failed, failure{member.Name, err.Error()})
			continue
		}
		if did {
			hideEvents(member.ID, 8*time.Second)
			changed++
		}
	}

	status := "Success"
	detail := containerActionDetail(action, s.auditActor(requestClaims(c)))
	if action == "deploy_latest" {
		detail = "Updated by " + s.auditActor(requestClaims(c)) + " via DockLog"
	}
	if len(failed) > 0 {
		status = "Error"
		names := make([]string, len(failed))
		for i, f := range failed {
			names[i] = f.Name
		}
		detail += ". Failed: " + strings.Join(names, ", ")
	}
	s.auditRequest(c, action, composeResource(c), status, detail)
	return c.JSON(http.StatusOK, map[string]any{
		"action": action, "changed": changed, "total": len(members), "failed": failed,
	})
}

// A container that shares the network of another one is tied to its id, and
// would not start again after the other one was replaced.
func refuseSharedNetwork(ctx context.Context, cli *client.Client, members []composeMember) error {
	for _, member := range members {
		found, err := cli.ContainerInspect(ctx, member.ID, client.ContainerInspectOptions{})
		if err == nil && found.Container.HostConfig != nil && found.Container.HostConfig.NetworkMode.IsContainer() {
			return jsonError(http.StatusConflict, member.Name+" shares the network of another container, so this project can be updated only with docker compose.")
		}
	}
	return nil
}

type composeForm struct {
	YAML    string `json:"yaml"`
	Deploy  bool   `json:"deploy"`
	File    string `json:"file"`
	Version string `json:"version"`
}

func bindCompose(c echo.Context) (composeForm, error) {
	var form composeForm
	c.Request().Body = http.MaxBytesReader(c.Response(), c.Request().Body, 4*maxComposeFile)
	if err := c.Bind(&form); err != nil {
		return form, jsonError(http.StatusBadRequest, "The request could not be read.")
	}
	if len(form.YAML) > maxComposeFile {
		return form, jsonError(http.StatusBadRequest, "The file is larger than 512 KB.")
	}
	if err := checkComposeYAML(form.YAML); err != nil {
		return form, jsonError(http.StatusBadRequest, err.Error())
	}
	return form, nil
}

func (s *Server) createStack(runner composeRunner) echo.HandlerFunc {
	return func(c echo.Context) error {
		name := c.Param("project")
		if !composeProjectName.MatchString(name) {
			return jsonError(http.StatusBadRequest, "A project name has 1 to 63 small letters, digits, - or _, and starts with a letter or digit.")
		}
		form, err := bindCompose(c)
		if err != nil {
			return err
		}
		project, err := s.openProject(c)
		if err != nil {
			return err
		}
		if hasOwnStack(name) || project.Hidden || len(project.Members) > 0 {
			return jsonError(http.StatusConflict, "There is already a project with this name.")
		}
		stack, err := runner.ownStackOnHost(c.Request().Context(), name)
		if err != nil {
			return jsonError(http.StatusConflict, err.Error())
		}

		file := ownStackFile(name)
		err = os.MkdirAll(filepath.Dir(file), 0o700)
		if err == nil {
			err = os.WriteFile(file, []byte(form.YAML), 0o600)
		}
		if err != nil {
			removeOwnStack(name)
			return jsonError(http.StatusInternalServerError, "DockLog could not write to "+stacksDir()+".")
		}
		run := runner.check
		if form.Deploy {
			run = runner.deploy
		}
		output, err := run(c.Request().Context(), stack)
		if err != nil && !(form.Deploy && startedDeploy(err)) {
			removeOwnStack(name)
		}
		return s.composeResult(c, "compose_create", file, form.Deploy, output, err)
	}
}

func (s *Server) changeCompose(runner composeRunner) echo.HandlerFunc {
	return func(c echo.Context) error {
		form, err := bindCompose(c)
		if err != nil {
			return err
		}
		project, _, err := s.composeFiles(c, runner)
		if err != nil {
			return err
		}
		if reason := project.fileProblem(); reason != "" {
			return jsonError(http.StatusConflict, reason)
		}
		if !slices.Contains(project.ConfigFiles, form.File) {
			return jsonError(http.StatusBadRequest, "This file does not belong to the project.")
		}
		output, err := runner.write(c.Request().Context(), project, form.File, form.YAML, form.Version, form.Deploy)
		return s.composeResult(c, "compose_change", form.File, form.Deploy, output, err)
	}
}

func (s *Server) deleteStack(runner composeRunner) echo.HandlerFunc {
	return func(c echo.Context) error {
		project, own, err := s.composeFiles(c, runner)
		if err != nil {
			return err
		}
		if !own {
			return jsonError(http.StatusConflict, "DockLog deletes only the files of stacks that were made in DockLog.")
		}
		if reason := project.fileProblem(); reason != "" {
			return jsonError(http.StatusConflict, reason)
		}
		if len(project.Members) > 0 {
			if output, err := runner.down(c.Request().Context(), project); err != nil {
				return s.composeResult(c, "compose_delete", project.ConfigFiles[0], false, output, err)
			}
		}
		kept := removeOwnStack(project.Name)
		s.auditRequest(c, "compose_delete", composeResource(c), "Success", "Deleted the stack and its Compose file")
		return c.JSON(http.StatusOK, map[string]any{"kept_data": kept})
	}
}

// removeOwnStack deletes the Compose file. It reports whether the folder stays,
// because the services keep data in it.
func removeOwnStack(name string) bool {
	_ = os.Remove(ownStackFile(name))
	return os.Remove(filepath.Dir(ownStackFile(name))) != nil
}

// startedDeploy reports whether the file was accepted and saved, and only
// starting the services failed.
func startedDeploy(err error) bool {
	var script scriptError
	return errors.Is(err, errTooSlow) || errors.As(err, &script) && script.Code == 46
}

func (s *Server) composeResult(c echo.Context, action, file string, deploy bool, output string, err error) error {
	resource := composeResource(c)
	if err == nil {
		detail := "Saved " + file
		if deploy {
			detail = "Saved and deployed " + file
		}
		s.auditRequest(c, action, resource, "Success", detail)
		return c.JSON(http.StatusOK, map[string]any{"deployed": deploy, "output": output})
	}

	// The text of a failed script can quote the file, so it stays out of the log.
	saved := deploy && startedDeploy(err)
	detail := "Failed. The file was not changed."
	if saved {
		detail = "Saved " + file + ", but the deploy failed"
	}
	s.auditRequest(c, action, resource, "Error", detail)

	status := http.StatusBadGateway
	var script scriptError
	if errors.As(err, &script) {
		status = http.StatusUnprocessableEntity
		if script.Code == 40 {
			status = http.StatusConflict
		}
	}
	return echo.NewHTTPError(status, map[string]any{"error": err.Error(), "saved": saved})
}
