package server

import (
	"bytes"
	"unicode/utf8"
)

// utf8Stream makes raw terminal output safe for WebSocket text messages. A
// character split between two reads is held back until the rest arrives;
// browsers close the connection when a text message is not valid UTF-8.
type utf8Stream struct {
	pending []byte
}

func (s *utf8Stream) next(chunk []byte) []byte {
	data := append(s.pending, chunk...)
	s.pending = nil

	end := len(data)
	for i := 1; i < utf8.UTFMax && i <= len(data); i++ {
		start := len(data) - i
		if utf8.RuneStart(data[start]) {
			if !utf8.FullRune(data[start:]) {
				end = start
			}
			break
		}
	}
	s.pending = append([]byte(nil), data[end:]...)
	return bytes.ToValidUTF8(data[:end], []byte("\uFFFD"))
}
