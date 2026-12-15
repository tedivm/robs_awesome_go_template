# Workers

Background work is handled by a local Go worker pool and, for distributed queues, [Asynq](https://github.com/hibiken/asynq).

## Go worker pool

`internal/worker/pool.go` provides a panic-safe pool:

```go
pool := worker.NewPool(ctx, 4, logger)
pool.Start()
if !pool.Submit(func(ctx context.Context) error {
    return doWork(ctx)
}) {
    // pool is shutting down
}
pool.Stop() // idempotent; cancels context before waiting; drains workers
```

Use `TrySubmit` when the caller must not block on a full queue. Task errors are logged and sent on `Results()` on a best-effort basis; `Stop` closes `Results` and `Done` after all workers finish. A panic in a task is recovered, logged, and reported as an error.

## Asynq tasks

`internal/worker/asynq_server.go` configures the server (`NewServer`) and registers handlers in `NewMux`. The template registers `TaskTypeDataProcess` with `DataProcessHandler`; `cmd/worker` starts it when `redis.addr` is configured. The web process also starts the in-process server when ORM/workers are enabled and stops it during ordered shutdown.

```go
redisOpt := asynq.RedisClientOpt{Addr: "localhost:6379"}
srv := worker.NewServer(redisOpt, logger)
mux := worker.NewMux(logger)
if err := srv.Start(mux); err != nil {
    return fmt.Errorf("start worker: %w", err)
}
// on shutdown:
srv.Shutdown()
```

Create a task and enqueue it with a client:

```go
client := asynq.NewClient(asynq.RedisClientOpt{Addr: "localhost:6379"})
defer client.Close()

task, err := worker.NewDataProcessTask(itemID)
if err != nil {
    return err
}
_, err = client.Enqueue(task,
    asynq.Queue("default"),
    asynq.MaxRetry(3),
    asynq.Timeout(10*time.Minute),
)
```

Available task options include `MaxRetry`, `Queue`, `TaskID`, `Timeout`, `Deadline`, `Unique`, `ProcessAt`, `ProcessIn`, and `Retention`. To skip retries return an error wrapping `asynq.SkipRetry`:

```go
return fmt.Errorf("invalid payload: %w", asynq.SkipRetry)
```

## Scheduling

The Asynq scheduler registers cron entries:

```go
scheduler := asynq.NewScheduler(asynq.RedisClientOpt{Addr: "localhost:6379"}, nil)
if _, err := scheduler.Register("0 * * * *", task); err != nil {
    return err
}
go func() { _ = scheduler.Run() }()
```

## Redis and tests

- Leave `redis.addr` empty to disable the Asynq server in the web process; the worker command requires it.
- `just run-workers` runs the worker entry point.
- Test task handlers with table-driven tests and a mock `asynq.Task` payload; `test/worker/pool_test.go` covers pool cancellation, panic recovery, idempotent stop, and submit-after-stop.
