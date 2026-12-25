// Command retry shows per-job retries and timeouts.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/golang-queue/queue"
	"github.com/golang-queue/queue/job"
)

var errTemporary = errors.New("temporary failure")

// run executes a single task with the given options and reports whether the
// job succeeded once all of its attempts are over.
func run(task job.TaskFunc, opts job.AllowOption) (bool, error) {
	done := make(chan struct{})

	// The callback runs once per job, after the final attempt.
	q := queue.NewPool(1, queue.WithAfterFn(func() { close(done) }))
	defer q.Release()

	if err := q.QueueTask(task, opts); err != nil {
		return false, fmt.Errorf("queue task: %w", err)
	}

	// Wait before releasing: a shutdown can cancel a job that is still retrying.
	<-done
	return q.SuccessTasks() == 1, nil
}

// flaky returns a task that fails the given number of times before succeeding,
// and a counter of its attempts. Read the counter only after the job is done.
func flaky(failures int) (job.TaskFunc, *int) {
	attempts := new(int)
	return func(context.Context) error {
		*attempts++
		if *attempts <= failures {
			return errTemporary
		}
		return nil
	}, attempts
}

// slow blocks until the job times out. Tasks should always honor ctx.Done().
func slow(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

func main() {
	task, attempts := flaky(2)
	ok, err := run(task, job.AllowOption{
		RetryCount: new(int64(3)),
		RetryDelay: new(100 * time.Millisecond),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("flaky task: success=%t attempts=%d\n", ok, *attempts)

	ok, err = run(slow, job.AllowOption{Timeout: new(200 * time.Millisecond)})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("slow task: success=%t\n", ok)
}
