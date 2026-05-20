# Queue
> The simplest way to run reliable background jobs in containers.

## Vision

Queue is a lightweight, container-friendly background job runtime focused on developer experience, reliability, and operational simplicity.

Instead of being a generic message broker, Queue focuses on reliable task execution with built-in primitives like retries, DLQ, scheduling, rate limiting, and observability.

The goal is to provide:
- a minimal operational footprint
- simple deployment
- strong defaults
- modular architecture
- excellent developer experience

Queue should feel easy to:
- run locally
- deploy in Kubernetes
- embed into internal platforms
- extend with plugins/modules

---

# Problem

Today, developers often use systems like:
- Kafka
- RabbitMQ
- SQS
- NATS

These systems are powerful, but they solve transport problems more than execution problems.

Teams still need to implement:
- retries
- DLQ handling
- job replay
- concurrency limits
- idempotency
- observability
- scheduling
- worker lifecycle management
- backoff logic
- rate limiting

inside application code.

For many workloads, this introduces:
- unnecessary operational complexity
- infrastructure overhead
- duplicated logic
- inconsistent retry behavior
- poor observability

Many applications simply need:
> "execute this task reliably"

without operating a distributed event streaming platform.

---

# Goals

## Primary Goals

- Reliable task execution
- Minimal setup
- Container-first deployment
- Simple operational model
- Great developer experience
- Strong defaults
- Modular architecture

---

# Non Goals (initially)

Queue is NOT trying to become:
- a Kafka replacement
- a distributed event streaming platform
- a workflow orchestration engine
- a massive distributed systems project

Initially:
- single-node support is acceptable
- horizontal scaling can come later
- simplicity is preferred over maximum scalability

---

# Core Concepts

## Task

A serializable unit of work.

Example:
```json
{
  "type": "email.send",
  "payload": {
    "to": "user@example.com"
  }
}
```

---

## Processor

Processors execute tasks.

Example:
```go
type Processor interface {
    Name() string
    Process(ctx Context, job Job) error
}
```

---

## Queue Runtime

The runtime handles:
- retries
- leasing
- acknowledgements
- dead-letter queues
- visibility timeouts
- scheduling
- metrics
- graceful shutdown
- concurrency limits

Application code should only focus on business logic.

---

# Architecture

## Initial Transport

HTTP API.

Reasons:
- easy debugging
- curl friendly
- language agnostic
- simple adoption
- Kubernetes friendly

gRPC may be added later.

---

## Initial Storage

Storage should be pluggable.

Initial backends:
- SQLite
- PostgreSQL

Future:
- Redis
- NATS JetStream
- S3-backed payloads

---

# Why SQLite First?

SQLite provides:
- zero external dependencies
- local development simplicity
- single binary deployments
- sidecar-friendly architecture
- edge/small deployments

A single binary + SQLite mode should be a first-class experience.

---

# Reliability Features

## Retries

Built-in retry strategies:
- exponential backoff
- jitter
- max attempts
- retry classification

---

## Dead Letter Queue (DLQ)

Failed jobs can be:
- inspected
- replayed
- deleted
- retried manually

---

## Visibility Timeout / Leasing

Workers lease jobs temporarily.

If a worker crashes:
- the lease expires
- the task becomes available again

This prevents task loss.

---

## Idempotency

Optional idempotency keys:
```go
job.WithIdempotencyKey("payment-123")
```

---

## Graceful Shutdown

Workers should:
- finish active jobs
- stop leasing new jobs
- shutdown cleanly in containers

---

# Modular Philosophy

Queue should have a minimal core.

Additional functionality should be opt-in.

Example:
```go
queue.Use(
    retries.Module(),
    metrics.Module(),
    tracing.Module(),
    rateLimit.Module(),
)
```

---

# Potential Modules

## Initial Modules
- retries
- metrics
- tracing
- scheduling
- rate limiting

## Future Modules
- workflows
- cron
- webhooks
- Kafka bridge
- OpenTelemetry integration
- S3 payload storage
- dashboard auth
- multi-tenancy

---

# Developer Experience

Developer experience is a primary differentiator.

Example:
```go
queue.Register(SendEmailProcessor{})
```

or:

```go
queue.Handle("email.send", func(ctx Context, job Job) error {
    return sendEmail(job)
})
```

The runtime automatically handles:
- retries
- concurrency
- leasing
- DLQ
- metrics
- scheduling

---

# Operational Experience

Queue should be easy to:
- run locally
- deploy in Kubernetes
- inspect
- debug
- replay failed tasks

---

# UI / Dashboard

The initial UI should prioritize simplicity over frontend complexity.

## Proposed Stack
- server-side rendered HTML
- HTMX
- minimal JavaScript
- Go templates

Avoid a large SPA initially.

---

## Dashboard Features

Initial dashboard:
- queue list
- task list
- retry failed jobs
- inspect payloads
- execution history
- worker status

Future:
- metrics graphs
- traces
- live streaming updates
- RBAC/auth

---

# Kubernetes Direction

Queue should work well in containerized environments.

Initial considerations:
- stateless API nodes
- worker deployments
- graceful shutdown
- health endpoints
- Prometheus metrics

Future:
- Helm chart
- Operator
- autoscaling
- CRDs

---

# Proposed Milestones

# Milestone 1 — Minimal Runnable Queue

Goal:
A working single-node queue runtime.

Features:
- enqueue task
- worker registration
- SQLite backend
- leasing
- ack/nack
- retries
- visibility timeout

Success Criteria:
- can enqueue jobs
- jobs survive process restart
- retries work correctly

---

# Milestone 2 — Worker Reliability

Features:
- graceful shutdown
- exponential backoff
- concurrency control
- poison job handling
- DLQ

Success Criteria:
- worker crashes do not lose tasks
- failed jobs appear in DLQ
- retries are observable

---

# Milestone 3 — HTTP API

Features:
- enqueue endpoint
- queue inspection
- job inspection
- health endpoints

Success Criteria:
- full queue interaction via HTTP

---

# Milestone 4 — Dashboard

Stack:
- HTMX
- Go templates

Features:
- list queues
- inspect jobs
- replay jobs
- inspect failures

Success Criteria:
- operational debugging possible without DB access

---

# Milestone 5 — Metrics & Observability

Features:
- Prometheus metrics
- structured logging
- tracing hooks
- OpenTelemetry support

Success Criteria:
- observable in Kubernetes environments

---

# Milestone 6 — PostgreSQL Backend

Features:
- pluggable storage abstraction
- Postgres implementation

Success Criteria:
- multiple workers/processes operate safely

---

# Milestone 7 — Scheduling & Rate Limiting

Features:
- delayed jobs
- cron-like scheduling
- task rate limiting

Success Criteria:
- production-ready async job handling

---

# Future Ideas

Potential long-term ideas:
- DAG workflows
- fan-out/fan-in
- WASM processors
- multi-region queues
- event triggers
- SaaS hosted version
- workflow orchestration
- distributed scheduling

---

# Principles

Queue should prioritize:
- simplicity
- reliability
- operational clarity
- strong defaults
- composability
- developer happiness

Complexity should always be opt-in.

