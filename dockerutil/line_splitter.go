package dockerutil

import "bytes"

const maxLineLength = 64 * 1024

// LineSplitter joins log frames into lines. Very long lines are cut, not dropped.
type LineSplitter struct {
	pending []byte
	Emit    func(string)
}

func (l *LineSplitter) Write(p []byte) (int, error) {
	size := len(p)
	for len(p) > 0 {
		end := bytes.IndexByte(p, '\n')
		chunk := p
		if end >= 0 {
			chunk = p[:end]
		}
		if room := maxLineLength - len(l.pending); room > 0 {
			l.pending = append(l.pending, chunk[:min(room, len(chunk))]...)
		}
		if end < 0 {
			break
		}
		l.Flush()
		p = p[end+1:]
	}
	return size, nil
}

func (l *LineSplitter) Flush() {
	if len(l.pending) > 0 {
		l.Emit(string(l.pending))
		l.pending = l.pending[:0]
	}
}
