package sqlqueue

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/hibiken/asynq"
	"github.com/satori/go.uuid"
)

const Table = "system_runtime_job"

type Job struct {
	QueueName   string
	JobID       string
	TaskType    string
	Payload     string
	Status      string
	AvailableAt int64
	LeaseUntil  int64
	Attempts    int
	MaxRetry    int
	TimeoutMs   int64
	DeadlineAt  int64
	RetentionMs int64
	FinishedAt  int64
	LastError   string
}

func Model(ctx context.Context) *gdb.Model {
	return g.DB().Model(Table).Ctx(ctx).Master()
}

func prepare(task *asynq.Task, options []asynq.Option, now time.Time) (g.Map, error) {
	job := g.Map{
		"queue_name": "default", "job_id": uuid.NewV4().String(), "task_type": task.Type(),
		"payload": string(task.Payload()), "status": "pending", "created_at": now.UnixMilli(),
		"available_at": now.UnixMilli(), "lease_until": 0, "lease_owner": "",
		"attempts": 0, "max_retry": 25, "timeout_ms": (30 * time.Minute).Milliseconds(),
		"deadline_at": 0, "retention_ms": 0, "expires_at": 0, "finished_at": 0,
		"last_error": "", "dedup_until": 0,
	}
	var unique time.Duration
	for _, opt := range options {
		switch opt.Type() {
		case asynq.QueueOpt:
			job["queue_name"] = opt.Value().(string)
		case asynq.TaskIDOpt:
			job["job_id"] = opt.Value().(string)
		case asynq.MaxRetryOpt:
			job["max_retry"] = opt.Value().(int)
		case asynq.TimeoutOpt:
			job["timeout_ms"] = opt.Value().(time.Duration).Milliseconds()
		case asynq.DeadlineOpt:
			job["deadline_at"] = opt.Value().(time.Time).UnixMilli()
		case asynq.ProcessInOpt:
			job["available_at"] = now.Add(opt.Value().(time.Duration)).UnixMilli()
		case asynq.ProcessAtOpt:
			job["available_at"] = opt.Value().(time.Time).UnixMilli()
		case asynq.RetentionOpt:
			job["retention_ms"] = opt.Value().(time.Duration).Milliseconds()
		case asynq.UniqueOpt:
			unique = opt.Value().(time.Duration)
		default:
			return nil, fmt.Errorf("SQL queue: unsupported task option %s", opt.String())
		}
	}
	if job["available_at"].(int64) > now.UnixMilli() {
		job["status"] = "scheduled"
	}
	if unique > 0 {
		key := fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%s\x00%s\x00%s", job["queue_name"], task.Type(), task.Payload()))))
		job["dedup_key"] = key
		job["dedup_until"] = max(now.UnixMilli(), job["available_at"].(int64)) + unique.Milliseconds()
	}
	return job, nil
}

func Enqueue(ctx context.Context, task *asynq.Task, options []asynq.Option) error {
	job, err := prepare(task, options, time.Now())
	if err != nil {
		return err
	}
	return g.DB().Transaction(ctx, func(_ context.Context, tx gdb.TX) error {
		return insert(tx, job)
	})
}

func insert(tx gdb.TX, job g.Map) error {
	if key, ok := job["dedup_key"]; ok {
		if _, err := tx.Model(Table).Where("dedup_key", key).WhereLTE("dedup_until", time.Now().UnixMilli()).
			Update(g.Map{"dedup_key": nil}); err != nil {
			return err
		}
	}
	result, err := tx.Model(Table).Data(job).InsertIgnore()
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err == nil && count == 0 {
		if _, unique := job["dedup_key"]; unique {
			return asynq.ErrDuplicateTask
		}
		return asynq.ErrTaskIDConflict
	}
	return err
}

