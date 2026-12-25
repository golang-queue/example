# example

[![Run Tests](https://github.com/golang-queue/example/actions/workflows/go.yml/badge.svg)](https://github.com/golang-queue/example/actions/workflows/go.yml)
[![Trivy Security Scan](https://github.com/golang-queue/example/actions/workflows/security.yml/badge.svg)](https://github.com/golang-queue/example/actions/workflows/security.yml)

Some examples using the [golang-queue](https://github.com/golang-queue/queue) package. They use the in-memory queue, so no external service is needed.

| Example | Shows | Run |
| --- | --- | --- |
| [task](./task/) | Run Go functions on a worker pool | `go run ./task` |
| [message](./message/) | Send serialized messages to a handler | `go run ./message` |
| [retry](./retry/) | Per-job retries and timeouts | `go run ./retry` |

Examples for other backends live in the `_example` directory of [NATS](https://github.com/golang-queue/nats/tree/main/_example), [NSQ](https://github.com/golang-queue/nsq/tree/main/_example), [RabbitMQ](https://github.com/golang-queue/rabbitmq/tree/main/_example), [Redis Pub/Sub](https://github.com/golang-queue/redisdb/tree/main/_example) and [Redis Streams](https://github.com/golang-queue/redisdb-stream/tree/main/_example).

## Testing

```sh
go test -race ./...
```
