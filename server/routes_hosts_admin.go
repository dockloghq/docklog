package server

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"docklog/config"
	"docklog/hosts"
	"docklog/models"

	"github.com/labstack/echo/v4"
)

// hostTestTimeout is how long a connection test may take in all.
const hostTestTimeout = 10 * time.Second

type hostForm struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	URL    string `json:"url"`
	Secret string `json:"secret"`
}

// registerHostAdminRoutes lets administrators change the hosts. Whoever can do
// that decides where every user's requests go, so it needs a real sign-in here.
func (s *Server) registerHostAdminRoutes(r *echo.Group, list *hosts.List) {
	admin := r.Group("/admin/hosts", s.adminMiddleware(), func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if config.AuthDisabled {
				return jsonError(http.StatusForbidden, "Hosts can be changed only when sign-in is turned on. Use DOCKLOG_HOSTS instead.")
			}
			if requestClaims(c).TokenType == hosts.TokenType {
				return jsonError(http.StatusForbidden, "Change the hosts on the main DockLog.")
			}
			return next(c)
		}
	})

	admin.GET("", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]any{"local": hosts.LocalName(), "hosts": list.Entries()})
	})

	save := func(c echo.Context, id int, action string) error {
		var form hostForm
		if err := c.Bind(&form); err != nil {
			return jsonError(http.StatusBadRequest, "The request could not be read.")
		}
		host, err := list.Save(id, form.Name, form.URL, form.Secret)
		if err != nil {
			return hostError(err)
		}
		s.auditRequest(c, action, "Host:"+host.Name, "Success", "Address "+host.URL.String())
		return c.JSON(http.StatusOK, map[string]string{"name": host.Name})
	}
	admin.POST("", func(c echo.Context) error { return save(c, 0, "HOST_CREATE") })
	admin.PUT("/:id", func(c echo.Context) error {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			return hostError(hosts.ErrNotFound)
		}
		return save(c, id, "HOST_UPDATE")
	})

	admin.DELETE("/:id", func(c echo.Context) error {
		id, _ := strconv.Atoi(c.Param("id"))
		name, err := list.Remove(id)
		if err != nil {
			return hostError(err)
		}
		s.auditRequest(c, "HOST_DELETE", "Host:"+name, "Success", "Removed from DockLog")
		return c.NoContent(http.StatusNoContent)
	})

	// Tests the values of the form, or with only a name the host in use.
	admin.POST("/test", func(c echo.Context) error {
		var form hostForm
		if err := c.Bind(&form); err != nil {
			return jsonError(http.StatusBadRequest, "The request could not be read.")
		}
		host, known := list.Find(form.Name)
		if form.URL != "" {
			var err error
			if host, err = list.Draft(form.ID, form.Name, form.URL, form.Secret); err != nil {
				return hostError(err)
			}
		} else if !known {
			return hostError(hosts.ErrNotFound)
		}
		return c.JSON(http.StatusOK, testHost(c.Request().Context(), host, requestClaims(c)))
	})
}

func hostError(err error) error {
	status := http.StatusBadRequest
	if errors.Is(err, hosts.ErrNotFound) {
		status = http.StatusNotFound
	} else if errors.Is(err, hosts.ErrStorage) {
		status = http.StatusInternalServerError
	}
	return jsonError(status, err.Error())
}

type hostTest struct {
	OK      bool            `json:"ok"`
	Error   string          `json:"error,omitempty"`
	Warning string          `json:"warning,omitempty"`
	Version string          `json:"version,omitempty"`
	Allowed map[string]bool `json:"allowed,omitempty"`
}

