package system

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"devinggo/modules/system/model/res"
	"devinggo/modules/system/pkg/worker/sqlqueue"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
)

func TestDatabaseQueueMonitorListsQueuesFromLiveWorkers(t *testing.T) {
	ctx := t.Context()
	originalAdapter := g.Cfg().GetAdapter()
	adapter, err := gcfg.NewAdapterContent(`{"redis":{"enabled":false}}`)
	require.NoError(t, err)
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() { g.Cfg().SetAdapter(originalAdapter) })

	originalDBConfig := gdb.GetConfig("default")
	link := "sqlite::@file(" + filepath.ToSlash(filepath.Join(t.TempDir(), "runtime.sqlite")) + ")"
	require.NoError(t, gdb.SetConfigGroup("default", gdb.ConfigGroup{{Link: link}}))
	db := g.DB()
	t.Cleanup(func() {
		require.NoError(t, db.Close(context.Background()))
		require.NoError(t, gdb.SetConfigGroup("default", originalDBConfig))
	})
	for _, name := range []string{"20261207130000_runtime_without_redis.up.sql", "20261207150000_runtime_queue_monitor.up.sql"} {
		ddl, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "resource", "migrations", "sqlite", name))
		require.NoError(t, err)
		_, err = db.Exec(ctx, string(ddl))
		require.NoError(t, err)
	}

	monitor := NewQueueMonitor()
	queues, err := monitor.ListQueues(ctx)
	require.NoError(t, err)
	require.Empty(t, queues)

	now := time.Now()
	for _, worker := range []struct {
		id         string
		queues     string
		leaseUntil time.Time
	}{
		{"worker-a", `{"default":3,"critical":1}`, now.Add(time.Hour)},
		{"worker-b", `{"default":1}`, now.Add(time.Hour)},
		{"expired", `{"expired-only":1}`, now.Add(-time.Hour)},
	} {
		_, err := db.Model("system_runtime_queue_worker").Ctx(ctx).Data(g.Map{
			"worker_id": worker.id, "host_name": worker.id, "pid": 1, "concurrency": 1,
			"queues": worker.queues, "started_at": now.UnixMilli(), "lease_until": worker.leaseUntil.UnixMilli(),
			"active_count": 0,
		}).Insert()
		require.NoError(t, err)
	}

	queues, err = monitor.ListQueues(ctx)
	require.NoError(t, err)
	require.Len(t, queues, 2)
	require.Equal(t, "critical", queues[0].Queue)
	require.Equal(t, "default", queues[1].Queue)
	for _, queue := range queues {
		require.NotEmpty(t, queue.Timestamp)
		require.Equal(t, res.QueueMonitorQueueItem{Queue: queue.Queue, Timestamp: queue.Timestamp}, queue)
	}
	overview, err := monitor.GetOverview(ctx, "default")
	require.NoError(t, err)
	require.Equal(t, "default", overview.Queue.Queue)
	require.Len(t, overview.Workers, 2)
	require.Equal(t, "worker-a", overview.Workers[0].ID)
	require.Equal(t, "worker-b", overview.Workers[1].ID)

	require.NoError(t, sqlqueue.Enqueue(ctx, asynq.NewTask("test", nil), []asynq.Option{asynq.Queue("task-only")}))
	_, err = db.Model("system_runtime_queue_stats").Ctx(ctx).Data(g.Map{
		"queue_name": "history-only", "stat_day": 0, "processed": 3, "failed": 1,
	}).Insert()
	require.NoError(t, err)
	queues, err = monitor.ListQueues(ctx)
	require.NoError(t, err)
	require.Len(t, queues, 4)
	require.Equal(t, "critical", queues[0].Queue)
	require.Equal(t, "default", queues[1].Queue)
	require.Equal(t, "history-only", queues[2].Queue)
	require.Equal(t, 3, queues[2].ProcessedAll)
	require.Equal(t, 1, queues[2].FailedAll)
	require.Equal(t, "task-only", queues[3].Queue)
	require.Equal(t, 1, queues[3].Pending)
}
