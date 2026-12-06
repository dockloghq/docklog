package server

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"docklog/access"
	"docklog/audit"
	"docklog/config"
	"docklog/containers"
	"docklog/db"
	"docklog/dockerutil"
	"docklog/middleware"
	"docklog/models"
	"docklog/stats"

	"github.com/docker/docker/pkg/stdcopy"
	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	"github.com/moby/moby/client"
)

func (s *Server) registerContainerRoutes(r *echo.Group) {
	cli := s.deps.Docker

	r.GET("/containers", func(c echo.Context) error {
		token := c.Get("user").(*jwt.Token)
		user := token.Claims.(*models.UserClaims)

		var dbIsAdmin bool
		db.DB.QueryRow("SELECT COALESCE(is_admin, 0) FROM users WHERE id = ?", user.ID).Scan(&dbIsAdmin)

		res, err := cli.ContainerList(context.Background(), client.ContainerListOptions{All: true})
		if err != nil {
			return err
		}

		containerList := dockerutil.ExtractContainers(res)

		var patterns []string
		if !dbIsAdmin {
			patterns = access.GetAuthorizedPatterns(user.ID)
		}
		config.Debugf("User %d (DB Admin: %v) authorized patterns: %v", user.ID, dbIsAdmin, patterns)

		list := make([]models.Container, 0)
		for _, ctr := range containerList {
			name := "unknown"
			names, _ := ctr["Names"].([]interface{})
			if len(names) > 0 {
				name = names[0].(string)[1:]
			}

			image, _ := ctr["Image"].(string)
			state, _ := ctr["State"].(string)

			id, ok := ctr["ID"].(string)
			if !ok {
				id, _ = ctr["Id"].(string)
			}

			if id == "" {
				continue
			}

			if containers.IsExcludedContainer(name, image) {
				continue
			}

			shortID := id
			if len(id) > 12 {
				shortID = id[:12]
			}

			visible := dbIsAdmin
			if !visible {
				for _, p := range patterns {
					if matched, _ := regexp.MatchString(p, name); matched {
						visible = true
						break
					}
				}
			}

			if visible {
				createdVal, _ := ctr["Created"].(float64)
				statusVal, _ := ctr["Status"].(string)

				specs := containers.GetOrInspectSpecs(context.Background(), cli, id)

				var lastCPU float64
				var lastMem int64
				var netRx, netTx, blkRead, blkWrite uint64
				var netRxRate, netTxRate, blkReadRate, blkWriteRate float64
				if full, ok := containerLiveStatsHub.latestFullFresh(id, 5*time.Second); ok {
					lastCPU = full.CPU
					lastMem = full.Memory
					netRx = full.NetRx
					netTx = full.NetTx
					netRxRate = full.NetRxRate
					netTxRate = full.NetTxRate
					blkRead = full.BlkRead
					blkWrite = full.BlkWrite
					blkReadRate = full.BlkReadRate
					blkWriteRate = full.BlkWriteRate
				} else if cpu, mem, ok := stats.GetLiveOrFleetContainerStat(id); ok {
					lastCPU = cpu
					lastMem = mem
				} else if pt, ok := stats.Registry.GetContainerLast(id); ok {
					lastCPU = pt.CPU
					lastMem = pt.Memory
				} else {
					_ = db.DB.QueryRow("SELECT cpu, memory FROM stats WHERE container_id = ? ORDER BY timestamp DESC LIMIT 1", id).Scan(&lastCPU, &lastMem)
				}

				list = append(list, models.Container{
					ID:           shortID,
					Name:         name,
					Image:        image,
					State:        state,
					Created:      int64(createdVal),
					Status:       statusVal,
					CPULimit:     specs.CPULimit,
					MemLimit:     specs.MemLimit,
					CPU:          lastCPU,
					Memory:       lastMem,
					NetRx:        netRx,
					NetTx:        netTx,
					NetRxRate:    netRxRate,
					NetTxRate:    netTxRate,
					BlkRead:      blkRead,
					BlkWrite:     blkWrite,
					BlkReadRate:  blkReadRate,
					BlkWriteRate: blkWriteRate,
					IsSwarm:      specs.IsSwarm,
					SwarmService: specs.SwarmService,
					Ports:        specs.PortList,
				})
			}
		}
		return c.JSON(http.StatusOK, list)
	})

	r.GET("/containers/:id/inspect", func(c echo.Context) error {
		id := c.Param("id")

		var dbIsAdmin bool
		var userID int
		if userVal := c.Get("user"); userVal != nil {
			if token, ok := userVal.(*jwt.Token); ok && token != nil {
				if userClaims, ok := token.Claims.(*models.UserClaims); ok && userClaims != nil {
					userID = userClaims.ID
					db.DB.QueryRow("SELECT COALESCE(is_admin, 0) FROM users WHERE id = ?", userID).Scan(&dbIsAdmin)
				}
			}
		}
		if config.AuthDisabled {
			dbIsAdmin = true
		}

		container, err := cli.ContainerInspect(context.Background(), id, client.ContainerInspectOptions{})
		if err != nil {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Container not found"})
		}

		if !dbIsAdmin && userID > 0 {
			containerName := strings.TrimPrefix(container.Container.Name, "/")
			patterns := access.GetAuthorizedPatterns(userID)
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

		containerName := strings.TrimPrefix(container.Container.Name, "/")
		containerImage := ""
		if container.Container.Config != nil {
			containerImage = container.Container.Config.Image
		}

		if containers.IsExcludedContainer(containerName, containerImage) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Container not found"})
		}

		canShell := (dbIsAdmin && middleware.ContainerActionEnvAllowed("shell"))
		if !dbIsAdmin && userID > 0 {
			canShell = middleware.StaffHasShellPermission(userID) && middleware.ContainerActionEnvAllowed("shell")
			var dbCanShell bool
			db.DB.QueryRow("SELECT COALESCE(can_shell, 0) FROM users WHERE id = ?", userID).Scan(&dbCanShell)
			if !dbCanShell {
				canShell = false
			}
		}

		if container.Container.Config != nil {
			if !canShell {
				maskedEnv := make([]string, len(container.Container.Config.Env))
				for i, envStr := range container.Container.Config.Env {
					parts := strings.SplitN(envStr, "=", 2)
					maskedEnv[i] = parts[0] + "=••••••••••••"
				}
				container.Container.Config.Env = maskedEnv
			}
		}

		return c.JSON(http.StatusOK, container)
	})

	r.POST("/containers/:id/action", func(c echo.Context) error {
		id := c.Param("id")
		action := c.FormValue("action")
		token := c.Get("user").(*jwt.Token)
		userClaims := token.Claims.(*models.UserClaims)

		if action != "start" && action != "stop" && action != "restart" && action != "remove" {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid action specified."})
		}

		if !middleware.ContainerActionEnvAllowed(action) {
			detail := "This action is disabled on this server."
			actor := s.auditActor(userClaims)
			s.audit(userClaims.ID, actor, action, id, "Forbidden", detail)
			return c.JSON(http.StatusForbidden, map[string]string{"error": detail})
		}

		target, err := cli.ContainerInspect(context.Background(), id, client.ContainerInspectOptions{})
		if err != nil {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Target container not found."})
		}
		targetImage := ""
		if target.Container.Config != nil {
			targetImage = target.Container.Config.Image
		}
		if containers.InspectContainerExcluded(target.Container.Name, targetImage) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Target container not found."})
		}
		targetName := strings.TrimPrefix(target.Container.Name, "/")

		if !config.AuthDisabled {
			can, err := middleware.StaffHasContainerActionPermission(action, userClaims.ID)
			if err != nil || !can {
				detail := "This action is not permitted for this account."
				actor := s.auditActor(userClaims)
				s.audit(userClaims.ID, actor, action, targetName, "Forbidden", detail)
				return c.JSON(http.StatusForbidden, map[string]string{"error": detail})
			}
		}

		var dbIsAdmin bool
		db.DB.QueryRow("SELECT COALESCE(is_admin, 0) FROM users WHERE id = ?", userClaims.ID).Scan(&dbIsAdmin)
		if !dbIsAdmin {
			patterns := access.GetAuthorizedPatterns(userClaims.ID)
			authorized := false
			for _, p := range patterns {
				if matched, _ := regexp.MatchString(p, targetName); matched {
					authorized = true
					break
				}
			}

			if !authorized {
				actor := s.auditActor(userClaims)
				s.audit(userClaims.ID, actor, action, targetName, "Forbidden", "Security Restriction: Regex level rights missing.")
				return c.JSON(http.StatusForbidden, map[string]string{"error": "Security Restriction: You are not authorized to interact with this container resource."})
			}
		}

		actor := s.auditActor(userClaims)
		ctx := context.Background()
		timeout := 60
		switch action {
		case "start":
			_, err = cli.ContainerStart(ctx, id, client.ContainerStartOptions{})
		case "stop":
			_, err = cli.ContainerStop(ctx, id, client.ContainerStopOptions{Timeout: &timeout})
		case "restart":
			_, err = cli.ContainerRestart(ctx, id, client.ContainerRestartOptions{Timeout: &timeout})
		case "remove":
			_, err = cli.ContainerRemove(ctx, id, client.ContainerRemoveOptions{Force: true})
		}

		if err != nil {
			s.audit(userClaims.ID, actor, action, targetName, "Error", "System Error: "+err.Error())
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "System Error: " + err.Error()})
		}

		audit.SuppressContainerEvent(id, action, 8*time.Second)
		s.audit(userClaims.ID, actor, action, targetName, "Success", containerActionDetail(action, actor))
		return c.NoContent(http.StatusOK)
	})

	r.GET("/containers/:id/logs/download", func(c echo.Context) error {
		id := c.Param("id")
		sinceStr := c.QueryParam("since")
		untilStr := c.QueryParam("until")
		token := c.Get("user").(*jwt.Token)
		userClaims := token.Claims.(*models.UserClaims)

		container, err := cli.ContainerInspect(context.Background(), id, client.ContainerInspectOptions{})
		if err != nil {
			return c.NoContent(http.StatusNotFound)
		}
		downloadImage := ""
		if container.Container.Config != nil {
			downloadImage = container.Container.Config.Image
		}
		if containers.InspectContainerExcluded(container.Container.Name, downloadImage) {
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
				return c.JSON(http.StatusForbidden, map[string]string{"error": "Permission Denied: Download restricted for this resource."})
			}
		}

		sinceTime, err := parseLogTimeQuery(sinceStr)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid since timestamp"})
		}
		untilTime, err := parseLogTimeQuery(untilStr)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid until timestamp"})
		}
		if !sinceTime.IsZero() && !untilTime.IsZero() && sinceTime.After(untilTime) {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "since must be before until"})
		}

		isTty := container.Container.Config != nil && container.Container.Config.Tty
		mergedLines, err := s.fetchUnifiedContainerLogs(context.Background(), cli, id, isTty, sinceStr, untilStr, "")
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to fetch logs: " + err.Error()})
		}

		filtered := filterLogLinesByTime(mergedLines, sinceTime, untilTime)
		
		config.Debugf("[DOWNLOAD] Container %s: since=%s (%v), until=%s (%v)", id, sinceStr, sinceTime, untilStr, untilTime)
		config.Debugf("[DOWNLOAD] Unified logs total lines: %d, matched after filter: %d", len(mergedLines), len(filtered))

		body := strings.Join(filtered, "\n")
		if body != "" {
			body += "\n"
		}

		downloadType := "Full log archive exported"
		if !sinceTime.IsZero() || !untilTime.IsZero() {
			downloadType = "Filtered log archive exported"
		}
		s.audit(userClaims.ID, userClaims.Username, "DOWNLOAD_LOGS", id, "Success", downloadType)

		c.Response().Header().Set(echo.HeaderContentDisposition, "attachment; filename="+id+"_full.log")
		c.Response().Header().Set(echo.HeaderContentType, "text/plain")
		return c.String(http.StatusOK, body)
	})

	r.GET("/containers/:id/logs", func(c echo.Context) error {
		id := c.Param("id")
		untilStr := c.QueryParam("until")

		token := c.Get("user").(*jwt.Token)
		userClaims := token.Claims.(*models.UserClaims)

		container, err := cli.ContainerInspect(context.Background(), id, client.ContainerInspectOptions{})
		if err != nil {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Container not found"})
		}
		logsImage := ""
		if container.Container.Config != nil {
			logsImage = container.Container.Config.Image
		}
		if containers.InspectContainerExcluded(container.Container.Name, logsImage) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Container not found"})
		}

		if !userClaims.IsAdmin {
			containerName := strings.TrimPrefix(container.Container.Name, "/")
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

		tailStr := c.QueryParam("tail")
		limit := 100
		if tailStr != "" {
			if tailVal, err := strconv.Atoi(tailStr); err == nil && tailVal > 0 {
				limit = tailVal
			}
		}

		isTty := container.Container.Config != nil && container.Container.Config.Tty
		logs, err := fetchContainerLogsBefore(c.Request().Context(), cli, id, isTty, container.Container.Created, untilStr, limit)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}

		config.Debugf("[API] Found %d lines for %s (until: %s)", len(logs), id, untilStr)
		return c.JSON(http.StatusOK, logs)
	})

	r.GET("/containers/:id/logs/count", func(c echo.Context) error {
		id := c.Param("id")
		token := c.Get("user").(*jwt.Token)
		userClaims := token.Claims.(*models.UserClaims)

		container, err := cli.ContainerInspect(context.Background(), id, client.ContainerInspectOptions{})
		if err != nil {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Container not found"})
		}
		countImage := ""
		if container.Container.Config != nil {
			countImage = container.Container.Config.Image
		}
		if containers.InspectContainerExcluded(container.Container.Name, countImage) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Container not found"})
		}

		if !userClaims.IsAdmin {
			containerName := strings.TrimPrefix(container.Container.Name, "/")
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

		options := client.ContainerLogsOptions{
			ShowStdout: true,
			ShowStderr: true,
			Follow:     false,
		}

		out, err := cli.ContainerLogs(context.Background(), id, options)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		defer out.Close()

		isTty := container.Container.Config != nil && container.Container.Config.Tty
		count := 0
		_ = dockerutil.StreamLogs(out, isTty, func(payload []byte) error {
			count += bytes.Count(payload, []byte{'\n'})
			return nil
		})

		return c.JSON(http.StatusOK, map[string]int{"total": count})
	})

	r.GET("/containers/:id/stats", func(c echo.Context) error {
		id := c.Param("id")
		token := c.Get("user").(*jwt.Token)
		userClaims := token.Claims.(*models.UserClaims)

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
				return c.JSON(http.StatusForbidden, map[string]string{"error": "Unauthorized resource access."})
			}
		}

		containerStats, err := cli.ContainerStats(c.Request().Context(), id, client.ContainerStatsOptions{Stream: true})
		if err != nil {
			return err
		}
		defer containerStats.Body.Close()

		c.Response().Header().Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		c.Response().WriteHeader(http.StatusOK)

		reader := bufio.NewReader(containerStats.Body)
		for {
			line, err := reader.ReadBytes('\n')
			if len(line) > 0 {
				if _, writeErr := c.Response().Write(line); writeErr != nil {
					break
				}
				c.Response().Flush()
			}
			if err != nil {
				break
			}
		}
		return nil
	})

	r.GET("/containers/:id/stats-now", func(c echo.Context) error {
		id := c.Param("id")
		token := c.Get("user").(*jwt.Token)
		userClaims := token.Claims.(*models.UserClaims)

		container, err := cli.ContainerInspect(context.Background(), id, client.ContainerInspectOptions{})
		if err != nil {
			return c.NoContent(http.StatusNotFound)
		}
		nowImage := ""
		if container.Container.Config != nil {
			nowImage = container.Container.Config.Image
		}
		if containers.InspectContainerExcluded(container.Container.Name, nowImage) {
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
				return c.JSON(http.StatusForbidden, map[string]string{"error": "Unauthorized resource access."})
			}
		}

		s1, err := cli.ContainerStats(context.Background(), id, client.ContainerStatsOptions{Stream: false})
		if err != nil {
			return err
		}
		var v1 struct {
			CPUStats struct {
				CPUUsage struct {
					TotalUsage uint64 `json:"total_usage"`
				} `json:"cpu_usage"`
				SystemUsage uint64 `json:"system_cpu_usage"`
			} `json:"cpu_stats"`
		}
		json.NewDecoder(s1.Body).Decode(&v1)
		s1.Body.Close()

		time.Sleep(500 * time.Millisecond)

		s2, err := cli.ContainerStats(context.Background(), id, client.ContainerStatsOptions{Stream: false})
		if err != nil {
			return err
		}
		defer s2.Body.Close()

		var v2 struct {
			CPUStats struct {
				CPUUsage struct {
					TotalUsage uint64 `json:"total_usage"`
				} `json:"cpu_usage"`
				SystemUsage uint64 `json:"system_cpu_usage"`
				OnlineCPUs  uint32 `json:"online_cpus"`
			} `json:"cpu_stats"`
			MemoryStats struct {
				Usage uint64            `json:"usage"`
				Stats map[string]uint64 `json:"stats"`
			} `json:"memory_stats"`
		}
		if err := json.NewDecoder(s2.Body).Decode(&v2); err != nil {
			return err
		}

		cpuDelta := float64(v2.CPUStats.CPUUsage.TotalUsage) - float64(v1.CPUStats.CPUUsage.TotalUsage)
		systemDelta := float64(v2.CPUStats.SystemUsage) - float64(v1.CPUStats.SystemUsage)

		onlineCPUs := float64(v2.CPUStats.OnlineCPUs)
		if onlineCPUs == 0 {
			onlineCPUs = float64(runtime.NumCPU())
		}

		cpuPercent := 0.0
		if systemDelta > 0 && cpuDelta > 0 {
			cpuPercent = (cpuDelta / systemDelta) * onlineCPUs * 100.0
		}
		cache := v2.MemoryStats.Stats["cache"]
		memUsed := v2.MemoryStats.Usage
		if memUsed > cache {
			memUsed -= cache
		}

		return c.JSON(http.StatusOK, map[string]interface{}{
			"cpu":    cpuPercent,
			"memory": memUsed,
		})
	})

	r.GET("/containers/:id/top", func(c echo.Context) error {
		id := c.Param("id")
		token := c.Get("user").(*jwt.Token)
		userClaims := token.Claims.(*models.UserClaims)

		container, err := cli.ContainerInspect(context.Background(), id, client.ContainerInspectOptions{})
		if err != nil {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Container not found"})
		}
		topImage := ""
		if container.Container.Config != nil {
			topImage = container.Container.Config.Image
		}
		if containers.InspectContainerExcluded(container.Container.Name, topImage) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Container not found"})
		}
		if !userClaims.IsAdmin {
			containerName := strings.TrimPrefix(container.Container.Name, "/")
			patterns := access.GetAuthorizedPatterns(userClaims.ID)
			authorized := false
			for _, p := range patterns {
				if matched, _ := regexp.MatchString(p, containerName); matched {
					authorized = true
					break
				}
			}
			if !authorized {
				return c.JSON(http.StatusForbidden, map[string]string{"error": "Unauthorized resource access."})
			}
		}
		if container.Container.State == nil || !container.Container.State.Running {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Container is not running."})
		}

		ctx, cancel := context.WithTimeout(c.Request().Context(), 10*time.Second)
		defer cancel()
		topRes, err := cli.ContainerTop(ctx, id, client.ContainerTopOptions{})
		if err != nil {
			return c.JSON(http.StatusBadGateway, map[string]string{"error": "Failed to inspect processes: " + err.Error()})
		}
		return c.JSON(http.StatusOK, map[string]interface{}{
			"titles":    topRes.Titles,
			"processes": topRes.Processes,
		})
	})

	r.POST("/containers/:id/pull-update", func(c echo.Context) error {
		id := c.Param("id")
		token := c.Get("user").(*jwt.Token)
		userClaims := token.Claims.(*models.UserClaims)

		if !userClaims.IsAdmin {
			var canStart bool
			if err := db.DB.QueryRow("SELECT COALESCE(can_start, 0) FROM users WHERE id = ? AND is_active = 1", userClaims.ID).Scan(&canStart); err != nil || !canStart {
				return c.JSON(http.StatusForbidden, map[string]string{"error": "Insufficient permissions to pull container images."})
			}
		}

		container, err := cli.ContainerInspect(context.Background(), id, client.ContainerInspectOptions{})
		if err != nil {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Container not found"})
		}
		image := ""
		if container.Container.Config != nil {
			image = strings.TrimSpace(container.Container.Config.Image)
		}
		if image == "" || containers.InspectContainerExcluded(container.Container.Name, image) {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Container image cannot be pulled."})
		}

		ctx, cancel := context.WithTimeout(c.Request().Context(), 2*time.Minute)
		defer cancel()
		reader, err := cli.ImagePull(ctx, image, client.ImagePullOptions{})
		if err != nil {
			return c.JSON(http.StatusBadGateway, map[string]string{"error": "Failed to pull image: " + err.Error()})
		}
		defer reader.Close()
		_, _ = io.Copy(io.Discard, reader)

		return c.JSON(http.StatusOK, map[string]string{
			"status": "pulled",
			"image":  image,
		})
	})

	r.POST("/containers/:id/recreate", func(c echo.Context) error {
		id := c.Param("id")
		token := c.Get("user").(*jwt.Token)
		userClaims := token.Claims.(*models.UserClaims)

		if !userClaims.IsAdmin {
			var canStart, canDelete bool
			err := db.DB.QueryRow("SELECT COALESCE(can_start, 0), COALESCE(can_delete, 0) FROM users WHERE id = ? AND is_active = 1", userClaims.ID).Scan(&canStart, &canDelete)
			if err != nil || !canStart || !canDelete {
				return c.JSON(http.StatusForbidden, map[string]string{"error": "Insufficient permissions to recreate containers."})
			}
		}

		ctx, cancel := context.WithTimeout(c.Request().Context(), 2*time.Minute)
		defer cancel()

		insp, err := cli.ContainerInspect(ctx, id, client.ContainerInspectOptions{})
		if err != nil {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Container not found"})
		}
		ctr := insp.Container
		image := ""
		if ctr.Config != nil {
			image = strings.TrimSpace(ctr.Config.Image)
			if _, isSwarm := ctr.Config.Labels["com.docker.swarm.service.id"]; isSwarm {
				return c.JSON(http.StatusBadRequest, map[string]string{"error": "Swarm service containers should be updated via Swarm, not standalone recreate."})
			}
		}
		if containers.InspectContainerExcluded(ctr.Name, image) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Container not found"})
		}

		name := strings.TrimPrefix(ctr.Name, "/")
		wasRunning := ctr.State != nil && ctr.State.Running

		if wasRunning {
			if _, err := cli.ContainerStop(ctx, id, client.ContainerStopOptions{}); err != nil {
				return c.JSON(http.StatusBadGateway, map[string]string{"error": "Failed to stop container: " + err.Error()})
			}
		}
		if _, err := cli.ContainerRemove(ctx, id, client.ContainerRemoveOptions{}); err != nil {
			return c.JSON(http.StatusBadGateway, map[string]string{"error": "Failed to remove old container: " + err.Error()})
		}

		created, err := cli.ContainerCreate(ctx, client.ContainerCreateOptions{
			Name:       name,
			Config:     ctr.Config,
			HostConfig: ctr.HostConfig,
		})
		if err != nil {
			return c.JSON(http.StatusBadGateway, map[string]string{"error": "Failed to create container: " + err.Error()})
		}

		if wasRunning {
			if _, err := cli.ContainerStart(ctx, created.ID, client.ContainerStartOptions{}); err != nil {
				return c.JSON(http.StatusBadGateway, map[string]string{"error": "Container recreated but failed to start: " + err.Error()})
			}
		}

		return c.JSON(http.StatusOK, map[string]string{
			"status": "recreated",
			"new_id": created.ID,
			"name":   name,
		})
	})

	r.GET("/containers/:id/history", func(c echo.Context) error {
		id := c.Param("id")
		token := c.Get("user").(*jwt.Token)
		userClaims := token.Claims.(*models.UserClaims)

		container, err := cli.ContainerInspect(context.Background(), id, client.ContainerInspectOptions{})
		if err != nil {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Container not found"})
		}
		historyImage := ""
		if container.Container.Config != nil {
			historyImage = container.Container.Config.Image
		}
		if containers.InspectContainerExcluded(container.Container.Name, historyImage) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Container not found"})
		}

		longID := container.Container.ID
		if longID == "" {
			longID = id
		}
		shortID := longID
		if len(shortID) > 12 {
			shortID = shortID[:12]
		}

		if !userClaims.IsAdmin {
			containerName := strings.TrimPrefix(container.Container.Name, "/")

			patterns := access.GetAuthorizedPatterns(userClaims.ID)
			authorized := false
			for _, p := range patterns {
				if matched, _ := regexp.MatchString(p, containerName); matched {
					authorized = true
					break
				}
			}
			if !authorized {
				return c.JSON(http.StatusForbidden, map[string]string{"error": "Unauthorized resource access."})
			}
		}

		duration := c.QueryParam("duration")
		from := c.QueryParam("from")
		to := c.QueryParam("to")
		daysStr := c.QueryParam("days")
		days := 7
		if d, err := strconv.Atoi(daysStr); err == nil && d > 0 {
			days = d
		}

		results := make([]map[string]interface{}, 0)

		// 1. Fetch high-resolution points from in-memory ring buffer when not querying a custom date range
		var memPoints []stats.MetricPoint
		if from == "" && to == "" {
			window := 24 * time.Hour
			if duration == "1h" {
				window = 1 * time.Hour
			}
			memPoints = stats.Registry.GetContainerSince(longID, time.Now().Add(-window))
			if len(memPoints) == 0 && shortID != longID {
				memPoints = stats.Registry.GetContainerSince(shortID, time.Now().Add(-window))
			}
			for i := len(memPoints) - 1; i >= 0 && len(results) < 200; i-- {
				p := memPoints[i]
				results = append(results, map[string]interface{}{
					"cpu":       p.CPU,
					"memory":    p.Memory,
					"timestamp": p.Timestamp.UTC().Format(time.RFC3339),
				})
			}
		}

		// 2. Stitch older persisted hourly aggregates from SQLite (or serve custom ranges)
		if duration != "1h" {
			query := "SELECT cpu, memory, timestamp FROM stats WHERE (container_id = ? OR container_id = ?) "
			args := []interface{}{longID, shortID}

			if from != "" && to != "" {
				query += "AND timestamp BETWEEN ? AND ? "
				args = append(args, normalizeSQLiteTimestamp(from, false), normalizeSQLiteTimestamp(to, true))
			} else {
				cutoffTime := time.Now().Add(-24 * time.Hour)
				if len(memPoints) > 0 {
					cutoffTime = memPoints[0].Timestamp
				}
				query += "AND timestamp > datetime('now', '-' || ? || ' days') AND timestamp < ? "
				args = append(args, days, cutoffTime.UTC().Format("2006-01-02 15:04:05"))
			}

			query += "ORDER BY timestamp DESC LIMIT 200"

			rows, err := db.DB.Query(query, args...)
			if err != nil {
				return err
			}
			defer rows.Close()

			for rows.Next() {
				var cpu float64
				var memory int64
				var timestamp string
				if scanErr := rows.Scan(&cpu, &memory, &timestamp); scanErr != nil {
					continue
				}
				isoTS := timestamp
				if parsed, err := time.Parse("2006-01-02 15:04:05", timestamp); err == nil {
					isoTS = parsed.UTC().Format(time.RFC3339)
				}
				results = append(results, map[string]interface{}{
					"cpu":       cpu,
					"memory":    memory,
					"timestamp": isoTS,
				})
			}
		}
		return c.JSON(http.StatusOK, results)
	})

	updateCache := newContainerUpdateCache()

	r.GET("/containers/:id/update-status", func(c echo.Context) error {
		id := c.Param("id")
		_, containerImage, localImageID, statusCode, errMsg := inspectAuthorizedContainer(c, cli, id)
		if errMsg != "" {
			return c.JSON(statusCode, map[string]string{"error": errMsg})
		}

		if cached, ok := updateCache.get(id, containerImage, localImageID); ok {
			return c.JSON(http.StatusOK, cached)
		}

		return c.JSON(http.StatusOK, ContainerUpdateStatus{
			ContainerID:  id,
			Image:        containerImage,
			LocalImageID: localImageID,
			Status:       "unchecked",
		})
	})

	r.POST("/containers/:id/check-update", func(c echo.Context) error {
		id := c.Param("id")
		_, containerImage, localImageID, statusCode, errMsg := inspectAuthorizedContainer(c, cli, id)
		if errMsg != "" {
			return c.JSON(statusCode, map[string]string{"error": errMsg})
		}

		force := c.QueryParam("force") == "true" || c.QueryParam("force") == "1"
		res := updateCache.check(c.Request().Context(), cli, id, containerImage, localImageID, force)
		return c.JSON(http.StatusOK, res)
	})

}