// Schedule serializes each cron definition and commits its cursor together with its next job.
func Schedule(ctx context.Context, id int64, next func(time.Time) time.Time, now time.Time, build func(time.Time) (*asynq.Task, []asynq.Option)) error {
	return g.DB().Transaction(ctx, func(_ context.Context, tx gdb.TX) error {
		const table = "system_runtime_schedule"
		sqlite := tx.GetDB().GetConfig().Type == "sqlite"
		if sqlite {
			// Acquire the write lock before ORM schema reads can start a read transaction.
			statement := "INSERT OR IGNORE INTO " + tx.GetDB().GetCore().QuotePrefixTableName(table) + " (cron_id, scheduled_at) VALUES (?, ?)"
			if _, err := tx.Exec(statement, id, now.UnixMilli()); err != nil {
				return err
			}
		} else if _, err := tx.Model(table).Data(g.Map{"cron_id": id, "scheduled_at": now.UnixMilli()}).InsertIgnore(); err != nil {
			return err
		}
		cursorQuery := tx.Model(table).Where("cron_id", id)
		if !sqlite {
			cursorQuery = cursorQuery.LockUpdate()
		}
		cursor, err := cursorQuery.Value("scheduled_at")
		if err != nil {
			return err
		}
		runAt := next(time.UnixMilli(cursor.Int64()))
		if runAt.IsZero() || runAt.After(now) {
			return nil
		}
		task, opts := build(runAt)
		job, err := prepare(task, opts, now)
		if err != nil {
			return err
		}
		if err := insert(tx, job); err != nil && !errors.Is(err, asynq.ErrDuplicateTask) && !errors.Is(err, asynq.ErrTaskIDConflict) {
			return err
		}
		_, err = tx.Model(table).Where("cron_id", id).Update(g.Map{"scheduled_at": runAt.UnixMilli()})
		return err
	})
}

const leaseDuration = 30 * time.Second
const claimable = "((status IN ('pending','scheduled','retry') AND available_at <= ?) OR (status = 'active' AND lease_until <= ?))"

func claim(ctx context.Context, queue, owner string) (*Job, error) {
	now := time.Now()
	var candidate *Job
	err := Model(ctx).Where("queue_name", queue).Where(claimable, now.UnixMilli(), now.UnixMilli()).
		OrderAsc("available_at").OrderAsc("created_at").Limit(1).Scan(&candidate)
	if err != nil || candidate == nil {
		return nil, err
	}
	query := Model(ctx).Where("queue_name", queue).Where("job_id", candidate.JobID).Where("attempts", candidate.Attempts).Where(claimable, now.UnixMilli(), now.UnixMilli())
	result, err := query.Update(g.Map{
		"status": "active", "lease_owner": owner, "lease_until": now.Add(leaseDuration).UnixMilli(),
		"attempts": gdb.Raw("attempts + 1"),
	})
	if err != nil {
		return nil, err
	}
	count, err := result.RowsAffected()
	if err != nil || count != 1 {
		return nil, err
	}
	candidate.Attempts++
	return candidate, nil
}

func owned(query *gdb.Model, job *Job, owner string) *gdb.Model {
	return query.Where("queue_name", job.QueueName).Where("job_id", job.JobID).
		Where("status", "active").Where("lease_owner", owner)
}

func releaseClaim(ctx context.Context, job *Job, owner string) error {
	now := time.Now().UnixMilli()
	status := "pending"
	if job.Attempts > 1 {
		status = "retry"
	}
	_, err := owned(Model(ctx), job, owner).WhereGT("lease_until", now).Update(g.Map{
		"status": status, "lease_owner": "", "lease_until": 0,
		"attempts": gdb.Raw("attempts - 1"), "available_at": now,
	})
	return err
}

func complete(ctx context.Context, job *Job, owner string, runErr error) error {
	now := time.Now()
	return g.DB().Transaction(ctx, func(_ context.Context, tx gdb.TX) error {
		query := owned(tx.Model(Table), job, owner).WhereGT("lease_until", now.UnixMilli())
		var result sql.Result
		var err error
		if runErr == nil && job.RetentionMs <= 0 {
			result, err = query.Delete()
		} else {
			data := g.Map{"lease_owner": "", "lease_until": 0}
			switch {
			case runErr == nil:
				data["status"] = "completed"
				data["dedup_key"] = nil
				data["finished_at"] = now.UnixMilli()
				data["expires_at"] = now.UnixMilli() + job.RetentionMs
			case job.Attempts > job.MaxRetry || errors.Is(runErr, asynq.SkipRetry):
				data["status"] = "archived"
				data["finished_at"] = now.UnixMilli()
				data["expires_at"] = now.Add(90 * 24 * time.Hour).UnixMilli()
			default:
				data["status"] = "retry"
				data["available_at"] = now.Add(asynq.DefaultRetryDelayFunc(job.Attempts, runErr, nil)).UnixMilli()
			}
			if runErr != nil {
				data["last_error"] = runErr.Error()
			}
			result, err = query.Update(data)
		}
		if err != nil {
			return err
		}
		changed, err := result.RowsAffected()
		if err != nil || changed == 0 {
			return err
		}
		return recordAttempt(tx, job.QueueName, now, runErr != nil)
	})
}
