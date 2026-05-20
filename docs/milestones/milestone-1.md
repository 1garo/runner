# Milestone 1 - Minimal Runnable Queue

Goal:
Build the smallest single-node queue runtime that can enqueue jobs, lease them, execute them through a worker, and survive restarts.

Scope:
- one binary with runtime modes: `serve`, `worker`, and `all`
- HTTP API entrypoint for enqueueing jobs and checking health
- minimal job domain model
- in-memory processor registry
- SQLite storage boundary
- enqueue path
- lease / ack / nack shape
- visibility timeout shape
- retry counters and attempt bookkeeping
- worker polling loop that reads jobs from storage and executes registered processors

Minimal runtime shape:

```text
cmd/runner/
internal/app/
internal/httpapi/
internal/worker/
internal/queue/
internal/storage/
internal/storage/sqlite/
internal/domain/
```

Minimal API surface:

```go
type Job struct {
    ID       string
    Type     string
    Payload  []byte
    Attempts int
}

type Processor interface {
    Name() string
    Process(ctx context.Context, job Job) error
}

type Registry map[string]Processor

type Store interface {
    Enqueue(ctx context.Context, job Job) error
    Lease(ctx context.Context) (Job, error)
    Ack(ctx context.Context, id string) error
    Nack(ctx context.Context, id string, retryAt time.Time) error
}
```

Behavioral flow:
1. Client sends an HTTP enqueue request.
2. HTTP validates the request and writes a job record to SQLite.
3. Worker loop queries for available jobs.
4. Worker leases a job so another worker cannot take it.
5. Worker resolves the processor from the registry and executes it.
6. Worker marks the job `ack` on success or `nack`/retry on failure.

Suggested implementation order:
1. Define the job and storage contracts.
2. Wire the HTTP routes for enqueue and health checks.
3. Implement the SQLite store and basic schema.
4. Add leasing and acknowledgement flow.
5. Add retry and visibility timeout behavior.
6. Add the worker polling loop and processor execution.
7. Add a tiny runnable app bootstrap.

Out of scope for this milestone:
- DLQ
- dead-letter inspection UI
- worker concurrency tuning
- graceful shutdown polish
- metrics and tracing
- PostgreSQL implementation
- plugin/module framework
- dashboard UI
- scheduling/cron
