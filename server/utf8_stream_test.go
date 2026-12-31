package server

import (
	"testing"
	"unicode/utf8"
)

func TestUTF8StreamSplitCharacters(t *testing.T) {
	const text = "naïve → 日本 😀 ok"
	for size := 1; size <= len(text); size++ {
		var stream utf8Stream
		got := ""
		for i := 0; i < len(text); i += size {
			part := stream.next([]byte(text[i:min(i+size, len(text))]))
			if !utf8.Valid(part) {
				t.Fatalf("size %d: invalid message %q", size, part)
			}
			got += string(part)
		}
		if got != text {
			t.Fatalf("size %d: got %q", size, got)
		}
	}
}

func TestUTF8StreamReplacesInvalidBytes(t *testing.T) {
	var stream utf8Stream
	if got := string(stream.next([]byte("a\xff\x80b"))); got != "a\uFFFDb" {
		t.Fatalf("got %q", got)
	}
}
