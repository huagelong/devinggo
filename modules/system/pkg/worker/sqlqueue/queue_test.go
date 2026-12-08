package sqlqueue

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
)

type claimQueryCounter struct {
	count atomic.Int64
}

func (counter *claimQueryCounter) Write(data []byte) (int, error) {
	line := string(data)
	if strings.Contains(line, "SELECT ") && strings.Contains(line, "system_runtime_job") && strings.Contains(line, "lease_until <=") {
		counter.count.Add(1)
	}
	return len(data), nil
}

func TestDatabaseQueueIdlePollingAndWeights(t *testing.T) {
	if link := os.Getenv("DEVINGGO_SQLQUEUE_TEST_LINK"); link != "" {
		require.NoError(t, gdb.SetConfigGroup("default", gdb.ConfigGroup{{Link: link}}))
		t.Cleanup(func() { _ = g.DB().Close(context.Background()) })
	} else {
		setupSQLiteQueue(t)
	}
	ctx := t.Context()
	idleQueue := &queuePoll{name: "default", idleDelay: 40 * time.Second}
	started := time.Now()
	job, err := idleQueue.claim(ctx, "worker")
	require.NoError(t, err)
	require.Nil(t, job)
	require.Equal(t, time.Minute, idleQueue.idleDelay)
	require.False(t, idleQueue.nextPoll.Before(started.Add(time.Minute)))
	require.False(t, idleQueue.nextPoll.After(time.Now().Add(time.Minute)))

	queues := []string{"critical", "critical", "critical", "critical", "critical", "critical", "default", "default", "default", "low"}
	logger := glog.New()
	counter := &claimQueryCounter{}
	logger.SetWriter(counter)
	logger.SetStdoutPrint(false)
	g.DB().SetLogger(logger)
	g.DB().SetDebug(true)

	const idleWindow = 6500 * time.Millisecond
	idleCtx, cancelIdle := context.WithTimeout(ctx, idleWindow)
	defer cancelIdle()
	var unexpected atomic.Bool
	require.NoError(t, Run(idleCtx, asynq.HandlerFunc(func(context.Context, *asynq.Task) error {
		unexpected.Store(true)
		return nil
	}), 20, queues))
	require.False(t, unexpected.Load())
	idleQueries := counter.count.Load()
	t.Logf("idle claim queries in %s: %d", idleWindow, idleQueries)
	require.GreaterOrEqual(t, idleQueries, int64(3))
	require.LessOrEqual(t, idleQueries, int64(21))

	for _, queue := range []string{"critical", "default", "low"} {
		for range len(queues) {
			require.NoError(t, Enqueue(ctx, asynq.NewTask("test:weight", []byte(queue)), []asynq.Option{asynq.Queue(queue)}))
		}
	}
	workCtx, cancelWork := context.WithTimeout(ctx, 5*time.Second)
	defer cancelWork()
	var handled []string
	require.NoError(t, Run(workCtx, asynq.HandlerFunc(func(_ context.Context, task *asynq.Task) error {
		handled = append(handled, string(task.Payload()))
		if len(handled) == len(queues) {
			cancelWork()
		}
		return nil
	}), 1, queues))
	require.Equal(t, queues, handled)
}

func setupSQLiteQueue(t *testing.T) {
	t.Helper()
	link := "sqlite::@file(" + filepath.ToSlash(filepath.Join(t.TempDir(), "runtime.sqlite")) + ")?busy_timeout=5000&journal_mode=WAL"
	require.NoError(t, gdb.SetConfigGroup("default", gdb.ConfigGroup{{Link: link}}))
	t.Cleanup(func() { _ = g.DB().Close(context.Background()) })
	ctx := t.Context()
	for _, name := range []string{"20261207130000_runtime_without_redis.up.sql", "20261207150000_runtime_queue_monitor.up.sql"} {
		ddl, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "..", "resource", "migrations", "sqlite", name))
		require.NoError(t, err)
		_, err = g.DB().Exec(ctx, string(ddl))
		require.NoError(t, err)
	}
}

