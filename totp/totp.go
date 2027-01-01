// Package totp checks the six-digit codes of authenticator apps (RFC 6238).
package totp

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	period = 30
	// drift is how many periods the clock of a phone may be off.
	drift = 1
)

var encoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// NewSecret returns a secret in the form that the apps want.
func NewSecret() string {
	data := make([]byte, 20)
	_, _ = rand.Read(data)
	return encoding.EncodeToString(data)
}

// NewCode returns a random one-time code, such as "K7QF-2M9X-RT4C".
func NewCode() string {
	data := make([]byte, 8)
	_, _ = rand.Read(data)
	text := encoding.EncodeToString(data)
	return text[:4] + "-" + text[4:8] + "-" + text[8:12]
}

// URI is what the QR code says.
func URI(secret, account string) string {
	values := url.Values{"secret": {secret}, "issuer": {"DockLog"}}
	return "otpauth://totp/" + url.PathEscape("DockLog:"+account) + "?" + values.Encode()
}

func code(key []byte, step int64) string {
	var counter [8]byte
	binary.BigEndian.PutUint64(counter[:], uint64(step))
	mac := hmac.New(sha1.New, key)
	mac.Write(counter[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0xf
	return fmt.Sprintf("%06d", (binary.BigEndian.Uint32(sum[offset:])&0x7fffffff)%1_000_000)
}

// Now returns the code that an app shows at a moment.
func Now(secret string, now time.Time) string {
	key, _ := encoding.DecodeString(secret)
	return code(key, now.Unix()/period)
}

// Check returns the period to which a code belongs. A code counts only if its
// period is later than lastUsed, so that nobody can use a seen code again.
func Check(secret, entered string, lastUsed int64, now time.Time) (int64, bool) {
	key, err := encoding.DecodeString(strings.ToUpper(strings.ReplaceAll(secret, " ", "")))
	if err != nil || len(key) < 10 {
		return 0, false
	}
	entered = strings.ReplaceAll(strings.TrimSpace(entered), " ", "")
	current := now.Unix() / period
	for step := current - drift; step <= current+drift; step++ {
		if step > lastUsed && subtle.ConstantTimeCompare([]byte(code(key, step)), []byte(entered)) == 1 {
			return step, true
		}
	}
	return 0, false
}