func parseLogTimeQuery(raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, nil
	}
	if ts, err := time.Parse(time.RFC3339Nano, raw); err == nil {
		return ts, nil
	}
	if ts, err := time.Parse(time.RFC3339, raw); err == nil {
		return ts, nil
	}
	if unix, err := strconv.ParseInt(raw, 10, 64); err == nil {
		return time.Unix(unix, 0), nil
	}
	return time.Time{}, fmt.Errorf("invalid timestamp")
}

func filterLogLinesByTime(lines []string, since, until time.Time) []string {
	if since.IsZero() && until.IsZero() {
		out := make([]string, 0, len(lines))
		for _, line := range lines {
			if line != "" {
				out = append(out, line)
			}
		}
		return out
	}

	filtered := make([]string, 0, len(lines))
	var lastErr error
	var errCount int
	var beforeCount int
	var afterCount int

	for i, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, " ", 2)
		if len(parts) == 0 {
			continue
		}
		ts, err := parseLogTimeQuery(parts[0])
		if err != nil {
			errCount++
			lastErr = err
			if i < 5 {
				config.Debugf("[FILTER] line %d parse fail for %q: %v", i, parts[0], err)
			}
			continue
		}
		if !since.IsZero() && ts.Before(since) {
			beforeCount++
			continue
		}
		if !until.IsZero() && ts.After(until) {
			afterCount++
			continue
		}
		filtered = append(filtered, line)
	}

	config.Debugf("[FILTER] Done. total_lines=%d, errors=%d (last: %v), skipped_before=%d, skipped_after=%d, matched=%d", 
		len(lines), errCount, lastErr, beforeCount, afterCount, len(filtered))
	return filtered
}

