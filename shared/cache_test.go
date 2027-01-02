package shared

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCallersShareOneFetch(t *testing.T) {
	c := New[string, int](time.Minute)
	var fetched atomic.Int32
	gate := make(chan struct{})
	fetch := func(context.Context) (int, error) {
		n := fetched.Add(1)
		<-gate
		return int(n), nil
	}

	gone, leave := context.WithCancel(context.Background())
	leave()
	if _, err := c.Get(gone, "a", fetch); !errors.Is(err, context.Canceled) {
		t.Fatalf("a caller that left got %v", err)
	}
	var callers sync.WaitGroup
	for range 10 {
		callers.Go(func() {
			if v, err := c.Get(context.Background(), "a", fetch); v != 1 || err != nil {
				t.Errorf("got %d, %v", v, err)
			}
		})
	}
	close(gate)
	callers.Wait()
	if v, _ := c.Get(context.Background(), "b", fetch); v != 2 {
		t.Fatalf("another key got %d", v)
	}
}

func TestForgetAlsoDropsARunningFetch(t *testing.T) {
	c := New[string, string](time.Minute)
	old := make(chan struct{})
	started := make(chan struct{})
	result := make(chan string)
	go func() {
		v, _ := c.Get(context.Background(), "a", func(context.Context) (string, error) {
			close(started)
			<-old
			return "before", nil
		})
		result <- v
	}()
	<-started
	c.Forget()
	after := func(context.Context) (string, error) { return "after", nil }
	if v, _ := c.Get(context.Background(), "a", after); v != "after" {
		t.Fatalf("got %q", v)
	}
	close(old)
	<-result
	if v, _ := c.Get(context.Background(), "a", after); v != "after" {
		t.Fatalf("the old fetch replaced the new answer: %q", v)
	}
}

func TestErrorsAndOldAnswersAreNotKept(t *testing.T) {
	c := New[string, int](20 * time.Millisecond)
	n := 0
	fetch := func(context.Context) (int, error) {
		n++
		if n == 1 {
			return 0, errors.New("down")
		}
		return n, nil
	}
	for i, want := range []int{0, 2, 2} {
		if v, _ := c.Get(context.Background(), "a", fetch); v != want {
			t.Fatalf("call %d: got %d, want %d", i, v, want)
		}
	}
	time.Sleep(30 * time.Millisecond)
	if v, _ := c.Get(context.Background(), "a", fetch); v != 3 {
		t.Fatalf("after it expired: got %d", v)
	}
}
