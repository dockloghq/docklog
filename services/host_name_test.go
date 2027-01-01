package services

import "testing"

func TestHostNameSetting(t *testing.T) {
	t.Setenv("DOCKLOG_HOST_NAME", "nas")
	if got := fallbackHostName(); got != "nas" {
		t.Fatalf("host name = %q, want nas", got)
	}
}

func TestContainerIDIsNoHostName(t *testing.T) {
	for name, want := range map[string]bool{"3f9c1a2b4d5e": true, "nas": false, "web-server-01": false} {
		if got := containerHostname.MatchString(name); got != want {
			t.Errorf("%q looks like a container id: %v, want %v", name, got, want)
		}
	}
}
