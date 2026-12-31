package server

import (
	"context"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"docklog/access"
	"docklog/config"
	"docklog/containers"
	"docklog/db"
	"docklog/dockerutil"
	"docklog/middleware"
	"docklog/stats"

	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"
	"github.com/moby/moby/client"
)

func (s *Server) registerWebSocketRoutes() {
	cli := s.deps.Docker

	s.echo.GET("/ws/system-stats", func(c echo.Context) error {
		if !config.AuthDisabled {
			userClaims, err := middleware.AuthenticateWS(c)
			if err != nil {
				return middleware.WSAuthError(c, err)
			}
			if !canViewSystem(userClaims) {
				return c.JSON(http.StatusForbidden, map[string]string{"error": "System stats are not permitted for this account."})
			}
		}

		ws, err := middleware.UpgradeAuthenticatedWS(c)
		if err != nil {
			return err
		}
		defer ws.Close()
		defer closeOnAccessLoss(c, ws, canViewSystem)()

		stats.RegisterSystemStatsSubscriber()
		defer stats.UnregisterSystemStatsSubscriber()

		wsCtx, cancelWS := context.WithCancel(c.Request().Context())
		defer cancelWS()
		go func() {
			for {
				if _, _, err := ws.ReadMessage(); err != nil {
					cancelWS()
					return
				}
			}
		}()

		var lastSentSeq uint64
		if data, seq, ok := stats.LatestSystemStatsWithSeq(); ok {
			if err := ws.WriteJSON(data); err != nil {
				return nil
			}
			lastSentSeq = seq
		} else if data, ok := stats.LatestSystemStats(); ok {
			if err := ws.WriteJSON(data); err != nil {
				return nil
			}
			_, lastSentSeq, _ = stats.LatestSystemStatsWithSeq()
		}

		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				data, seq, ok := stats.LatestSystemStatsWithSeq()
				if ok && seq != lastSentSeq {
					if err := ws.WriteJSON(data); err != nil {
						return nil
					}
					lastSentSeq = seq
				}
			case <-wsCtx.Done():
				return nil
			}
		}
	})

	s.echo.GET("/ws/containers-stats", func(c echo.Context) error {
		userClaims, err := middleware.AuthenticateWS(c)
		if err != nil {
			return middleware.WSAuthError(c, err)
		}

		ws, err := middleware.UpgradeAuthenticatedWS(c)
		if err != nil {
			return err
		}
		defer ws.Close()
		defer closeOnAccessLoss(c, ws, sameScope(userClaims))()

		stats.RegisterFleetStatsSubscriber()
		defer stats.UnregisterFleetStatsSubscriber()

		wsCtx, cancelWS := context.WithCancel(c.Request().Context())
		defer cancelWS()
		go func() {
			for {
				if _, _, err := ws.ReadMessage(); err != nil {
					cancelWS()
					return
				}
			}
		}()

		isAdmin := config.AuthDisabled || (userClaims != nil && userClaims.IsAdmin)
		var patterns []string
		if !isAdmin && userClaims != nil {
			patterns = access.GetAuthorizedPatterns(userClaims.ID)
		}

		filterForUser := func(raw map[string]stats.FleetContainerStat) map[string]stats.FleetContainerStat {
			if isAdmin {
				return raw
			}
			allowed := make(map[string]bool)
			if cli != nil {
				if res, err := cli.ContainerList(wsCtx, client.ContainerListOptions{}); err == nil {
				for _, ctr := range dockerutil.ExtractContainers(res) {
					name := ""
					if names, _ := ctr["Names"].([]interface{}); len(names) > 0 {
						name = strings.TrimPrefix(names[0].(string), "/")
					}
					image, _ := ctr["Image"].(string)
					if containers.IsExcludedContainer(name, image) {
						continue
					}
					id, _ := ctr["ID"].(string)
					if id == "" {
						id, _ = ctr["Id"].(string)
					}
					if id == "" {
						continue
					}
					for _, p := range patterns {
						if matched, _ := regexp.MatchString(p, name); matched {
							allowed[id] = true
							if len(id) > 12 {
								allowed[id[:12]] = true
							}
							break
						}
					}
				}
			}
			}
			out := make(map[string]stats.FleetContainerStat)
			for k, v := range raw {
				if allowed[k] {
					out[k] = v
				}
			}
			return out
		}

		var lastSentSeq uint64
		if raw, seq, ok := stats.LatestFleetStatsWithSeq(); ok {
			if err := ws.WriteJSON(filterForUser(raw)); err != nil {
				return nil
			}
			lastSentSeq = seq
		}

		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				raw, seq, ok := stats.LatestFleetStatsWithSeq()
				if ok && seq != lastSentSeq {
					if err := ws.WriteJSON(filterForUser(raw)); err != nil {
						return nil
					}
					lastSentSeq = seq
				}
			case <-wsCtx.Done():
				return nil
			}
		}
	})

	s.echo.GET("/ws/events", func(c echo.Context) error {
		userClaims, err := middleware.AuthenticateWS(c)
		if err != nil {
			return middleware.WSAuthError(c, err)
		}
		if cli == nil {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{"error": "Docker daemon is not available."})
		}

		ws, err := middleware.UpgradeAuthenticatedWS(c)
		if err != nil {
			return err
		}
		defer ws.Close()
		defer closeOnAccessLoss(c, ws, sameScope(userClaims))()

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		go func() {
			for {
				if _, _, err := ws.ReadMessage(); err != nil {
					cancel()
					return
				}
			}
		}()

		result := cli.Events(ctx, client.EventsListOptions{})

		for {
			select {
			case msg, ok := <-result.Messages:
				if !ok {
					return nil
				}
				if !userClaims.IsAdmin {
					containerName := msg.Actor.Attributes["name"]
					if containerName == "" {
						continue
					}
					patterns := access.GetAuthorizedPatterns(userClaims.ID)
					authorized := false
					for _, p := range patterns {
						if matched, _ := regexp.MatchString(p, containerName); matched {
							authorized = true
							break
						}
					}
					if !authorized {
						continue
					}
				}

				// Docker puts the command line in exec events ("exec_start: sh -c ...").
				if !canSeeCommands(userClaims) && strings.HasPrefix(string(msg.Action), "exec_") {
					continue
				}

				if err := ws.WriteJSON(msg); err != nil {
					return nil
				}
			case <-result.Err:
				return nil
			case <-ctx.Done():
				return nil
			}
		}
	})

	s.echo.GET("/ws/logs/:id", func(c echo.Context) error {
		id := c.Param("id")

		userClaims, err := middleware.AuthenticateWS(c)
		if err != nil {
			return middleware.WSAuthError(c, err)
		}
		if cli == nil {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{"error": "Docker daemon is not available."})
		}

		container, err := cli.ContainerInspect(context.Background(), id, client.ContainerInspectOptions{})
		if err != nil {
			return c.NoContent(http.StatusNotFound)
		}
		wsLogsImage := ""
		if container.Container.Config != nil {
			wsLogsImage = container.Container.Config.Image
		}
		if containers.InspectContainerExcluded(container.Container.Name, wsLogsImage) {
			return c.NoContent(http.StatusNotFound)
		}
		containerName := strings.TrimPrefix(container.Container.Name, "/")

		if !userClaims.IsAdmin {
			patterns := access.GetAuthorizedPatterns(userClaims.ID)
			authorized := false
			for _, p := range patterns {
				if matched, _ := regexp.MatchString(p, containerName); matched {
					authorized = true
					break
				}
			}
			if !authorized {
				return c.JSON(http.StatusForbidden, map[string]string{"error": "Access Denied: You do not have permission to view logs for this resource."})
			}
		}

		ws, err := middleware.UpgradeAuthenticatedWS(c)
		if err != nil {
			return err
		}
		defer ws.Close()
		defer closeOnAccessLoss(c, ws, canSeeResource(containerName))()

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		go func() {
			for {
				if _, _, err := ws.ReadMessage(); err != nil {
					cancel()
					return
				}
			}
		}()

		tailLimit := "100"
		if customTail := c.QueryParam("tail"); customTail != "" {
			if num, err := strconv.Atoi(customTail); err == nil && num > 0 && num <= 2000 {
				tailLimit = customTail
			}
		} else {
			cfg := readLogcConfig()
			if cfg.DefaultTail != "" {
				tailLimit = cfg.DefaultTail
			}
		}

		out, err := cli.ContainerLogs(ctx, id, client.ContainerLogsOptions{
			ShowStdout: true,
			ShowStderr: true,
			Follow:     true,
			Tail:       tailLimit,
			Timestamps: true,
		})
		if err != nil {
			return err
		}
		defer out.Close()

		isTty := container.Container.Config != nil && container.Container.Config.Tty
		_ = dockerutil.StreamLogs(out, isTty, func(payload []byte) error {
			return ws.WriteMessage(websocket.TextMessage, payload)
		})
		return nil
	})

	s.echo.GET("/ws/containers/:id/stats", func(c echo.Context) error {
		id := c.Param("id")

		userClaims, err := middleware.AuthenticateWS(c)
		if err != nil {
			return middleware.WSAuthError(c, err)
		}
		if cli == nil {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{"error": "Docker daemon is not available."})
		}

		container, err := cli.ContainerInspect(context.Background(), id, client.ContainerInspectOptions{})
		if err != nil {
			return c.NoContent(http.StatusNotFound)
		}
		statsImage := ""
		if container.Container.Config != nil {
			statsImage = container.Container.Config.Image
		}
		if containers.InspectContainerExcluded(container.Container.Name, statsImage) {
			return c.NoContent(http.StatusNotFound)
		}
		containerName := strings.TrimPrefix(container.Container.Name, "/")

		if !userClaims.IsAdmin {
			patterns := access.GetAuthorizedPatterns(userClaims.ID)
			authorized := false
			for _, p := range patterns {
				if matched, _ := regexp.MatchString(p, containerName); matched {
					authorized = true
					break
				}
			}
			if !authorized {
				return c.JSON(http.StatusForbidden, map[string]string{"error": "Access Denied"})
			}
		}

		longID := container.Container.ID
		if longID == "" {
			longID = id
		}
		shortID := longID
		if len(shortID) > 12 {
			shortID = shortID[:12]
		}

		ws, err := middleware.UpgradeAuthenticatedWS(c)
		if err != nil {
			return err
		}
		defer ws.Close()
		defer closeOnAccessLoss(c, ws, canSeeResource(containerName))()

		wsCtx, cancelWS := context.WithCancel(c.Request().Context())
		defer cancelWS()
		go func() {
			for {
				if _, _, err := ws.ReadMessage(); err != nil {
					cancelWS()
					return
				}
			}
		}()

		var memoryLimit int64
		var assignedCores float64
		if container.Container.HostConfig != nil {
			memoryLimit = container.Container.HostConfig.Memory
			if container.Container.HostConfig.NanoCPUs > 0 {
				assignedCores = float64(container.Container.HostConfig.NanoCPUs) / 1e9
			} else if container.Container.HostConfig.CPUQuota > 0 {
				period := container.Container.HostConfig.CPUPeriod
				if period <= 0 {
					period = 100000
				}
				assignedCores = float64(container.Container.HostConfig.CPUQuota) / float64(period)
			}
		}
		if sysData, ok := stats.LatestSystemStats(); ok {
			if memoryLimit <= 0 {
				switch v := sysData["total_memory"].(type) {
				case uint64:
					memoryLimit = int64(v)
				case int64:
					memoryLimit = v
				}
			}
			if assignedCores <= 0 {
				if cores, ok := sysData["cores"].(int); ok && cores > 0 {
					assignedCores = float64(cores)
				}
			}
		}

		var initialCPU float64
		var initialMem int64
		if pt, ok := stats.Registry.GetContainerLast(longID); ok && pt.Memory > 0 {
			initialCPU = pt.CPU
			initialMem = pt.Memory
		} else if pt, ok := stats.Registry.GetContainerLast(shortID); ok && pt.Memory > 0 {
			initialCPU = pt.CPU
			initialMem = pt.Memory
		} else if pt, ok := stats.Registry.GetContainerLast(id); ok && pt.Memory > 0 {
			initialCPU = pt.CPU
			initialMem = pt.Memory
		} else {
			_ = db.DB.QueryRow("SELECT cpu, memory FROM stats WHERE (container_id = ? OR container_id = ? OR container_id = ?) ORDER BY timestamp DESC LIMIT 1", longID, shortID, id).Scan(&initialCPU, &initialMem)
		}

		subCh, streamDone, cachedLive, unsubscribe := containerLiveStatsHub.subscribe(cli, longID, memoryLimit, assignedCores)
		defer unsubscribe()

		if cachedLive != nil {
			if err := ws.WriteJSON(cachedLive); err != nil {
				return nil
			}
		} else if initialMem > 0 || initialCPU > 0 {
			if err := ws.WriteJSON(liveContainerStat{
				CPU:         initialCPU,
				Memory:      initialMem,
				MemoryLimit: memoryLimit,
				Cores:       assignedCores,
			}); err != nil {
				return nil
			}
		}

		for {
			select {
			case stat := <-subCh:
				if err := ws.WriteJSON(stat); err != nil {
					return nil
				}
			case <-streamDone:
				return nil
			case <-wsCtx.Done():
				return nil
			}
		}
	})

	s.echo.GET("/ws/shell/:id", func(c echo.Context) error {
		id := c.Param("id")

		userClaims, err := middleware.AuthenticateWS(c)
		if err != nil {
			return middleware.WSAuthError(c, err)
		}

		if !config.AllowShell {
			return c.JSON(http.StatusForbidden, map[string]string{"error": "Shell access is disabled on this server."})
		}

		var canShell bool
		err = db.DB.QueryRow("SELECT can_shell FROM users WHERE id = ? AND is_active = 1", userClaims.ID).Scan(&canShell)
		if err != nil || !canShell {
			return c.JSON(http.StatusForbidden, map[string]string{"error": "Shell access is not permitted for this account."})
		}
		if cli == nil {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{"error": "Docker daemon is not available."})
		}

		container, err := cli.ContainerInspect(context.Background(), id, client.ContainerInspectOptions{})
		if err != nil {
			return c.NoContent(http.StatusNotFound)
		}
		shellImage := ""
		if container.Container.Config != nil {
			shellImage = container.Container.Config.Image
		}
		if containers.InspectContainerExcluded(container.Container.Name, shellImage) {
			return c.NoContent(http.StatusNotFound)
		}
		containerName := strings.TrimPrefix(container.Container.Name, "/")

		if !userClaims.IsAdmin {
			patterns := access.GetAuthorizedPatterns(userClaims.ID)
			authorized := false
			for _, p := range patterns {
				if matched, _ := regexp.MatchString(p, containerName); matched {
					authorized = true
					break
				}
			}
			if !authorized {
				return c.JSON(http.StatusForbidden, map[string]string{"error": "Access Denied: You do not have permission to view this resource."})
			}
		}

		shellCmd := c.QueryParam("shell")
		if shellCmd == "" {
			shellCmd = "/bin/sh"
		}
		allowedShells := map[string]bool{"/bin/sh": true, "/bin/bash": true, "/bin/ash": true}
		if !allowedShells[shellCmd] {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid shell"})
		}

		ws, err := middleware.UpgradeAuthenticatedWS(c)
		if err != nil {
			return err
		}
		defer ws.Close()
		defer closeOnAccessLoss(c, ws, withShell(canSeeResource(containerName)))()

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		execConfig := client.ExecCreateOptions{
			AttachStdin:  true,
			AttachStdout: true,
			AttachStderr: true,
			TTY:          true,
			Cmd:          []string{shellCmd},
		}

		execResult, err := cli.ExecCreate(ctx, id, execConfig)
		if err != nil {
			ws.WriteMessage(websocket.TextMessage, []byte("\r\n[DockLog] Failed to create terminal session: "+err.Error()+"\r\n"))
			return nil
		}

		attachResult, err := cli.ExecAttach(ctx, execResult.ID, client.ExecAttachOptions{
			TTY: true,
		})
		if err != nil {
			ws.WriteMessage(websocket.TextMessage, []byte("\r\n[DockLog] Failed to attach to terminal session: "+err.Error()+"\r\n"))
			return nil
		}
		defer attachResult.Close()

		errChan := make(chan error, 2)
		go func() {
			for {
				_, msg, err := ws.ReadMessage()
				if err != nil {
					errChan <- err
					return
				}

				_, err = attachResult.Conn.Write(msg)
				if err != nil {
					errChan <- err
					return
				}
			}
		}()

		go func() {
			buf := make([]byte, 4096)
			var stream utf8Stream
			for {
				n, err := attachResult.Reader.Read(buf)
				if text := stream.next(buf[:n]); len(text) > 0 {
					if writeErr := ws.WriteMessage(websocket.TextMessage, text); writeErr != nil {
						errChan <- writeErr
						return
					}
				}
				if err != nil {
					errChan <- err
					return
				}
			}
		}()

		<-errChan
		return nil
	})
}