func (s *Server) fetchUnifiedContainerLogs(ctx context.Context, cli *client.Client, id string, isTty bool, sinceStr, untilStr string, tailLimit string) ([]string, error) {
	// If tailLimit is specified, we fetch at most tailLimit from the active stream
	tail := tailLimit
	if tail == "" {
		tail = "4000"
	}
	// Call A: fetch rotated logs (if no tail limit or full archive requested)
	var linesA []string
	if tailLimit == "" {
		optionsA := client.ContainerLogsOptions{
			ShowStdout: true,
			ShowStderr: true,
			Timestamps: true,
			Follow:     false,
			Tail:       "",
			Since:      sinceStr,
			Until:      untilStr,
		}
		outA, err := cli.ContainerLogs(ctx, id, optionsA)
		if err == nil {
			var bufA bytes.Buffer
			if isTty {
				io.Copy(&bufA, outA)
			} else {
				stdcopy.StdCopy(&bufA, &bufA, outA)
			}
			outA.Close()
			linesA = strings.Split(bufA.String(), "\n")
		}
	}

	// Call B: fetch active log with bounded tail
	optionsB := client.ContainerLogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Timestamps: true,
		Follow:     false,
		Tail:       tail,
		Since:      sinceStr,
		Until:      untilStr,
	}
	outB, err := cli.ContainerLogs(ctx, id, optionsB)
	if err != nil {
		if len(linesA) > 0 {
			return linesA, nil
		}
		return nil, err
	}
	defer outB.Close()

	var bufB bytes.Buffer
	if isTty {
		io.Copy(&bufB, outB)
	} else {
		stdcopy.StdCopy(&bufB, &bufB, outB)
	}
	linesB := strings.Split(bufB.String(), "\n")

	// Merge and deduplicate
	uniqueLines := make(map[string]bool)
	type LogLine struct {
		Timestamp time.Time
		Content   string
	}
	var allParsed []LogLine

	addLines := func(lines []string) {
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			if uniqueLines[line] {
				continue
			}
			uniqueLines[line] = true

			// Parse timestamp
			parts := strings.SplitN(line, " ", 2)
			if len(parts) > 0 {
				t, err := parseLogTimeQuery(parts[0])
				if err == nil {
					allParsed = append(allParsed, LogLine{Timestamp: t, Content: line})
				} else {
					allParsed = append(allParsed, LogLine{Timestamp: time.Time{}, Content: line})
				}
			}
		}
	}

	addLines(linesA)
	addLines(linesB)

	// Sort chronologically
	sort.Slice(allParsed, func(i, j int) bool {
		return allParsed[i].Timestamp.Before(allParsed[j].Timestamp)
	})

	// Convert back to string slice
	merged := make([]string, len(allParsed))
	for i, l := range allParsed {
		merged[i] = l.Content
	}

	return merged, nil
}