// testHost finds out whether another DockLog answers and accepts the secret. It
// names what is wrong, but passes on nothing else that the address answers.
func testHost(ctx context.Context, host hosts.Host, user *models.UserClaims) hostTest {
	ctx, cancel := context.WithTimeout(ctx, hostTestTimeout)
	defer cancel()

	// The public settings come first, so that only a DockLog is sent a token.
	var about struct {
		Version         string `json:"version"`
		AllowStart      *bool  `json:"allow_start"`
		AllowStop       bool   `json:"allow_stop"`
		AllowRestart    bool   `json:"allow_restart"`
		AllowDelete     bool   `json:"allow_delete"`
		AllowShell      bool   `json:"allow_shell"`
		RuntimeMode     string `json:"runtime_mode"`
		DockerAvailable bool   `json:"docker_available"`
	}
	response, err := askHost(ctx, host, "config", "", &about)
	if err != nil {
		return hostTest{Error: connectionProblem(err, host.URL)}
	}
	if place, err := response.Location(); err == nil && response.StatusCode/100 == 3 {
		return hostTest{Error: "The address redirects to " + place.Scheme + "://" + place.Host + ". Enter the address it leads to."}
	}
	if response.StatusCode != http.StatusOK || about.Version == "" || about.AllowStart == nil {
		return hostTest{Error: "Something answers at this address, but it is not DockLog. Check the port."}
	}

	result := hostTest{Version: about.Version, Allowed: map[string]bool{
		"start": *about.AllowStart, "stop": about.AllowStop, "restart": about.AllowRestart, "delete": about.AllowDelete, "shell": about.AllowShell,
	}}
	token, err := host.Token(user)
	if err != nil {
		result.Error = "The test could not be signed."
		return result
	}
	var me struct {
		Username string `json:"username"`
	}
	response, err = askHost(ctx, host, "user/me", token, &me)
	switch {
	case err != nil:
		result.Error = connectionProblem(err, host.URL)
	case response.StatusCode == http.StatusUnauthorized:
		result.Error = "DockLog answers there, but does not accept the secret. Check that DOCKLOG_AGENT_SECRET on that server is the same, and that it runs DockLog 1.2.0 or newer."
		if sent, err := http.ParseTime(response.Header.Get("Date")); err == nil && time.Since(sent).Abs() > time.Minute {
			result.Error = "DockLog answers there, but the clocks of the two servers differ by " + time.Since(sent).Abs().Round(time.Second).String() + ". Set the right time on both."
		}
	case response.StatusCode != http.StatusOK || me.Username == "":
		result.Error = "DockLog answers there, but refused the test (status " + strconv.Itoa(response.StatusCode) + ")."
	default:
		result.OK = true
		if !about.DockerAvailable && about.RuntimeMode != "kubernetes" {
			result.Warning = "DockLog on that server cannot reach Docker. Check that /var/run/docker.sock is mounted there."
		}
	}
	return result
}

// askHost reads a JSON answer into target. An answer that is not JSON leaves
// target as it is.
func askHost(ctx context.Context, host hosts.Host, path, token string, target any) (*http.Response, error) {
	return callHost(ctx, host, http.MethodGet, path, token, nil, target)
}

// callHost sends body as JSON unless it is nil, and reads the answer into target.
func callHost(ctx context.Context, host hosts.Host, method, path, token string, body, target any) (*http.Response, error) {
	var content io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		content = bytes.NewReader(data)
	}
	request, err := http.NewRequestWithContext(ctx, method, host.URL.JoinPath("api", path).String(), content)
	if err != nil {
		return nil, err
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	client := http.Client{Transport: hostTransport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	_ = json.NewDecoder(io.LimitReader(response.Body, 16<<20)).Decode(target)
	return response, nil
}

func connectionProblem(err error, address *url.URL) string {
	name := address.Hostname()
	if ip := net.ParseIP(name); name == "localhost" || (ip != nil && ip.IsLoopback()) {
		return "Nothing usable answers there. In a container, " + name + " means DockLog itself, so enter the other server's own address."
	}
	var dns *net.DNSError
	var certificate *tls.CertificateVerificationError
	var record tls.RecordHeaderError
	var timeout net.Error
	switch {
	case errors.As(err, &dns):
		return "The name " + name + " cannot be found. Try the IP address."
	case errors.As(err, &certificate):
		return "The HTTPS certificate of this address is not trusted."
	case errors.As(err, &record):
		return "This address does not speak HTTPS. Try http://."
	case errors.As(err, &timeout) && timeout.Timeout():
		return "No answer. Check that the server is on, and that its firewall lets this server in."
	}
	return "The connection was refused. Check that the agent runs there and that the port is right."
}
