package system

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"devinggo/modules/system/model/page"
	"devinggo/modules/system/model/res"
	"devinggo/modules/system/pkg/worker/sqlqueue"
)

func databaseQueueSummaries(ctx context.Context, queue string) ([]res.QueueMonitorQueueItem, error) {
	query := sqlqueue.Model(ctx)
	if queue != "" {
		query = query.Where("queue_name", queue)
	}
	rows, err := query.Fields("queue_name", "status", "COUNT(*) AS task_count").Group("queue_name, status").All()
	if err != nil {
		return nil, err
	}
	now := time.Now()
	timestamp := now.Format(time.RFC3339)
	totals := make(map[string]res.QueueMonitorQueueItem)
	if queue != "" {
		totals[queue] = res.QueueMonitorQueueItem{Queue: queue, Timestamp: timestamp}
	}
	for _, row := range rows {
		name := row["queue_name"].String()
		item := totals[name]
		item.Queue, item.Timestamp = name, timestamp
		count := row["task_count"].Int()
		item.Size += count
		switch row["status"].String() {
		case "pending":
			item.Pending = count
		case "active":
			item.Active = count
		case "scheduled":
			item.Scheduled = count
		case "retry":
			item.Retry = count
		case "archived":
			item.Archived = count
		case "completed":
			item.Completed = count
		}
		totals[name] = item
	}
	stats, err := sqlqueue.ReadStats(ctx, queue, now)
	if err != nil {
		return nil, err
	}
	for _, stat := range stats {
		item := totals[stat.QueueName]
		item.Queue, item.Timestamp = stat.QueueName, timestamp
		if stat.Cumulative() {
			item.ProcessedAll, item.FailedAll = stat.Processed, stat.Failed
		} else {
			item.Processed, item.Failed = stat.Processed, stat.Failed
		}
		totals[stat.QueueName] = item
	}
	if queue == "" {
		workers, err := databaseQueueWorkers(ctx)
		if err != nil {
			return nil, err
		}
		for _, worker := range workers {
			for name := range worker.Queues {
				if _, exists := totals[name]; !exists {
					totals[name] = res.QueueMonitorQueueItem{Queue: name, Timestamp: timestamp}
				}
			}
		}
	}
	items := make([]res.QueueMonitorQueueItem, 0, len(totals))
	for _, item := range totals {
		items = append(items, item)
	}
	slices.SortFunc(items, func(a, b res.QueueMonitorQueueItem) int {
		if a.Queue < b.Queue {
			return -1
		}
		if a.Queue > b.Queue {
			return 1
		}
		return 0
	})
	return items, nil
}

func databaseQueueTasks(ctx context.Context, queue, state string, req *page.PageReq) ([]res.QueueMonitorTaskItem, int, error) {
	query := sqlqueue.Model(ctx).Where("queue_name", queue).Where("status", state)
	total, err := query.Clone().Count()
	if err != nil {
		return nil, 0, err
	}
	number, size, _ := page.CalPage(req.Page, req.PageSize)
	var jobs []sqlqueue.Job
	if err := query.OrderDesc("created_at").OrderAsc("job_id").Page(number, size).Scan(&jobs); err != nil {
		return nil, 0, err
	}
	items := make([]res.QueueMonitorTaskItem, 0, len(jobs))
	now := time.Now().UnixMilli()
	for _, job := range jobs {
		item := res.QueueMonitorTaskItem{
			ID: job.JobID, Queue: job.QueueName, Type: job.TaskType, Payload: job.Payload,
			State: job.Status, MaxRetry: job.MaxRetry, Retried: max(0, job.Attempts-1),
			LastErr: job.LastError, Timeout: job.TimeoutMs / 1000, Retention: job.RetentionMs / 1000,
			IsOrphaned: state == "active" && job.LeaseUntil <= now,
		}
		if job.DeadlineAt > 0 {
			item.Deadline = time.UnixMilli(job.DeadlineAt).Format(time.RFC3339)
		}
		if state == "scheduled" || state == "retry" {
			item.NextProcessAt = time.UnixMilli(job.AvailableAt).Format(time.RFC3339)
		}
		if state == "completed" && job.FinishedAt > 0 {
			item.CompletedAt = time.UnixMilli(job.FinishedAt).Format(time.RFC3339)
		}
		items = append(items, item)
	}
	return items, total, nil
}

func databaseQueueWorkers(ctx context.Context) ([]res.QueueMonitorWorkerItem, error) {
	instances, err := sqlqueue.ReadWorkers(ctx, time.Now())
	if err != nil {
		return nil, err
	}
	workers := make([]res.QueueMonitorWorkerItem, 0, len(instances))
	for _, instance := range instances {
		var weights map[string]int
		if err := json.Unmarshal([]byte(instance.Queues), &weights); err != nil {
			return nil, err
		}
		workers = append(workers, res.QueueMonitorWorkerItem{
			ID: instance.WorkerID, Host: instance.HostName, PID: instance.Pid,
			Concurrency: instance.Concurrency, Queues: weights,
			Started: time.UnixMilli(instance.StartedAt).Format(time.RFC3339),
			Status:  "active", ActiveWorkerCount: instance.ActiveCount,
		})
	}
	return workers, nil
}
