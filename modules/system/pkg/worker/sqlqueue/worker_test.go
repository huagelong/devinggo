package sqlqueue

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
)

func TestWorkerShutdownRequeuesCanceledTask(t *testing.T) {
	for _, previousFailure := range []bool{false, true} {
		t.Run(fmt.Sprintf("previous failure=%t", previousFailure), func(t *testing.T) {
			setupSQLiteQueue(t)
			ctx := t.Context()
			task := asynq.NewTask("shutdown-test", []byte("payload"))
			maxRetry := 0
			if previousFailure {
				maxRetry = 1
			}
			require.NoError(t, Enqueue(ctx, task, []asynq.Option{
				asynq.MaxRetry(maxRetry), asynq.Retention(time.Hour),
			}))
			lastError := ""
			if previousFailure {
				first, err := claim(ctx, "default", "first")
				require.NoError(t, err)
				require.NotNil(t, first)
				lastError = "previous failure"
				require.NoError(t, complete(ctx, first, "first", errors.New(lastError)))
				_, err = Model(ctx).Where("job_id", first.JobID).Update(g.Map{"available_at": 0})
				require.NoError(t, err)
			}

			job, err := claim(ctx, "default", "stopping")
			require.NoError(t, err)
			require.NotNil(t, job)
			require.Equal(t, maxRetry+1, job.Attempts)
			before, err := ReadStats(ctx, "default", time.Now())
			require.NoError(t, err)
			workerCtx, stop := context.WithCancel(ctx)
			defer stop()
			run(workerCtx, asynq.HandlerFunc(func(taskCtx context.Context, _ *asynq.Task) error {
				stop()
				return fmt.Errorf("interrupted: %w", taskCtx.Err())
			}), job, "stopping")

			after, err := ReadStats(ctx, "default", time.Now())
			require.NoError(t, err)
			require.ElementsMatch(t, before, after)
			reclaimed, err := claim(ctx, "default", "replacement")
			require.NoError(t, err)
			require.NotNil(t, reclaimed, "the replacement must be able to claim the task immediately")
			require.Equal(t, job.JobID, reclaimed.JobID)
			require.Equal(t, maxRetry+1, reclaimed.Attempts)
			require.Equal(t, lastError, reclaimed.LastError)
			require.Equal(t, job.RetentionMs, reclaimed.RetentionMs)
			called := false
			run(ctx, asynq.HandlerFunc(func(_ context.Context, task *asynq.Task) error {
				called = true
				require.Equal(t, []byte("payload"), task.Payload())
				return nil
			}), reclaimed, "replacement")
			require.True(t, called)
			status, err := Model(ctx).Where("job_id", job.JobID).Value("status")
			require.NoError(t, err)
			require.Equal(t, "completed", status.String())
			stats, err := ReadStats(ctx, "default", time.Now())
			require.NoError(t, err)
			for _, stat := range stats {
				require.Equal(t, maxRetry+1, stat.Processed)
				require.Equal(t, maxRetry, stat.Failed)
			}
		})
	}
}

func TestWorkerSettlesResultDuringShutdown(t *testing.T) {
	for _, test := range []struct {
		name    string
		timeout time.Duration
		handler func(context.Context, context.CancelFunc) error
		status  string
		fail    int
	}{
		{
			name: "success",
			handler: func(_ context.Context, stop context.CancelFunc) error {
				stop()
				return nil
			},
			status: "completed",
		},
		{
			name: "handler failure",
			handler: func(_ context.Context, stop context.CancelFunc) error {
				stop()
				return errors.New("handler failed")
			},
			status: "archived",
			fail:   1,
		},
		{
			name:    "task timeout",
			timeout: 25 * time.Millisecond,
			handler: func(ctx context.Context, stop context.CancelFunc) error {
				<-ctx.Done()
				stop()
				return ctx.Err()
			},
			status: "archived",
			fail:   1,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			setupSQLiteQueue(t)
			ctx := t.Context()
			require.NoError(t, Enqueue(ctx, asynq.NewTask("shutdown-test", nil), []asynq.Option{
				asynq.MaxRetry(0), asynq.Retention(time.Hour), asynq.Timeout(test.timeout),
			}))
			job, err := claim(ctx, "default", "owner")
			require.NoError(t, err)
			require.NotNil(t, job)

			workerCtx, stop := context.WithCancel(ctx)
			defer stop()
			run(workerCtx, asynq.HandlerFunc(func(taskCtx context.Context, _ *asynq.Task) error {
				return test.handler(taskCtx, stop)
			}), job, "owner")

			var stored Job
			require.NoError(t, Model(ctx).Where("job_id", job.JobID).Scan(&stored))
			require.Equal(t, test.status, stored.Status)
			require.Equal(t, 1, stored.Attempts)
			stats, err := ReadStats(ctx, "default", time.Now())
			require.NoError(t, err)
			require.NotEmpty(t, stats)
			for _, stat := range stats {
				require.Equal(t, 1, stat.Processed)
				require.Equal(t, test.fail, stat.Failed)
			}
		})
	}
}

func TestWorkerShutdownRespectsLeaseOwnership(t *testing.T) {
	for _, reclaim := range []bool{false, true} {
		t.Run(fmt.Sprintf("reclaimed=%t", reclaim), func(t *testing.T) {
			setupSQLiteQueue(t)
			ctx := t.Context()
			require.NoError(t, Enqueue(ctx, asynq.NewTask("shutdown-test", nil), nil))
			job, err := claim(ctx, "default", "original")
			require.NoError(t, err)
			require.NotNil(t, job)
			_, err = Model(ctx).Where("job_id", job.JobID).Update(g.Map{"lease_until": 0})
			require.NoError(t, err)
			wantOwner, wantAttempts := "original", 1
			if reclaim {
				replacement, err := claim(ctx, "default", "replacement")
				require.NoError(t, err)
				require.NotNil(t, replacement)
				wantOwner, wantAttempts = "replacement", 2
			}

			workerCtx, stop := context.WithCancel(ctx)
			stop()
			run(workerCtx, asynq.HandlerFunc(func(context.Context, *asynq.Task) error {
				t.Fatal("a canceled worker must not start the handler")
				return nil
			}), job, "original")

			row, err := Model(ctx).Where("job_id", job.JobID).One()
			require.NoError(t, err)
			require.Equal(t, "active", row["status"].String())
			require.Equal(t, wantOwner, row["lease_owner"].String())
			require.Equal(t, wantAttempts, row["attempts"].Int())
		})
	}
}
