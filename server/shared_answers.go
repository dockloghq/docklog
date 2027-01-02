package server

import (
	"context"
	"net/http"
	"time"

	"docklog/containers"
	"docklog/k8s"
	"docklog/shared"

	"github.com/labstack/echo/v4"
	"github.com/moby/moby/api/types/swarm"
	"github.com/moby/moby/client"
)

// swarmAnswers shares what Docker says about the Swarm. Its pages ask again
// every 8 seconds, several questions at a time and for every user. Actions do
// not use this; they look at the service or node itself.
type swarmAnswers struct {
	info     *shared.Cache[string, swarm.Info]
	nodes    *shared.Cache[string, []swarm.Node]
	services *shared.Cache[string, []swarm.Service]
	tasks    *shared.Cache[string, []swarm.Task]
}

func newSwarmAnswers() swarmAnswers {
	const keep = 4 * time.Second
	return swarmAnswers{
		info:     shared.New[string, swarm.Info](keep),
		nodes:    shared.New[string, []swarm.Node](keep),
		services: shared.New[string, []swarm.Service](keep),
		tasks:    shared.New[string, []swarm.Task](keep),
	}
}

func (s *Server) swarmInfo(ctx context.Context) (swarm.Info, error) {
	return s.swarm.info.Get(ctx, "", func(ctx context.Context) (swarm.Info, error) {
		res, err := s.deps.Docker.Info(ctx, client.InfoOptions{})
		return res.Info.Swarm, err
	})
}

func (s *Server) swarmNodes(ctx context.Context) ([]swarm.Node, error) {
	return s.swarm.nodes.Get(ctx, "", func(ctx context.Context) ([]swarm.Node, error) {
		res, err := s.deps.Docker.NodeList(ctx, client.NodeListOptions{})
		return res.Items, err
	})
}

func (s *Server) swarmServices(ctx context.Context) ([]swarm.Service, error) {
	return s.swarm.services.Get(ctx, "", func(ctx context.Context) ([]swarm.Service, error) {
		res, err := s.deps.Docker.ServiceList(ctx, client.ServiceListOptions{Status: true})
		return res.Items, err
	})
}

func (s *Server) swarmTasks(ctx context.Context) ([]swarm.Task, error) {
	return s.swarm.tasks.Get(ctx, "", func(ctx context.Context) ([]swarm.Task, error) {
		res, err := s.deps.Docker.TaskList(ctx, client.TaskListOptions{})
		return res.Items, err
	})
}

func (s *Server) forgetAnswers() {
	s.swarm.info.Forget()
	s.swarm.nodes.Forget()
	s.swarm.services.Forget()
	s.swarm.tasks.Forget()
	containers.Changed()
	k8s.Forget()
}

// freshAfterChanges drops the shared answers when a request may have changed
// something, before its answer leaves: the page loads its lists again at once.
func (s *Server) freshAfterChanges(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		if method := c.Request().Method; method == http.MethodGet || method == http.MethodHead {
			return next(c)
		}
		c.Response().Before(s.forgetAnswers)
		defer s.forgetAnswers() // streamed answers start before the work is done
		return next(c)
	}
}
