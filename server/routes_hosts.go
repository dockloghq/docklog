package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
	"time"

	"docklog/config"
	"docklog/hosts"
	"docklog/middleware"
	"docklog/models"

	"github.com/labstack/echo/v4"
)

// forwarded lists what the main DockLog may ask another host. Users, sign-in
// and the list of hosts itself always stay on the main one.
var forwarded = []string{
	"config", "containers", "compose", "log-archive", "swarm", "system",
	"k8s", "namespaces", "pods", "deployments", "services", "hpas", "events",
	"admin/audit", "admin/alerts", "admin/notifications", "admin/registries",
}

func mayForward(path string) bool {
	for _, part := range strings.Split(path, "/") {
		if part == "." || part == ".." {
			return false
		}
	}
	for _, prefix := range forwarded {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			return true
		}
	}
	return false
}

// hostTransport gives up quickly on a host that is down, but lets a slow
// answer, such as an image pull, take its time.
var hostTransport = func() *http.Transport {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DialContext = (&net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}).DialContext
	return transport
}()

func (s *Server) registerHostRoutes(r *echo.Group, others *hosts.List) {
	s.registerHostAdminRoutes(r, others)

	r.GET("/hosts", func(c echo.Context) error {
		names := []string{hosts.LocalName()}
		for _, host := range others.All() {
			names = append(names, host.Name)
		}
		return c.JSON(http.StatusOK, map[string]any{"local": hosts.LocalName(), "hosts": names})
	})

	find := func(c echo.Context) (hosts.Host, error) {
		if host, ok := others.Find(c.Param("host")); ok {
			return host, nil
		}
		return hosts.Host{}, jsonError(http.StatusNotFound, "This host is not set up.")
	}

	r.Any("/hosts/:host/*", func(c echo.Context) error {
		host, err := find(c)
		if err != nil {
			return err
		}
		path, rest := hostPath(c, "/api/hosts/")
		if !mayForward(path) {
			return jsonError(http.StatusNotFound, "Not available for another host.")
		}
		return s.forward(c, host, requestClaims(c), "api", rest)
	})

	s.echo.GET("/ws/hosts/:host/*", func(c echo.Context) error {
		claims, err := middleware.AuthenticateWS(c)
		if err != nil {
			return middleware.WSAuthError(c, err)
		}
		host, err := find(c)
		if err != nil {
			return err
		}
		path, rest := hostPath(c, "/ws/hosts/")
		if !c.IsWebSocket() || strings.HasPrefix(path, "hosts") || strings.Contains(path, "..") {
			return jsonError(http.StatusNotFound, "Not available for another host.")
		}
		// The agent knows only the permissions it was sent when the stream
		// opened, so this side ends the stream when they change, or when the
		// host is removed or gets another address or secret.
		ctx, cancel := context.WithCancel(c.Request().Context())
		defer cancel()
		go cancelOnAccessChange(ctx, cancel, c, claims, func() bool {
			current, ok := others.Find(host.Name)
			return ok && current.Same(host)
		})
		c.SetRequest(c.Request().WithContext(ctx))
		return s.forward(c, host, claims, "ws", rest)
	})
}

// hostPath returns the part of the address after the host name, decoded for
// checks and as it was sent.
func hostPath(c echo.Context, prefix string) (decoded, raw string) {
	_, raw, _ = strings.Cut(strings.TrimPrefix(c.Request().URL.EscapedPath(), prefix), "/")
	decoded, err := url.PathUnescape(raw)
	if err != nil {
		return "", ""
	}
	return decoded, raw
}

func cancelOnAccessChange(ctx context.Context, cancel context.CancelFunc, c echo.Context, opened *models.UserClaims, hostKept func() bool) {
	if config.AuthDisabled {
		return
	}
	ticker := time.NewTicker(accessCheckInterval)
	defer ticker.Stop()
	for failures := 0; failures < 2; {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		if !hostKept() {
			break
		}
		if claims, err := middleware.AuthenticateWS(c); err == nil && claims.SamePermissions(opened) {
			failures = 0
		} else {
			failures++
		}
	}
	cancel()
}

func (s *Server) forward(c echo.Context, host hosts.Host, user *models.UserClaims, root, rest string) error {
	token, err := host.Token(user)
	if err != nil {
		return err
	}
	proxy := &httputil.ReverseProxy{
		Transport:     hostTransport,
		FlushInterval: -1,
		Rewrite: func(r *httputil.ProxyRequest) {
			query := r.In.URL.RawQuery
			r.Out.URL = host.URL.JoinPath(root, rest)
			r.Out.URL.RawQuery = query
			r.Out.Host = ""

			// Cookies, the user's own token and the browser's origin stay here.
			sent := r.Out.Header
			r.Out.Header = http.Header{}
			for _, name := range []string{"Accept", "Content-Type", "Connection", "Upgrade", "Sec-Websocket-Key", "Sec-Websocket-Version"} {
				if values := sent.Values(name); len(values) > 0 {
					r.Out.Header[name] = values
				}
			}
			if root == "ws" {
				r.Out.Header.Set("Sec-WebSocket-Protocol", "docklog-auth, "+token)
			} else {
				r.Out.Header.Set("Authorization", "Bearer "+token)
			}
		},
		ModifyResponse: func(response *http.Response) error {
			// These are set by this DockLog, for its own address.
			for _, name := range []string{"Set-Cookie", "Content-Security-Policy", "Strict-Transport-Security", "X-Frame-Options", "X-Content-Type-Options", "Referrer-Policy", "Permissions-Policy", "Vary"} {
				response.Header.Del(name)
			}
			// The browser would take a 401 for the end of the user's session here.
			if response.StatusCode == http.StatusUnauthorized {
				log.Printf("Host %s refused the request: check that its DOCKLOG_AGENT_SECRET is the same as here", host.Name)
				replaceBody(response, http.StatusBadGateway, "The host "+host.Name+" does not accept this DockLog. Check the shared secret and the clocks of both hosts.")
			}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			if errors.Is(err, context.Canceled) {
				return
			}
			log.Printf("Host %s: %v", host.Name, err)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadGateway)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "The host " + host.Name + " is not reachable.", "code": "HOST_UNREACHABLE"})
		},
	}
	proxy.ServeHTTP(c.Response(), c.Request())
	return nil
}

func replaceBody(response *http.Response, status int, message string) {
	response.Body.Close()
	body, _ := json.Marshal(map[string]string{"error": message, "code": "HOST_REFUSED"})
	response.StatusCode, response.Status = status, http.StatusText(status)
	response.Body = io.NopCloser(strings.NewReader(string(body)))
	response.ContentLength = int64(len(body))
	response.Header.Set("Content-Length", strconv.Itoa(len(body)))
	response.Header.Set("Content-Type", "application/json")
}
