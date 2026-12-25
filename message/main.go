// Command message sends serialized messages to a handler. The same message and
// handler shape works with the NSQ, NATS, Redis and RabbitMQ backends.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/golang-queue/queue"
	"github.com/golang-queue/queue/core"
)

type job struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}

// Bytes encodes the job and implements core.QueuedMessage.
func (j *job) Bytes() []byte {
	b, err := json.Marshal(j)
	if err != nil {
		panic(err)
	}
	return b
}

type result struct {
	text string
	err  error
}

// handle decodes a payload produced by job.Bytes.
func handle(payload []byte) (string, error) {
	var j job
	if err := json.Unmarshal(payload, &j); err != nil {
		return "", fmt.Errorf("decode job: %w", err)
	}
	return "Hi, " + j.Name + ", " + j.Message, nil
}

// run sends the messages through a pool and returns the handled results.
func run(workers int64, messages ...core.QueuedMessage) ([]string, error) {
	results := make(chan result, len(messages))

	q := queue.NewPool(workers, queue.WithFn(func(_ context.Context, m core.TaskMessage) error {
		text, err := handle(m.Payload())
		// Report failures too, so the caller never waits for a missing result.
		results <- result{text: text, err: err}
		return err
	}))
	defer q.Release()

	for _, m := range messages {
		if err := q.Queue(m); err != nil {
			return nil, fmt.Errorf("queue message: %w", err)
		}
	}

	out := make([]string, 0, len(messages))
	for range messages {
		r := <-results
		if r.err != nil {
			return nil, r.err
		}
		out = append(out, r.text)
	}
	return out, nil
}

func main() {
	var messages []core.QueuedMessage
	for i := range 20 {
		messages = append(messages, &job{
			Name:    "Gopher",
			Message: fmt.Sprintf("handle the job: %02d", i+1),
		})
	}

	results, err := run(5, messages...)
	if err != nil {
		log.Fatal(err)
	}
	for _, r := range results {
		fmt.Println("message:", r)
	}
}