// fetchContainerLogsBefore retrieves up to `limit` lines ending at `untilStr` in chronological order.
// Instead of scanning from the start of container history on every page, it walks backwards from
// `untilStr` in disjoint time slices using Docker's Since/Until bounds, stopping as soon as `limit` lines
// are collected or container creation is reached.
func fetchContainerLogsBefore(ctx context.Context, cli *client.Client, id string, isTty bool, createdRaw, untilStr string, limit int) ([]string, error) {
	if limit <= 0 {
		limit = 100
	}
	if untilStr == "" {
		return readLastContainerLines(ctx, cli, id, isTty, client.ContainerLogsOptions{
			ShowStdout: true,
			ShowStderr: true,
			Timestamps: true,
			Follow:     false,
			Tail:       strconv.Itoa(limit),
		}, limit)
	}

	untilTime, err := parseLogTimeQuery(untilStr)
	if err != nil || untilTime.IsZero() {
		return readLastContainerLines(ctx, cli, id, isTty, client.ContainerLogsOptions{
			ShowStdout: true,
			ShowStderr: true,
			Timestamps: true,
			Follow:     false,
			Until:      untilStr,
		}, limit)
	}

	var createdTime time.Time
	if createdRaw != "" {
		if parsed, err := time.Parse(time.RFC3339Nano, createdRaw); err == nil {
			createdTime = parsed
		}
	}
	if !createdTime.IsZero() && untilTime.Before(createdTime) {
		return []string{}, nil
	}

	windows := []time.Duration{
		5 * time.Minute,
		1 * time.Hour,
		24 * time.Hour,
	}

	var chunks [][]string
	totalCollected := 0
	curUntil := untilTime

	for step := 0; step <= len(windows) && totalCollected < limit; step++ {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		var curSince time.Time
		if step < len(windows) {
			curSince = curUntil.Add(-windows[step])
			if !createdTime.IsZero() && !curSince.After(createdTime) {
				curSince = time.Time{}
			}
		}

		opts := client.ContainerLogsOptions{
			ShowStdout: true,
			ShowStderr: true,
			Timestamps: true,
			Follow:     false,
			Until:      curUntil.UTC().Format(time.RFC3339Nano),
		}
		if !curSince.IsZero() {
			opts.Since = curSince.UTC().Format(time.RFC3339Nano)
		}

		needed := limit - totalCollected
		chunk, err := readLastContainerLines(ctx, cli, id, isTty, opts, needed)
		if err != nil {
			return nil, err
		}
		if len(chunk) > 0 {
			chunks = append(chunks, chunk)
			totalCollected += len(chunk)
		}

		if curSince.IsZero() || totalCollected >= limit {
			break
		}

		// Step 1ns before curSince (Docker's Since is inclusive, Until is inclusive) to partition cleanly.
		curUntil = curSince.Add(-time.Nanosecond)
		if !createdTime.IsZero() && curUntil.Before(createdTime) {
			break
		}
	}

	if totalCollected == 0 {
		return []string{}, nil
	}

	logs := make([]string, 0, totalCollected)
	for i := len(chunks) - 1; i >= 0; i-- {
		logs = append(logs, chunks[i]...)
	}
	if len(logs) > limit {
		logs = logs[len(logs)-limit:]
	}
	return logs, nil
}

