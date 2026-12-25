package main

import (
	"fmt"
	"slices"
	"testing"
)

func TestRun(t *testing.T) {
	for _, tc := range []struct {
		name    string
		workers int64
		n       int
	}{
		{"no tasks", 2, 0},
		{"single worker", 1, 10},
		{"more tasks than workers", 5, 100},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := run(tc.workers, tc.n)
			if err != nil {
				t.Fatalf("run: %v", err)
			}

			want := make([]string, 0, tc.n)
			for i := range tc.n {
				want = append(want, fmt.Sprintf("Hi Gopher, handle the job: %02d", i))
			}
			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}
