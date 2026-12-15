package worker

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
)

// Task represents a unit of work.
type Task func(ctx context.Context) error

// Pool is a worker pool for CPU-bound tasks.
type Pool struct {
	ctx      context.Context
	cancel   context.CancelFunc
	size     int
	logger   *slog.Logger
	tasks    chan Task
	results  chan error
	wg       sync.WaitGroup
	done     chan struct{}
	stopOnce sync.Once
	mu       sync.RWMutex
	stopped  bool
}

// NewPool creates a new worker pool with the given size.
func NewPool(ctx context.Context, size int, logger *slog.Logger) *Pool {
	if logger == nil {
		logger = slog.Default()
	}
	ctx, cancel := context.WithCancel(ctx)
	return &Pool{
		ctx:     ctx,
		cancel:  cancel,
		size:    size,
		logger:  logger,
		tasks:   make(chan Task, size*10),
		results: make(chan error, size*10),
		done:    make(chan struct{}),
	}
}

// Start launches worker goroutines.
func (p *Pool) Start() {
	for i := 0; i < p.size; i++ {
		p.wg.Add(1)
		go p.work()
	}
}

func (p *Pool) work() {
	defer p.wg.Done()
	for task := range p.tasks {
		p.run(task)
	}
}

func (p *Pool) run(task Task) {
	defer func() {
		if r := recover(); r != nil {
			err := fmt.Errorf("worker panic: %v", r)
			p.logger.Error("worker panic", "panic", r)
			p.report(err)
		}
	}()
	if err := task(p.ctx); err != nil {
		err = fmt.Errorf("task failed: %w", err)
		p.logger.Error("worker task failed", "error", err)
		p.report(err)
	}
}

func (p *Pool) report(err error) {
	select {
	case p.results <- err:
	default:
		// Results channel is full and no one is reading; the error was logged.
	}
}

// Submit adds a task to the pool. Returns false if the pool is shutting down.
func (p *Pool) Submit(task Task) bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.stopped {
		return false
	}
	select {
	case p.tasks <- task:
		return true
	case <-p.ctx.Done():
		return false
	}
}

// TrySubmit adds a task without blocking if the queue is full or the pool is
// shutting down.
func (p *Pool) TrySubmit(task Task) bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.stopped {
		return false
	}
	select {
	case p.tasks <- task:
		return true
	case <-p.ctx.Done():
		return false
	default:
		return false
	}
}

// Results returns a read-only channel for task errors. It is closed after Stop
// has drained all workers.
func (p *Pool) Results() <-chan error {
	return p.results
}

// Stop gracefully shuts down the pool. It is safe to call more than once.
func (p *Pool) Stop() {
	p.stopOnce.Do(func() {
		p.mu.Lock()
		p.stopped = true
		close(p.tasks)
		p.mu.Unlock()

		// Cancel before waiting so tasks blocked on the context can return.
		p.cancel()
		p.wg.Wait()
		close(p.results)
		close(p.done)
	})
}

// Done returns a channel that closes when the pool has fully stopped.
func (p *Pool) Done() <-chan struct{} {
	return p.done
}
