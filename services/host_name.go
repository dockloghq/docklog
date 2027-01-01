package services

import (
	"context"
	"os"
	"regexp"
	"strings"
	"time"

	"docklog/hosts"

	"github.com/moby/moby/client"
)

// containerHostname is the name Docker gives a container that has none of its
// own: the start of its id. It says nothing about the host.
var containerHostname = regexp.MustCompile(`^[0-9a-f]{12}$`)

// fallbackHostName names the host without asking Docker.
func fallbackHostName() string {
	if strings.TrimSpace(os.Getenv("DOCKLOG_HOST_NAME")) != "" {
		return hosts.LocalName()
	}
	if name, err := os.Hostname(); err == nil && name != "" && !containerHostname.MatchString(name) {
		return name
	}
	return hosts.LocalName()
}

// StartHostNaming takes the name that alerts show from the Docker server, which
// knows the real host. DOCKLOG_HOST_NAME wins over it.
func StartHostNaming(cli *client.Client, engine *AlertEngine) {
	if cli == nil || engine == nil || strings.TrimSpace(os.Getenv("DOCKLOG_HOST_NAME")) != "" {
		return
	}
	go func() {
		for wait := time.Second; ; wait = min(wait*2, 5*time.Minute) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			res, err := cli.Info(ctx, client.InfoOptions{})
			cancel()
			if err == nil {
				if name := strings.TrimSpace(res.Info.Name); name != "" {
					engine.SetHostName(name)
				}
				return
			}
			time.Sleep(wait) // Docker may start later than DockLog
		}
	}()
}
