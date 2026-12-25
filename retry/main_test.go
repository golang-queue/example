package main

import (
	"testing"
	"time"

	"github.com/golang-queue/queue/job"
)

func TestRunRetry(t *testing.T) {
	for _, tc := range []struct {
		name         string
		failures     int
		retries      int64
		wantOK       bool
		wantAttempts int
	}{
		{"succeeds first time", 0, 3, true, 1},
		{"recovers within retries", 2, 3, true, 3},
		{"recovers on last retry", 3, 3, true, 4},
		{"exhausts retries", 10, 3, false, 4},
		{"no retries", 1, 0, false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			task, attempts := flaky(tc.failures)
			ok, err := run(task, job.AllowOption{
				RetryCount: new(tc.retries),
				RetryDelay: new(time.Millisecond),
			})
			if err != nil {
				t.Fatalf("run: %v", err)
			}
			if ok != tc.wantOK || *attempts != tc.wantAttempts {
				t.Errorf("got success=%t attempts=%d, want success=%t attempts=%d",
					ok, *attempts, tc.wantOK, tc.wantAttempts)
			}
		})
	}
}

func TestRunTimeout(t *testing.T) {
	ok, err := run(slow, job.AllowOption{Timeout: new(20 * time.Millisecond)})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if ok {
		t.Error("job succeeded, want a timeout failure")
	}
}
