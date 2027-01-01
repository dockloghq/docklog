package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"docklog/hosts"
	"docklog/models"
)

// Other hosts must accept the questions that DockLog asks by itself.
func TestOtherHostsAcceptTheSystemUser(t *testing.T) {
	secret := strings.Repeat("s", 32)
	t.Setenv("DOCKLOG_AGENT_SECRET", secret)
	agent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := hosts.Verify([]byte(secret), strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		if err != nil || !user.IsAdmin {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"cpu":12}`))
	}))
	defer agent.Close()
	t.Setenv("DOCKLOG_HOSTS", "nas="+agent.URL)
	t.Setenv("DOCKLOG_HOSTS_SECRET", secret)
	list, err := hosts.FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if sample := sampleHost(t.Context(), list[0]); sample.Problem != "" || sample.CPU != 12 {
		t.Errorf("sample: %+v", sample)
	}
	var answer map[string]any
	token, _ := list[0].Token(systemUser)
	if response, err := callHost(t.Context(), list[0], http.MethodPost, "x", token, models.SharedAlertSync{}, &answer); err != nil || response.StatusCode != http.StatusOK {
		t.Errorf("post: %v", err)
	}
}
