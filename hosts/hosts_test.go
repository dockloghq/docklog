package hosts

import (
	"testing"
	"time"

	"docklog/models"
)

func TestFromEnvRefusesBadSettings(t *testing.T) {
	t.Setenv("DOCKLOG_HOSTS_SECRET", "0123456789abcdef0123456789abcdef")
	for _, value := range []string{"nas", "nas=ftp://x", "nas=10.0.0.5:8000", "a/b=http://x", "local=http://x", "nas=http://x,NAS=http://y"} {
		t.Setenv("DOCKLOG_HOSTS", value)
		if _, err := FromEnv(); err == nil {
			t.Errorf("%q was accepted", value)
		}
	}
	t.Setenv("DOCKLOG_HOSTS", " nas=http://x:1 , my-vps=https://y/docklog ")
	t.Setenv("DOCKLOG_HOSTS_SECRET_MY_VPS", "fedcba9876543210fedcba9876543210")
	found, err := FromEnv()
	if err != nil || len(found) != 2 || found[0].URL.JoinPath("api").RequestURI() != "/api" || found[1].URL.JoinPath("api").RequestURI() != "/docklog/api" || string(found[1].secret) != "fedcba9876543210fedcba9876543210" {
		t.Fatalf("%+v %v", found, err)
	}
	t.Setenv("DOCKLOG_HOSTS_SECRET", "short")
	if _, err := FromEnv(); err == nil {
		t.Error("a short secret was accepted")
	}
}

func TestTokensExpire(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	user := &models.UserClaims{ID: 1, Username: "ana"}
	for age, valid := range map[time.Duration]bool{0: true, tokenTTL + clockSkew/2: true, -clockSkew: true, tokenTTL + 2*clockSkew: false} {
		token, err := sign(secret, user, time.Now().Add(-age))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Verify(secret, token); (err == nil) != valid {
			t.Errorf("age %v: %v", age, err)
		}
	}
}
