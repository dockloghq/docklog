package totp

import (
	"testing"
	"time"
)

// The secret and the codes are from RFC 6238, appendix B, cut to six digits.
func TestCheck(t *testing.T) {
	const secret = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"
	for at, want := range map[int64]string{59: "287082", 1111111109: "081804", 2000000000: "279037"} {
		now := time.Unix(at, 0)
		step, ok := Check(secret, want[:3]+" "+want[3:], 0, now)
		if !ok || step != at/period {
			t.Errorf("%d: %d, %v", at, step, ok)
		}
		if _, ok := Check(secret, want, step, now); ok {
			t.Errorf("%d: the code works twice", at)
		}
		if _, ok := Check(secret, want, 0, now.Add(61*time.Second)); ok {
			t.Errorf("%d: the code works too long", at)
		}
	}
	if _, ok := Check("", "000000", 0, time.Now()); ok {
		t.Error("accepted without a secret")
	}
}
