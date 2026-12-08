package sqlqueue

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"sync/atomic"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/satori/go.uuid"
)

const statsTable = "system_runtime_queue_stats"
const workerTable = "system_runtime_queue_worker"
const totalStatsDay = 0

type Stats struct {
	QueueName string
	StatDay   int
	Processed int
	Failed    int
}

func utcStatsDay(at time.Time) int {
	return int(at.Unix() / 86400)
}

func ReadStats(ctx context.Context, queue string, now time.Time) ([]Stats, error) {
	query := g.DB().Model(statsTable).Ctx(ctx).Master().WhereIn("stat_day", []int{totalStatsDay, utcStatsDay(now)})
	if queue != "" {
		query = query.Where("queue_name", queue)
	}
	var stats []Stats
	err := query.Scan(&stats)
	return stats, err
}

func (s Stats) Cumulative() bool {
	return s.StatDay == totalStatsDay
}

func recordAttempt(tx gdb.TX, queue string, now time.Time, failed bool) error {
	failures := 0
	failedUpdate := statsTable + ".failed"
	if failed {
		failures = 1
		failedUpdate = statsTable + ".failed + 1"
	}
	for _, day := range []int{totalStatsDay, utcStatsDay(now)} {
		_, err := tx.Model(statsTable).Data(g.Map{
			"queue_name": queue, "stat_day": day, "processed": 1, "failed": failures,
		}).OnConflict("queue_name", "stat_day").OnDuplicate(g.Map{
			"processed": gdb.Raw(statsTable + ".processed + 1"),
			"failed":    gdb.Raw(failedUpdate),
		}).Save()
		if err != nil {
			return err
		}
	}
	return nil
}

type WorkerInstance struct {
	WorkerID    string
	HostName    string
	Pid         int
	Concurrency int
	Queues      string
	StartedAt   int64
	ActiveCount int
}

func ReadWorkers(ctx context.Context, now time.Time) ([]WorkerInstance, error) {
	var workers []WorkerInstance
	err := g.DB().Model(workerTable).Ctx(ctx).Master().
		WhereGT("lease_until", now.UnixMilli()).OrderAsc("started_at").OrderAsc("worker_id").Scan(&workers)
	return workers, err
}

func newWorkerInstance(concurrency int, queues []string) WorkerInstance {
	weights := make(map[string]int)
	for _, queue := range queues {
		weights[queue]++
	}
	body, _ := json.Marshal(weights)
	host, _ := os.Hostname()
	return WorkerInstance{
		WorkerID: uuid.NewV4().String(), HostName: host, Pid: os.Getpid(), Concurrency: concurrency,
		Queues: string(body), StartedAt: time.Now().UnixMilli(),
	}
}

func writeWorkerHeartbeat(ctx context.Context, instance WorkerInstance, now time.Time, active int64) error {
	_, err := g.DB().Model(workerTable).Ctx(ctx).Data(g.Map{
		"worker_id": instance.WorkerID, "host_name": instance.HostName, "pid": instance.Pid,
		"concurrency": instance.Concurrency, "queues": instance.Queues, "started_at": instance.StartedAt,
		"lease_until": now.Add(leaseDuration).UnixMilli(), "active_count": active,
	}).OnConflict("worker_id").Save()
	return err
}

func heartbeatWorker(ctx context.Context, instance WorkerInstance, active *atomic.Int64) {
	ticker := time.NewTicker(leaseDuration / 3)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			// Recreate the monitor row if another worker removed it during a database outage.
			err := writeWorkerHeartbeat(ctx, instance, now, active.Load())
			if err != nil && ctx.Err() == nil {
				slog.ErrorContext(ctx, "refresh SQL worker heartbeat", "error", err)
			}
		}
	}
}

func removeWorker(ctx context.Context, id string) error {
	_, err := g.DB().Model(workerTable).Ctx(ctx).Where("worker_id", id).Delete()
	return err
}

func CleanMonitor(ctx context.Context, now time.Time) error {
	if _, err := g.DB().Model(workerTable).Ctx(ctx).WhereLTE("lease_until", now.UnixMilli()).Delete(); err != nil {
		return err
	}
	_, err := g.DB().Model(statsTable).Ctx(ctx).WhereGT("stat_day", totalStatsDay).
		WhereLT("stat_day", utcStatsDay(now.AddDate(0, 0, -90))).Delete()
	return err
}
