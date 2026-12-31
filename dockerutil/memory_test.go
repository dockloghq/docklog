package dockerutil

import "testing"

func TestMemoryUsed(t *testing.T) {
	cases := []struct{ usage, cache, inactive, want uint64 }{
		{100, 30, 20, 70}, // cgroup v1
		{100, 0, 20, 80},  // cgroup v2
		{100, 0, 0, 100},
		{10, 0, 20, 10},
	}
	for _, tc := range cases {
		if got := MemoryUsed(tc.usage, tc.cache, tc.inactive); got != tc.want {
			t.Errorf("%+v: got %d", tc, got)
		}
	}
}
