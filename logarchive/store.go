// Package logarchive keeps a copy of container logs, so that they survive when
// a container is recreated or removed. Docker deletes a log with its container.
package logarchive

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	metaFile    = "meta.json"
	currentFile = "current.log"
	// segmentSize is how much text a file holds before it is compressed.
	segmentSize = 4 << 20
)

var (
	// ErrNotFound means that there is no archive for this container.
	ErrNotFound = errors.New("no saved log for this container")

	containerID = regexp.MustCompile(`^[0-9a-f]{12,64}$`)
)

// Meta describes one archived container.
type Meta struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Image     string    `json:"image"`
	Project   string    `json:"compose_project,omitempty"`
	Service   string    `json:"compose_service,omitempty"`
	First     time.Time `json:"first"`
	Last      time.Time `json:"last"`
	RemovedAt time.Time `json:"removed_at"`
	Bytes     int64     `json:"bytes"` // on disk
}

// Store holds one folder per container: meta.json, compressed segments named by
// their last timestamp, and current.log with the newest lines.
type Store struct {
	dir      string
	maxAge   time.Duration
	maxBytes int64

	mu sync.Mutex // guards the files of removed containers and meta.json
}

func NewStore(dir string, maxAge time.Duration, maxBytes int64) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return &Store{dir: dir, maxAge: maxAge, maxBytes: maxBytes}, nil
}

func (s *Store) path(id string, name ...string) string {
	return filepath.Join(append([]string{s.dir, id}, name...)...)
}

func (s *Store) readMeta(id string) (Meta, error) {
	var meta Meta
	if !containerID.MatchString(id) {
		return meta, ErrNotFound
	}
	data, err := os.ReadFile(s.path(id, metaFile))
	if err != nil {
		return meta, ErrNotFound
	}
	return meta, json.Unmarshal(data, &meta)
}

func (s *Store) writeMeta(meta Meta) error {
	data, err := json.Marshal(meta)
	if err != nil {
		return err
	}
	tmp := s.path(meta.ID, metaFile+".tmp")
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path(meta.ID, metaFile))
}

// Removed lists the archives of containers that no longer exist, newest first.
func (s *Store) Removed() []Meta {
	s.mu.Lock()
	defer s.mu.Unlock()
	found := []Meta{}
	for _, meta := range s.all() {
		if !meta.RemovedAt.IsZero() {
			for _, segment := range s.segments(meta.ID) {
				meta.Bytes += segment.size
			}
			found = append(found, meta)
		}
	}
	sort.Slice(found, func(i, j int) bool { return found[i].RemovedAt.After(found[j].RemovedAt) })
	return found
}

// Get returns the archive of a removed container.
func (s *Store) Get(id string) (Meta, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	meta, err := s.readMeta(id)
	if err == nil && meta.RemovedAt.IsZero() {
		return meta, ErrNotFound
	}
	return meta, err
}

func (s *Store) all() []Meta {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil
	}
	var found []Meta
	for _, entry := range entries {
		if meta, err := s.readMeta(entry.Name()); err == nil {
			found = append(found, meta)
		}
	}
	return found
}

// Open reads the whole saved log of a container, oldest line first.
func (s *Store) Open(id string) (io.ReadCloser, error) {
	if !containerID.MatchString(id) {
		return nil, ErrNotFound
	}
	return &segmentReader{segments: s.segments(id)}, nil
}

type segment struct {
	path     string
	size     int64
	modified time.Time
}

// segments lists the files of an archive, oldest first.
func (s *Store) segments(id string) []segment {
	names, _ := filepath.Glob(s.path(id, "*.log.gz"))
	sort.Strings(names)
	var found []segment
	for _, name := range append(names, s.path(id, currentFile)) {
		if info, err := os.Stat(name); err == nil && info.Size() > 0 {
			found = append(found, segment{name, info.Size(), info.ModTime()})
		}
	}
	return found
}

// segmentReader reads one file after the other and keeps only one open.
type segmentReader struct {
	segments []segment
	file     *os.File
	reader   io.Reader
}

func (r *segmentReader) Read(p []byte) (int, error) {
	for {
		if r.reader == nil {
			if len(r.segments) == 0 {
				return 0, io.EOF
			}
			next := r.segments[0].path
			r.segments = r.segments[1:]
			file, err := os.Open(next)
			if errors.Is(err, os.ErrNotExist) {
				continue // the cleanup deleted it
			}
			if err != nil {
				return 0, err
			}
			r.file, r.reader = file, file
			if strings.HasSuffix(next, ".gz") {
				if r.reader, err = gzip.NewReader(file); err != nil {
					return 0, err
				}
			}
		}
		n, err := r.reader.Read(p)
		if err == io.EOF {
			r.Close()
			err = nil
		}
		if n > 0 || err != nil {
			return n, err
		}
	}
}

func (r *segmentReader) Close() error {
	r.reader = nil
	if r.file == nil {
		return nil
	}
	err := r.file.Close()
	r.file = nil
	return err
}

// MarkRemoved records that the container is gone and compresses its last lines.
func (s *Store) MarkRemoved(id string, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	meta, err := s.readMeta(id)
	if err != nil || !meta.RemovedAt.IsZero() {
		return
	}
	if last := lastTimestamp(s.path(id, currentFile)); last.After(meta.Last) {
		meta.Last = last
	}
	if err := s.compress(id, meta.Last); err != nil {
		log.Printf("Saved logs: could not compress %s: %v", meta.Name, err)
	}
	if len(s.segments(id)) == 0 {
		_ = os.RemoveAll(s.path(id)) // it never logged anything
		return
	}
	meta.RemovedAt = now.UTC()
	if err := s.writeMeta(meta); err != nil {
		log.Printf("Saved logs: %v", err)
	}
}

// compress turns current.log into a segment named after its last line.
func (s *Store) compress(id string, last time.Time) error {
	source, err := os.Open(s.path(id, currentFile))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer source.Close()
	if info, err := source.Stat(); err != nil || info.Size() == 0 {
		return err
	}
	name := s.path(id, fmt.Sprintf("%020d.log.gz", last.UnixNano()))
	tmp := name + ".tmp"
	target, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	zip := gzip.NewWriter(target)
	_, err = io.Copy(zip, source)
	err = errors.Join(err, zip.Close(), target.Close())
	if err == nil {
		err = os.Rename(tmp, name)
	}
	if err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Remove(s.path(id, currentFile))
}

// Cleanup enforces the age and size limits, oldest lines first. The newest
// lines of a container that still exists are never deleted.
func (s *Store) Cleanup(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var files []segment
	var total int64
	exists := map[string]bool{}
	for _, meta := range s.all() {
		exists[meta.ID] = meta.RemovedAt.IsZero()
		if !meta.RemovedAt.IsZero() && now.Sub(meta.RemovedAt) > s.maxAge {
			_ = os.RemoveAll(s.path(meta.ID))
			continue
		}
		for _, file := range s.segments(meta.ID) {
			if now.Sub(file.modified) > s.maxAge && strings.HasSuffix(file.path, ".gz") {
				_ = os.Remove(file.path)
				continue
			}
			total += file.size
			files = append(files, file)
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].modified.Before(files[j].modified) })
	for _, file := range files {
		if total <= s.maxBytes {
			break
		}
		id := filepath.Base(filepath.Dir(file.path))
		if exists[id] && filepath.Base(file.path) == currentFile {
			continue
		}
		if err := os.Remove(file.path); err == nil {
			total -= file.size
		}
	}
	for id, live := range exists {
		if !live && len(s.segments(id)) == 0 {
			_ = os.RemoveAll(s.path(id))
		}
	}
}
