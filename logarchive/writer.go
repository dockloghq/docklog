package logarchive

import (
	"bytes"
	"io"
	"os"
	"strings"
	"time"
)

// writer appends the lines of one running container.
type writer struct {
	store *Store
	meta  Meta
	file  *os.File
	size  int64
	// Docker sends the last saved line again when a stream resumes.
	resumeAfter time.Time
}

func (s *Store) openWriter(meta Meta) (*writer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(s.path(meta.ID), 0o700); err != nil {
		return nil, err
	}
	if old, err := s.readMeta(meta.ID); err == nil {
		meta.First, meta.Last = old.First, old.Last
	}
	path := s.path(meta.ID, currentFile)
	if err := dropTornLine(path); err != nil {
		return nil, err
	}
	if last := lastTimestamp(path); last.After(meta.Last) {
		meta.Last = last
	}
	if err := s.writeMeta(meta); err != nil {
		return nil, err
	}
	w := &writer{store: s, meta: meta, resumeAfter: meta.Last}
	return w, w.openFile()
}

func (w *writer) openFile() error {
	file, err := os.OpenFile(w.store.path(w.meta.ID, currentFile), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return err
	}
	w.file, w.size = file, info.Size()
	return nil
}

// add saves one line that starts with Docker's timestamp.
func (w *writer) add(line string) error {
	at := lineTime(line)
	if !w.resumeAfter.IsZero() {
		if !at.After(w.resumeAfter) {
			return nil
		}
		w.resumeAfter = time.Time{}
	}
	if w.meta.First.IsZero() && !at.IsZero() {
		w.meta.First = at
		w.store.mu.Lock()
		err := w.store.writeMeta(w.meta)
		w.store.mu.Unlock()
		if err != nil {
			return err
		}
	}
	if !at.IsZero() {
		w.meta.Last = at
	}
	n, err := io.WriteString(w.file, strings.TrimRight(line, "\r\n")+"\n")
	w.size += int64(n)
	if err != nil || w.size < segmentSize {
		return err
	}
	return w.rotate()
}

func (w *writer) rotate() error {
	w.file.Close()
	w.store.mu.Lock()
	err := w.store.compress(w.meta.ID, w.meta.Last)
	if err == nil {
		err = w.store.writeMeta(w.meta)
	}
	w.store.mu.Unlock()
	if err != nil {
		return err
	}
	w.store.Cleanup(time.Now())
	return w.openFile()
}

func (w *writer) close() {
	w.file.Close()
	w.store.mu.Lock()
	defer w.store.mu.Unlock()
	_ = w.store.writeMeta(w.meta)
}

func lineTime(line string) time.Time {
	stamp, _, _ := strings.Cut(line, " ")
	at, _ := time.Parse(time.RFC3339Nano, stamp)
	return at
}

// readTail returns the end of a file, enough for its last line.
func readTail(path string) ([]byte, int64, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, 0, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, 0, err
	}
	start := max(0, info.Size()-128*1024)
	tail, err := io.ReadAll(io.NewSectionReader(file, start, info.Size()-start))
	return tail, info.Size(), err
}

// dropTornLine removes a half-written last line after a crash.
func dropTornLine(path string) error {
	tail, size, err := readTail(path)
	if os.IsNotExist(err) || (err == nil && (len(tail) == 0 || tail[len(tail)-1] == '\n')) {
		return nil
	}
	if err != nil {
		return err
	}
	return os.Truncate(path, size-int64(len(tail)-1-bytes.LastIndexByte(tail, '\n')))
}

func lastTimestamp(path string) time.Time {
	tail, _, err := readTail(path)
	if err != nil {
		return time.Time{}
	}
	tail = bytes.TrimRight(tail, "\n")
	return lineTime(string(tail[bytes.LastIndexByte(tail, '\n')+1:]))
}
