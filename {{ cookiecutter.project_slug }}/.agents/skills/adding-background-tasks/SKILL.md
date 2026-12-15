---
name: adding-background-tasks
description: Add worker pool tasks or Asynq distributed tasks, handlers, enqueueing, and tests.
license: MIT
compatibility: Requires Go {{ cookiecutter.go_version }} and Asynq.
---

# Adding Background Tasks

Background work uses `internal/worker`: a panic-safe Go pool for in-process
work and Asynq for distributed Redis-backed queues.

## Worker pool

```go
pool := worker.NewPool(ctx, 4, logger)
pool.Start()
ok := pool.Submit(func(ctx context.Context) error {
    return doWork(ctx)
})
pool.TrySubmit(otherTask) // non-blocking when the queue is full
pool.Stop()               // idempotent; cancels context and drains workers
```

`Stop` cancels the context before waiting so tasks blocked on `ctx.Done()` can
return. Panics are recovered and reported as errors on `Results()`.

## Asynq tasks

Define a task type and handler in `internal/worker` (see `asynq_task.go`),
register it in `NewMux` (`asynq_server.go`), and enqueue it with a client:

```go
const TaskTypeSendEmail = "email:send"

func NewSendEmailTask(to string) (*asynq.Task, error) {
    payload, err := json.Marshal(map[string]string{"to": to})
    if err != nil {
        return nil, fmt.Errorf("marshal email payload: %w", err)
    }
    return asynq.NewTask(TaskTypeSendEmail, payload,
        asynq.MaxRetry(3),
        asynq.Queue("default"),
        asynq.Timeout(2*time.Minute),
    ), nil
}

func SendEmailHandler(logger *slog.Logger) asynq.Handler {
    return asynq.HandlerFunc(func(ctx context.Context, t *asynq.Task) error {
        var payload struct{ To string `json:"to"` }
        if err := json.Unmarshal(t.Payload(), &payload); err != nil {
            return fmt.Errorf("unmarshal payload: %w", err)
        }
        logger.Info("sending email", slog.String("to", payload.To))
        return nil
    })
}
```

Register the handler in `NewMux`:

```go
mux := asynq.NewServeMux()
mux.Handle(TaskTypeDataProcess, DataProcessHandler(logger))
mux.Handle(TaskTypeSendEmail, SendEmailHandler(logger))
```

Enqueue from a service or command-created client:

```go
client := asynq.NewClient(asynq.RedisClientOpt{Addr: cfg.Redis.Addr})
defer client.Close()
task, err := NewSendEmailTask("user@example.com")
if err != nil {
    return err
}
_, err = client.Enqueue(task, asynq.ProcessIn(time.Minute))
```

Valid task options include `MaxRetry`, `Queue`, `TaskID`, `Timeout`,
`Deadline`, `Unique`, `ProcessAt`, `ProcessIn`, and `Retention`. Process
Within/When helpers from older versions do not exist. To skip retries return an
error wrapping `asynq.SkipRetry`.

## Wiring and tests

- `worker.NewServer(redisConnOpt, logger)` accepts an `asynq.RedisConnOpt`
  (for example `asynq.RedisClientOpt`). `cmd/worker` starts it with
  `srv.Start(mux)` and calls `srv.Shutdown()` on signal; the web app also starts
  it when Redis is configured and stops it during ordered shutdown.
- The web process only starts Asynq if `redis.addr` is non-empty; `cmd/worker`
  requires it.
- Test the handler directly by invoking `ProcessTask` with a constructed task,
  and test pool behavior with cancellation, panic, and idempotent stop cases.
{% if cookiecutter.include_orm == "y" and cookiecutter.include_docker == "y" and (cookiecutter.include_web == "y" or cookiecutter.include_cli == "y") %}
- Run PostgreSQL-backed tests with `just test-postgres`.
{% endif %}

```bash
just run-workers
just test
```
