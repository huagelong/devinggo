package sqlqueue

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/hibiken/asynq"
	"github.com/satori/go.uuid"
)

var errTaskLeaseLost = errors.New("task lease lost")

const (
	pollInterval        = 200 * time.Millisecond
	maxIdlePollInterval = time.Minute
)

type queuePoll struct {
	name      string
	mu        sync.Mutex
	nextPoll  time.Time
	idleDelay time.Duration
}

func (queue *queuePoll) claim(ctx context.Context, owner string) (*Job, error) {
	queue.mu.Lock()
	defer queue.mu.Unlock()
	now := time.Now()
	if ctx.Err() != nil || now.Before(queue.nextPoll) {
		return nil, nil
	}
	job, err := claim(ctx, queue.name, owner)
	switch {
	case err != nil:
		queue.nextPoll = now.Add(pollInterval)
	case job == nil:
		queue.idleDelay = min(maxIdlePollInterval, max(pollInterval, queue.idleDelay*2))
		queue.nextPoll = now.Add(queue.idleDelay)
	default:
		queue.idleDelay = 0
		queue.nextPoll = time.Time{}
	}
	return job, err
}

func Run(ctx context.Context, handler asynq.Handler, concurrency int, queues []string) error {
	concurrency = max(concurrency, 1)
	instance := newWorkerInstance(concurrency, queues)
	if err := writeWorkerHeartbeat(ctx, instance, time.Now(), 0); err != nil {
		return fmt.Errorf("register SQL worker: %w", err)
	}

	polls := make([]*queuePoll, len(queues))
	byName := make(map[string]*queuePoll, len(queues))
	for index, name := range queues {
		if byName[name] == nil {
			byName[name] = &queuePoll{name: name}
		}
		polls[index] = byName[name]
	}

	var active atomic.Int64
	var workers sync.WaitGroup
	workers.Go(func() { heartbeatWorker(ctx, instance, &active) })
	for offset := range concurrency {
		workers.Go(func() {
			consume(ctx, handler, polls, offset, &active)
		})
	}
	workers.Wait()
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return removeWorker(cleanupCtx, instance.WorkerID)
}

func consume(ctx context.Context, handler asynq.Handler, queues []*queuePoll, offset int, active *atomic.Int64) {
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for ctx.Err() == nil {
		var job *Job
		owner := uuid.NewV4().String()
		for index := range queues {
			queue := queues[(offset+index)%len(queues)]
			var err error
			job, err = queue.claim(ctx, owner)
			if err != nil {
				slog.ErrorContext(ctx, "claim SQL task", "error", err)
				break
			}
			if job != nil {
				offset = (offset + index + 1) % len(queues)
				break
			}
		}
		if job != nil {
			active.Add(1)
			run(ctx, handler, job, owner)
			active.Add(-1)
			continue
		}
		select {
		case <-ctx.Done():
		case <-ticker.C:
		}
	}
}

func run(workerCtx context.Context, handler asynq.Handler, job *Job, owner string) {
	ctx, release := context.WithCancelCause(workerCtx)
	defer release(nil)
	if job.TimeoutMs > 0 {
		var stop context.CancelFunc
		ctx, stop = context.WithTimeout(ctx, time.Duration(job.TimeoutMs)*time.Millisecond)
		defer stop()
	}
	if job.DeadlineAt > 0 {
		var stop context.CancelFunc
		ctx, stop = context.WithDeadline(ctx, time.UnixMilli(job.DeadlineAt))
		defer stop()
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		renew(ctx, job, owner, release)
	}()
	err := call(ctx, handler, job)
	taskErr := ctx.Err()
	shuttingDown := taskErr == context.Canceled &&
		workerCtx.Err() == context.Canceled && context.Cause(ctx) != errTaskLeaseLost
	if err == nil && !shuttingDown {
		err = taskErr
	}
	release(nil)
	<-done
	writeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if shuttingDown && errors.Is(err, context.Canceled) && !errors.Is(err, asynq.SkipRetry) {
		if err := releaseClaim(writeCtx, job, owner); err != nil {
			slog.ErrorContext(writeCtx, "release SQL task on shutdown", "error", err)
		}
		return
	}
	if err := complete(writeCtx, job, owner, err); err != nil {
		slog.ErrorContext(writeCtx, "complete SQL task", "error", err)
	}
}

func renew(ctx context.Context, job *Job, owner string, stop context.CancelCauseFunc) {
	ticker := time.NewTicker(leaseDuration / 3)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			result, err := owned(Model(ctx), job, owner).WhereGT("lease_until", now.UnixMilli()).Update(g.Map{"lease_until": now.Add(leaseDuration).UnixMilli()})
			if err == nil {
				var count int64
				count, err = result.RowsAffected()
				if err == nil && count == 0 {
					err = errTaskLeaseLost
				}
			}
			if err != nil {
				stop(errTaskLeaseLost)
				return
			}
		}
	}
}

func call(ctx context.Context, handler asynq.Handler, job *Job) (err error) {
	defer func() {
		if panicValue := recover(); panicValue != nil {
			err = fmt.Errorf("task panic: %v", panicValue)
		}
	}()
	if err := ctx.Err(); err != nil {
		return err
	}
	if job.Attempts > job.MaxRetry+1 {
		return fmt.Errorf("task lease expired after final attempt: %w", asynq.SkipRetry)
	}
	return handler.ProcessTask(ctx, asynq.NewTask(job.TaskType, []byte(job.Payload)))
}
