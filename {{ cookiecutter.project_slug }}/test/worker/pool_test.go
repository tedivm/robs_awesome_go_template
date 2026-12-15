package worker_test

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"testing"

	"{{ cookiecutter.import_path }}/internal/worker"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPoolBasic(t *testing.T) {
	t.Parallel()
	pool := worker.NewPool(context.Background(), 2, slog.Default())
	pool.Start()

	var mu sync.Mutex
	results := make([]int, 0, 5)
	for i := 0; i < 5; i++ {
		i := i
		require.True(t, pool.Submit(func(ctx context.Context) error {
			mu.Lock()
			results = append(results, i)
			mu.Unlock()
			return nil
		}))
	}
	pool.Stop()
	require.Len(t, results, 5)
}

func TestPoolError(t *testing.T) {
	t.Parallel()
	pool := worker.NewPool(context.Background(), 1, slog.Default())
	pool.Start()
	require.True(t, pool.Submit(func(ctx context.Context) error {
		return errors.New("test error")
	}))
	pool.Stop()
	err := <-pool.Results()
	assert.Contains(t, err.Error(), "test error")
}

func TestPoolCancel(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	pool := worker.NewPool(ctx, 1, slog.Default())
	pool.Start()
	require.True(t, pool.Submit(func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	}))
	cancel()
	pool.Stop()
}

func TestPoolRecoversPanic(t *testing.T) {
	t.Parallel()
	pool := worker.NewPool(context.Background(), 1, slog.Default())
	pool.Start()
	require.True(t, pool.Submit(func(ctx context.Context) error {
		panic("boom")
	}))
	pool.Stop()
	err := <-pool.Results()
	assert.Contains(t, err.Error(), "boom")
}

func TestPoolStopIsIdempotent(t *testing.T) {
	t.Parallel()
	pool := worker.NewPool(context.Background(), 1, slog.Default())
	pool.Start()
	pool.Stop()
	pool.Stop()
	assert.False(t, pool.Submit(func(ctx context.Context) error { return nil }))
	select {
	case <-pool.Done():
	default:
		t.Fatal("Done should be closed after Stop")
	}
}
