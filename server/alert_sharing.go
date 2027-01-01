package server

import (
	"context"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"docklog/hosts"
	"docklog/models"

	"github.com/labstack/echo/v4"
)

const (
	alertSyncInterval = 15 * time.Second
	alertSyncTimeout  = 10 * time.Second
)

// alertSharing remembers how the last exchange with each host went.
type alertSharing struct {
	mu       sync.Mutex
	problems map[string]string
	// cleared holds the hosts that know that there are no rules for them.
	cleared map[string]bool
}

// shareAlertRules sends the rules for all hosts to the other hosts, and fetches
// the alerts from there. Only the main DockLog has the channels.
func (s *Server) shareAlertRules(r *echo.Group, others *hosts.List) {
	if s.deps.Alerts == nil {
		return
	}
	sharing := &alertSharing{problems: map[string]string{}, cleared: map[string]bool{}}
	admin := r.Group("/admin/alerts", s.adminMiddleware())

	// This is the side of the other host.
	admin.POST("/shared", func(c echo.Context) error {
		if requestClaims(c).TokenType != hosts.TokenType {
			return jsonError(http.StatusForbidden, "Only the main DockLog may do this.")
		}
		var request models.SharedAlertSync
		if err := c.Bind(&request); err != nil {
			return jsonError(http.StatusBadRequest, "The request could not be read.")
		}
		alerts, err := s.deps.Alerts.ApplyShared(request)
		if err != nil {
			return err
		}
		return c.JSON(http.StatusOK, map[string]any{"alerts": alerts})
	})

	admin.GET("/shared", func(c echo.Context) error {
		type problem struct {
			Host    string `json:"host"`
			Problem string `json:"problem"`
		}
		problems := []problem{}
		sharing.mu.Lock()
		for _, host := range others.All() {
			if text := sharing.problems[host.Name]; text != "" {
				problems = append(problems, problem{host.Name, text})
			}
		}
		sharing.mu.Unlock()
		return c.JSON(http.StatusOK, map[string]any{"from_main": s.deps.Alerts.SharedRules(), "problems": problems})
	})

	go func() {
		for range time.Tick(alertSyncInterval) {
			rules := s.deps.Alerts.RulesForAllHosts()
			var wait sync.WaitGroup
			for _, host := range others.All() {
				wait.Go(func() { s.syncAlerts(sharing, host, rules) })
			}
			wait.Wait()
		}
	}()
}

func (s *Server) syncAlerts(sharing *alertSharing, host hosts.Host, rules []models.SharedAlertRule) {
	sharing.mu.Lock()
	done := len(rules) == 0 && sharing.cleared[host.Name]
	sharing.mu.Unlock()
	if done {
		return
	}
	problem := s.exchangeAlerts(host, rules)
	sharing.mu.Lock()
	defer sharing.mu.Unlock()
	sharing.cleared[host.Name] = problem == "" && len(rules) == 0
	if len(rules) == 0 {
		problem = ""
	}
	if problem != "" && sharing.problems[host.Name] != problem {
		log.Printf("Alert rules for all hosts do not work on %s: %s", host.Name, problem)
	}
	sharing.problems[host.Name] = problem
}

// exchangeAlerts returns what went wrong, or "".
func (s *Server) exchangeAlerts(host hosts.Host, rules []models.SharedAlertRule) string {
	ctx, cancel := context.WithTimeout(context.Background(), alertSyncTimeout)
	defer cancel()
	after, err := s.deps.Alerts.SharedCursor(host.Name)
	if err != nil {
		return "the database could not be read"
	}
	token, err := host.Token(systemUser)
	if err != nil {
		return "it could not be asked"
	}
	var answer struct {
		Alerts []models.SharedAlert `json:"alerts"`
	}
	response, err := callHost(ctx, host, http.MethodPost, "admin/alerts/shared", token, models.SharedAlertSync{Rules: rules, After: after}, &answer)
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "it does not answer in time"
	case err != nil:
		return "it cannot be reached"
	case response.StatusCode == http.StatusUnauthorized:
		return "it refuses the shared secret"
	case response.StatusCode == http.StatusNotFound || response.StatusCode == http.StatusMethodNotAllowed:
		return "its DockLog is too old. Update it to the version of this one"
	case response.StatusCode != http.StatusOK:
		return "it answered with an error"
	}
	if err := s.deps.Alerts.ReceiveShared(host.Name, answer.Alerts); err != nil {
		return "the database could not be written"
	}
	return ""
}
