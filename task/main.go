// Command task runs plain Go functions on an in-memory worker pool.
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/golang-queue/queue"
)

// run submits n tasks to a pool of the given size and returns their results.
// Tasks run concurrently, so the order of the results is not guaranteed.
func run(workers int64, n int) ([]string, error) {
	// Buffered for every task, so a task never blocks on sending its result.
	results := make(chan string, n)

	q := queue.NewPool(workers)
	// Stop accepting tasks and wait for the workers to exit.
	defer q.Release()

	for i := range n {
		if err := q.QueueTask(func(context.Context) error {
			results <- fmt.Sprintf("Hi Gopher, handle the job: %02d", i)
			return nil
		}); err != nil {
			return nil, fmt.Errorf("queue task %d: %w", i, err)
		}
	}

	out := make([]string, 0, n)
	for range n {
		out = append(out, <-results)
	}
	return out, nil
}

func main() {
	results, err := run(5, 20)
	if err != nil {
		log.Fatal(err)
	}
	for _, r := range results {
		fmt.Println("message:", r)
	}
}