// readLastContainerLines streams Docker container logs using a fixed-capacity [][]byte ring buffer
// so only the last `limit` lines are materialized as strings, minimizing GC and CPU pressure.
func readLastContainerLines(ctx context.Context, cli *client.Client, id string, isTty bool, options client.ContainerLogsOptions, limit int) ([]string, error) {
	out, err := cli.ContainerLogs(ctx, id, options)
	if err != nil {
		return nil, err
	}
	defer out.Close()

	ring := make([][]byte, limit)
	ringIdx := 0
	ringCount := 0
	var lineBuf []byte

	pushLine := func(line []byte) {
		if len(line) > 0 && line[len(line)-1] == '\r' {
			line = line[:len(line)-1]
		}
		if len(line) == 0 {
			return
		}
		if cap(ring[ringIdx]) > 64*1024 && len(line) <= 8*1024 {
			ring[ringIdx] = nil
		}
		ring[ringIdx] = append(ring[ringIdx][:0], line...)
		ringIdx = (ringIdx + 1) % limit
		if ringCount < limit {
			ringCount++
		}
	}

	streamErr := dockerutil.StreamLogs(out, isTty, func(payload []byte) error {
		for len(payload) > 0 {
			idx := bytes.IndexByte(payload, '\n')
			if idx == -1 {
				lineBuf = append(lineBuf, payload...)
				break
			}
			if len(lineBuf) > 0 {
				lineBuf = append(lineBuf, payload[:idx]...)
				pushLine(lineBuf)
				lineBuf = lineBuf[:0]
			} else {
				pushLine(payload[:idx])
			}
			payload = payload[idx+1:]
		}
		return nil
	})
	if streamErr != nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}

	if len(lineBuf) > 0 {
		pushLine(lineBuf)
	}

	logs := make([]string, ringCount)
	startIdx := 0
	if ringCount == limit {
		startIdx = ringIdx
	}
	for i := 0; i < ringCount; i++ {
		logs[i] = string(ring[(startIdx+i)%limit])
	}
	return logs, nil
}


