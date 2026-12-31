package server

import "testing"

func TestShellCommand(t *testing.T) {
	for _, shell := range []string{"", "/bin/sh", "/bin/bash", "/bin/ash", "auto"} {
		if command, ok := shellCommand(shell); !ok || len(command) == 0 {
			t.Errorf("shellCommand(%q) was refused", shell)
		}
	}
	if _, ok := shellCommand("/bin/sh -c reboot"); ok {
		t.Error("an unknown shell was accepted")
	}
}
