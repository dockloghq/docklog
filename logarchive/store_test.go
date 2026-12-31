package logarchive

import (
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

const id = "0123456789abcdef"

var start = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func line(n int, text string) string {
	return start.Add(time.Duration(n)*time.Second).Format(time.RFC3339Nano) + " " + text
}

func newTestStore(t *testing.T, maxBytes int64) *Store {
	t.Helper()
	store, err := NewStore(t.TempDir(), 24*time.Hour, maxBytes)
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func write(t *testing.T, store *Store, id string, lines ...string) {
	t.Helper()
	w, err := store.openWriter(Meta{ID: id, Name: "web"})
	if err != nil {
		t.Fatal(err)
	}
	defer w.close()
	for _, l := range lines {
		if err := w.add(l); err != nil {
			t.Fatal(err)
		}
	}
}

func read(t *testing.T, store *Store, id string) string {
	t.Helper()
	r, err := store.Open(id)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	data, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestResumeKeepsEveryLineOnce(t *testing.T) {
	store := newTestStore(t, 1<<30)
	write(t, store, id, line(1, "one"), line(2, "two"))
	// A crash left half a line behind.
	f, err := os.OpenFile(store.path(id, currentFile), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString("2026-01-01T00:00:03Z thr")
	f.Close()

	write(t, store, id, line(2, "two"), line(3, "three"))
	if _, err := store.Get(id); err == nil {
		t.Error("a container that still exists is not in the archive list")
	}
	store.MarkRemoved(id, time.Now())
	want := line(1, "one") + "\n" + line(2, "two") + "\n" + line(3, "three") + "\n"
	if got := read(t, store, id); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	meta, err := store.Get(id)
	if err != nil || !meta.First.Equal(start.Add(time.Second)) || !meta.Last.Equal(start.Add(3*time.Second)) {
		t.Errorf("meta = %+v (%v)", meta, err)
	}
}

func TestSegmentsStayInOrder(t *testing.T) {
	store := newTestStore(t, 1<<30)
	long := strings.Repeat("x", 60_000)
	var lines []string
	for i := 0; i < 200; i++ { // about 12 MB, so several segments
		lines = append(lines, line(i, fmt.Sprintf("%d %s", i, long)))
	}
	write(t, store, id, lines...)
	if n := len(store.segments(id)); n < 3 {
		t.Fatalf("only %d segments", n)
	}
	if got := read(t, store, id); got != strings.Join(lines, "\n")+"\n" {
		t.Error("the log changed on its way through the archive")
	}
}

func TestCleanupLimitsAgeAndSize(t *testing.T) {
	old, middle, live := "aaaaaaaaaaaa", "bbbbbbbbbbbb", "cccccccccccc"
	store := newTestStore(t, 1<<30)
	now := time.Now()
	for i, id := range []string{old, middle, live} {
		write(t, store, id, line(i, "text"))
	}
	store.MarkRemoved(old, now.Add(-25*time.Hour))
	store.MarkRemoved(middle, now)

	store.Cleanup(now)
	if removed := store.Removed(); len(removed) != 1 || removed[0].ID != middle || removed[0].Bytes == 0 {
		t.Fatalf("after the age limit: %+v", removed)
	}
	store.maxBytes = 1
	store.Cleanup(now)
	if removed := store.Removed(); len(removed) != 0 {
		t.Errorf("after the size limit: %+v", removed)
	}
	if read(t, store, live) == "" {
		t.Error("the newest lines of a running container were deleted")
	}
}

func TestIDsCannotLeaveTheFolder(t *testing.T) {
	store := newTestStore(t, 1<<30)
	for _, id := range []string{"..", "../../etc", "", "ABCDEFABCDEF"} {
		if _, err := store.Open(id); err == nil {
			t.Errorf("opened %q", id)
		}
		if _, err := store.Get(id); err == nil {
			t.Errorf("found %q", id)
		}
	}
}
