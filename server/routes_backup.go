package server

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"syscall"
	"time"

	"docklog/backup"
	"docklog/cli"
	"docklog/config"
	"docklog/db"
	"docklog/hosts"

	"github.com/labstack/echo/v4"
)

const (
	minBackupPassword = 10
	restartDelay      = 500 * time.Millisecond // lets the answer reach the browser
)

func backupPlaces() backup.Places {
	return backup.Places{Database: db.ServerPath(config.AuthDisabled), Settings: getSettingsDir(), Stacks: stacksDir()}
}

// restartSelf replaces this process with a new one of the same program. It works
// with and without a restart policy.
var restartSelf = func() {
	time.Sleep(restartDelay)
	program, err := os.Executable()
	if err == nil {
		log.Println("Restarting to use the restored database")
		err = syscall.Exec(program, os.Args, os.Environ())
	}
	log.Fatalf("Could not restart by itself (%v). Start DockLog again to use the restored database", err)
}

// registerBackupRoutes is for administrators who sign in here. A backup holds
// every secret, so neither another DockLog nor an open one may make it.
func (s *Server) registerBackupRoutes(r *echo.Group) {
	admin := r.Group("/admin/backup", s.adminMiddleware(), func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if config.AuthDisabled {
				return jsonError(http.StatusForbidden, "Backups need sign-in to be turned on.")
			}
			if requestClaims(c).TokenType == hosts.TokenType {
				return jsonError(http.StatusForbidden, "Not available for another host.")
			}
			return next(c)
		}
	})

	admin.POST("", func(c echo.Context) error {
		password := c.FormValue("password")
		if len(password) < minBackupPassword {
			return jsonError(http.StatusBadRequest, "Choose a password with at least 10 characters.")
		}
		// The audit entry comes first, so that it is in the backup too.
		s.auditRequest(c, "BACKUP_CREATE", "DockLog", "Success", "Downloaded a backup")
		name := "docklog-backup-" + time.Now().UTC().Format("2006-01-02-1504") + ".dlbackup"
		c.Response().Header().Set(echo.HeaderContentType, "application/octet-stream")
		c.Response().Header().Set(echo.HeaderContentDisposition, `attachment; filename="`+name+`"`)
		ctx, cancel := context.WithTimeout(c.Request().Context(), 30*time.Minute)
		defer cancel()
		err := backup.Write(ctx, c.Response(), password, cli.Version, backupPlaces())
		if err == nil {
			return nil
		}
		log.Printf("Backup failed: %v", err)
		if c.Response().Committed {
			// The browser must not take half a file for a backup.
			panic(http.ErrAbortHandler)
		}
		c.Response().Header().Del(echo.HeaderContentDisposition)
		return jsonError(http.StatusInternalServerError, "The backup could not be made. Is there enough free disk space?")
	})

	admin.POST("/restore", func(c echo.Context) error {
		// The form is read as it arrives: a backup can be larger than the memory.
		form, err := c.Request().MultipartReader()
		if err != nil {
			return jsonError(http.StatusBadRequest, "The request could not be read.")
		}
		password := ""
		for {
			part, err := form.NextPart()
			if err != nil {
				return jsonError(http.StatusBadRequest, "Choose a backup file.")
			}
			switch part.FormName() {
			case "password":
				text, _ := io.ReadAll(io.LimitReader(part, 1024))
				password = string(text)
			case "file":
				manifest, err := backup.Prepare(part, password, backupPlaces())
				if err != nil {
					log.Printf("Restore refused: %v", err)
					s.auditRequest(c, "BACKUP_RESTORE", "DockLog", "Error", "The backup could not be used")
					var file *os.PathError
					if errors.As(err, &file) {
						return jsonError(http.StatusInternalServerError, "The files could not be written. Is there enough free disk space?")
					}
					return jsonError(http.StatusBadRequest, err.Error())
				}
				s.auditRequest(c, "BACKUP_RESTORE", "DockLog", "Success", "Restored the backup of "+manifest.CreatedAt.Format(time.RFC1123))
				go restartSelf()
				return c.JSON(http.StatusOK, manifest)
			}
		}
	})
}
