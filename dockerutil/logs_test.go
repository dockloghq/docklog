package dockerutil

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestStreamLogs_Tty(t *testing.T) {
	raw := "2026-11-24T12:00:00Z line 1\n2026-11-24T12:00:01Z line 2\n"
	buf := bytes.NewBufferString(raw)

	var lines []string
	err := StreamLogs(buf, true, func(payload []byte) error {
		lines = append(lines, string(payload))
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}
	if lines[0] != "2026-11-24T12:00:00Z line 1\n" {
		t.Errorf("unexpected line 0: %q", lines[0])
	}
}

func TestStreamLogs_Multiplexed(t *testing.T) {
	var buf bytes.Buffer

	// Frame 1: stdout, 5 bytes "hello"
	h1 := []byte{1, 0, 0, 0, 0, 0, 0, 5}
	buf.Write(h1)
	buf.WriteString("hello")

	// Frame 2: stderr, 5 bytes "world"
	h2 := []byte{2, 0, 0, 0, 0, 0, 0, 5}
	buf.Write(h2)
	buf.WriteString("world")

	var payloads []string
	err := StreamLogs(&buf, false, func(payload []byte) error {
		payloads = append(payloads, string(payload))
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(payloads) != 2 {
		t.Fatalf("expected 2 payloads, got %d", len(payloads))
	}
	if payloads[0] != "hello" || payloads[1] != "world" {
		t.Errorf("unexpected payloads: %v", payloads)
	}
}

func TestStreamLogs_MalformedRawTextFallback(t *testing.T) {
	// Raw text that starts with ASCII characters like "2026-11-24T12:00:00Z app started\n"
	// Previously, byte 4-7 ('-11-') was treated as uint32 size 758,206,765 bytes!
	raw := "2026-11-24T12:00:00Z app started\nsecond line\n"
	buf := bytes.NewBufferString(raw)

	var payloads []string
	err := StreamLogs(buf, false, func(payload []byte) error {
		payloads = append(payloads, string(payload))
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(payloads) != 2 {
		t.Fatalf("expected 2 payloads via fallback, got %d", len(payloads))
	}
	if payloads[0] != "2026-11-24T12:00:00Z app started\n" {
		t.Errorf("unexpected payload 0: %q", payloads[0])
	}
	if payloads[1] != "second line\n" {
		t.Errorf("unexpected payload 1: %q", payloads[1])
	}
}

func TestStreamLogs_OversizedFrameSafety(t *testing.T) {
	var buf bytes.Buffer
	// Frame claiming 500MB size
	hdr := make([]byte, 8)
	hdr[0] = 1 // stdout
	binary.BigEndian.PutUint32(hdr[4:], 500*1024*1024)
	buf.Write(hdr)

	called := false
	err := StreamLogs(&buf, false, func(payload []byte) error {
		called = true
		return nil
	})
	if err != nil {
		t.Fatalf("expected nil on safety cap abort, got %v", err)
	}
	if called {
		t.Errorf("handler should not have been called for 500MB frame")
	}
}

func TestStreamLogs_TtyLongLineAndSubsequent(t *testing.T) {
	longMsg := bytes.Repeat([]byte("a"), 10000)
	var raw bytes.Buffer
	raw.Write(longMsg)
	raw.WriteByte('\n')
	raw.WriteString("short second line\n")

	var lines []string
	err := StreamLogs(&raw, true, func(payload []byte) error {
		lines = append(lines, string(payload))
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}
	if lines[0] != string(longMsg)+"\n" {
		t.Errorf("long line mismatch: got len %d, want %d", len(lines[0]), len(longMsg)+1)
	}
	if lines[1] != "short second line\n" {
		t.Errorf("second line mismatch: %q", lines[1])
	}
}

func TestStreamLogs_MultiplexedVaryingSizes(t *testing.T) {
	var buf bytes.Buffer
	writeFrame := func(stream byte, data []byte) {
		hdr := make([]byte, 8)
		hdr[0] = stream
		binary.BigEndian.PutUint32(hdr[4:], uint32(len(data)))
		buf.Write(hdr)
		buf.Write(data)
	}

	large := bytes.Repeat([]byte("x"), 70000)
	writeFrame(1, []byte("first\n"))
	writeFrame(2, large)
	writeFrame(1, []byte("last\n"))

	var payloads []string
	err := StreamLogs(&buf, false, func(payload []byte) error {
		payloads = append(payloads, string(payload))
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(payloads) != 3 {
		t.Fatalf("expected 3 payloads, got %d", len(payloads))
	}
	if payloads[0] != "first\n" || payloads[1] != string(large) || payloads[2] != "last\n" {
		t.Errorf("unexpected payload content across varying frame sizes")
	}
}



func TestStreamLogsBySource_MarksTheStream(t *testing.T) {
	raw := append([]byte{1, 0, 0, 0, 0, 0, 0, 3}, "out"...)
	raw = append(raw, append([]byte{2, 0, 0, 0, 0, 0, 0, 3}, "err"...)...)

	var got []string
	_ = StreamLogsBySource(bytes.NewReader(raw), false, func(source Source, payload []byte) error {
		got = append(got, string(source.Mark(payload)))
		return nil
	})
	if len(got) != 2 || got[0] != "\x01out" || got[1] != "\x02err" {
		t.Errorf("got %q", got)
	}
}

func TestHealthFromStatus(t *testing.T) {
	for status, want := range map[string]string{
		"Up 5 minutes (unhealthy)":       "unhealthy",
		"Up 5 minutes (healthy)":         "healthy",
		"Up 1 second (health: starting)": "starting",
		"Up 5 minutes":                   "",
		"Exited (0) 2 hours ago":         "",
	} {
		if got := HealthFromStatus(status); got != want {
			t.Errorf("HealthFromStatus(%q) = %q, want %q", status, got, want)
		}
	}
}
