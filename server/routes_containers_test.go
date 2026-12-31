package server

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path"
	"strings"
	"testing"

	"github.com/moby/moby/client"
)

func TestStartResumesPausedContainer(t *testing.T) {
	for _, tc := range []struct {
		paused bool
		want   string
	}{{true, "unpause"}, {false, "start"}} {
		var called string
		docker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost {
				called = path.Base(r.URL.Path)
				w.WriteHeader(http.StatusNoContent)
				return
			}
			fmt.Fprintf(w, `{"Id":"web","State":{"Paused":%t}}`, tc.paused)
		}))
		defer docker.Close()
		cli, err := client.NewClientWithOpts(client.WithHost("tcp://"+strings.TrimPrefix(docker.URL, "http://")), client.WithVersion("1.44"))
		if err != nil {
			t.Fatal(err)
		}
		if err := startContainer(context.Background(), cli, "web"); err != nil {
			t.Fatal(err)
		}
		if called != tc.want {
			t.Errorf("paused %t: called %q, want %q", tc.paused, called, tc.want)
		}
	}
}