func TestDatabaseQueueRecoveryAndScheduleDeduplication(t *testing.T) {
	setupSQLiteQueue(t)
	ctx := t.Context()

	task := asynq.NewTask("smoke", []byte("{}"))
	opts := []asynq.Option{asynq.TaskID("recovery"), asynq.ProcessIn(time.Hour), asynq.Retention(time.Hour)}
	require.NoError(t, Enqueue(ctx, task, opts))
	require.ErrorIs(t, Enqueue(ctx, task, opts), asynq.ErrTaskIDConflict)

	job, err := claim(ctx, "default", "too-early")
	require.NoError(t, err)
	require.Nil(t, job)
	_, err = Model(ctx).Where("job_id", "recovery").Update(g.Map{"available_at": time.Now().Add(-time.Second).UnixMilli()})
	require.NoError(t, err)
	first, err := claim(ctx, "default", "first")
	require.NoError(t, err)
	require.NotNil(t, first)
	second, err := claim(ctx, "default", "second")
	require.NoError(t, err)
	require.Nil(t, second)
	_, err = Model(ctx).Where("job_id", first.JobID).Update(g.Map{"lease_until": time.Now().Add(-time.Second).UnixMilli()})
	require.NoError(t, err)
	second, err = claim(ctx, "default", "second")
	require.NoError(t, err)
	require.NotNil(t, second)
	require.Equal(t, 2, second.Attempts)
	require.NoError(t, complete(ctx, first, "first", nil))
	require.NoError(t, complete(ctx, second, "second", errors.New("retry this task")))
	state, err := Model(ctx).Where("job_id", first.JobID).Value("status")
	require.NoError(t, err)
	require.Equal(t, "retry", state.String())

	// A stale lease completion must not count. A retried attempt counts once.
	now := time.Now()
	require.NoError(t, Enqueue(ctx, task, []asynq.Option{asynq.TaskID("success")}))
	success, err := claim(ctx, "default", "success-owner")
	require.NoError(t, err)
	require.NotNil(t, success)
	require.NoError(t, complete(ctx, success, "success-owner", nil))
	left, err := Model(ctx).Where("job_id", "success").Count()
	require.NoError(t, err)
	require.Zero(t, left)
	stats, err := ReadStats(ctx, "default", now)
	require.NoError(t, err)
	require.Len(t, stats, 2)
	for _, stat := range stats {
		require.Equal(t, 2, stat.Processed)
		require.Equal(t, 1, stat.Failed)
	}

	worker := newWorkerInstance(4, []string{"default", "default", "critical"})
	require.NoError(t, writeWorkerHeartbeat(ctx, worker, now, 2))
	live, err := ReadWorkers(ctx, now)
	require.NoError(t, err)
	require.Len(t, live, 1)
	require.Equal(t, worker.WorkerID, live[0].WorkerID)
	require.Equal(t, 2, live[0].ActiveCount)
	require.JSONEq(t, "{\"default\":2,\"critical\":1}", live[0].Queues)
	require.NoError(t, CleanMonitor(ctx, now.Add(91*24*time.Hour)))
	live, err = ReadWorkers(ctx, now)
	require.NoError(t, err)
	require.Empty(t, live)
	stats, err = ReadStats(ctx, "default", now)
	require.NoError(t, err)
	require.Len(t, stats, 1)
	require.True(t, stats[0].Cumulative())
	require.Equal(t, 2, stats[0].Processed)

	unique := []asynq.Option{asynq.TaskID("unique-first"), asynq.Unique(time.Hour)}
	require.NoError(t, Enqueue(ctx, task, unique))
	require.ErrorIs(t, Enqueue(ctx, task, []asynq.Option{asynq.TaskID("unique-second"), asynq.Unique(time.Hour)}), asynq.ErrDuplicateTask)

	now = time.Now().Truncate(time.Minute)
	schedule := func(ctx context.Context, at time.Time) error {
		return Schedule(ctx, 10, func(after time.Time) time.Time { return after.Add(time.Minute) }, at,
			func(slot time.Time) (*asynq.Task, []asynq.Option) {
				return task, []asynq.Option{asynq.TaskID("scheduled")}
			})
	}
	require.NoError(t, schedule(ctx, now))
	start := make(chan struct{})
	results := make(chan error, 2)
	for range 2 {
		go func() {
			<-start
			results <- schedule(ctx, now.Add(time.Minute))
		}()
	}
	close(start)
	for range 2 {
		require.NoError(t, <-results)
	}
	count, err := Model(ctx).Where("job_id", "scheduled").Count()
	require.NoError(t, err)
	require.Equal(t, 1, count)
}

func TestSQLiteFirstScheduleWaitsForConcurrentWriter(t *testing.T) {
	setupSQLiteQueue(t)
	ctx := t.Context()
	pool, err := g.DB().Master()
	require.NoError(t, err)
	writer, err := pool.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer writer.Rollback()

	_, err = writer.ExecContext(ctx, "INSERT INTO system_runtime_schedule (cron_id, scheduled_at) VALUES (1, 1)")
	require.NoError(t, err)

	now := time.Now()
	result := make(chan error, 1)
	go func() {
		result <- Schedule(ctx, 2, func(after time.Time) time.Time {
			return after.Add(time.Minute)
		}, now, func(time.Time) (*asynq.Task, []asynq.Option) {
			return asynq.NewTask("unexpected", nil), nil
		})
	}()
	select {
	case err := <-result:
		t.Fatalf("first schedule returned before the writer committed: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	require.NoError(t, writer.Commit())
	require.NoError(t, <-result)

	cursor, err := g.DB().Model("system_runtime_schedule").Ctx(ctx).Where("cron_id", 2).Value("scheduled_at")
	require.NoError(t, err)
	require.Equal(t, now.UnixMilli(), cursor.Int64())
}
