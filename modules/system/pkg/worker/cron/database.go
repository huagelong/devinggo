package cron

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"devinggo/internal/dao"
	"devinggo/modules/system/model/res"
	"devinggo/modules/system/pkg/utils/config"
	"devinggo/modules/system/pkg/worker/sqlqueue"
	"devinggo/modules/system/pkg/worker/task"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/hibiken/asynq"
	cronparser "github.com/robfig/cron/v3"
)

func databaseDefinitions(ctx context.Context) ([]*res.SettingCrontabOne, error) {
	var definitions []*res.SettingCrontabOne
	err := dao.SettingCrontab.Ctx(ctx).Master().Where("status", 1).Scan(&definitions)
	return definitions, err
}

func databaseCronLocation(ctx context.Context) (*time.Location, error) {
	return time.LoadLocation(config.GetConfigString(ctx, "worker.location", "Asia/Shanghai"))
}

func runDatabaseCron(ctx context.Context) error {
	loc, err := databaseCronLocation(ctx)
	if err != nil {
		return err
	}
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	cleanup := time.NewTicker(time.Minute)
	defer cleanup.Stop()
	for {
		if err := scheduleDatabaseTasks(ctx, loc, time.Now()); err != nil && ctx.Err() == nil {
			slog.ErrorContext(ctx, "schedule SQL task", "error", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		case <-cleanup.C:
			cleanRuntimeRows(ctx)
		}
	}
}

func scheduleDatabaseTasks(ctx context.Context, loc *time.Location, now time.Time) error {
	definitions, err := databaseDefinitions(ctx)
	if err != nil {
		return err
	}
	var failures []error
	for _, definition := range definitions {
		item := GetWorkerList(definition.Target)
		if item == nil {
			continue
		}
		schedule, err := cronparser.ParseStandard(definition.Rule)
		if err != nil {
			failures = append(failures, fmt.Errorf("cron %d: %w", definition.Id, err))
			continue
		}
		err = sqlqueue.Schedule(ctx, definition.Id, func(after time.Time) time.Time {
			if definition.UpdatedAt != nil && definition.UpdatedAt.Time.After(after) {
				after = definition.UpdatedAt.Time
			}
			return schedule.Next(after.In(loc))
		}, now, func(slot time.Time) (*asynq.Task, []asynq.Option) {
			TaskConfigMu.Lock()
			defer TaskConfigMu.Unlock()
			item.SetParams(ctx, definition.Parameter)
			payload := item.GetPayload()
			payload.CrontabId = definition.Id
			payload.AutoTaskID = true
			payload.TaskID = fmt.Sprintf("cron:%d", definition.Id)
			payload.Unique = nil
			if definition.Singleton == 1 {
				payload.Unique = asynq.Unique(singletonUniqueTTL)
			}
			built, options := task.BuildTask(item)
			return built, append(options, asynq.ProcessAt(slot), asynq.TaskID(fmt.Sprintf("cron:%d:%d", definition.Id, slot.UnixMilli())))
		})
		if err != nil {
			failures = append(failures, fmt.Errorf("cron %d: %w", definition.Id, err))
		}
	}
	return errors.Join(failures...)
}

func DatabaseSchedulerEntries(ctx context.Context) ([]res.QueueMonitorSchedulerEntry, error) {
	loc, err := databaseCronLocation(ctx)
	if err != nil {
		return nil, err
	}
	definitions, err := databaseDefinitions(ctx)
	if err != nil {
		return nil, err
	}
	entries := make([]res.QueueMonitorSchedulerEntry, 0, len(definitions))
	for _, definition := range definitions {
		item := GetWorkerList(definition.Target)
		if item == nil {
			continue
		}
		spec, err := cronparser.ParseStandard(definition.Rule)
		if err != nil {
			continue
		}
		previous, err := g.DB().Model("system_runtime_schedule").Ctx(ctx).Master().Where("cron_id", definition.Id).Value("scheduled_at")
		if err != nil {
			return nil, err
		}
		entry := res.QueueMonitorSchedulerEntry{
			ID: fmt.Sprint(definition.Id), Spec: definition.Rule, TaskType: definition.Target,
		}
		TaskConfigMu.Lock()
		entry.Queue = item.GetPayload().QueueName
		TaskConfigMu.Unlock()
		if entry.Queue == "" {
			entry.Queue = "default"
		}
		nextFrom := time.Now().In(loc)
		if previous.Int64() > 0 {
			nextFrom = time.UnixMilli(previous.Int64()).In(loc)
			entry.Prev = nextFrom.Format(time.RFC3339)
		}
		if definition.UpdatedAt != nil && definition.UpdatedAt.Time.After(nextFrom) {
			nextFrom = definition.UpdatedAt.Time.In(loc)
		}
		entry.Next = spec.Next(nextFrom).Format(time.RFC3339)
		entries = append(entries, entry)
	}
	return entries, nil
}

func cleanRuntimeRows(ctx context.Context) {
	now := time.Now()
	if err := sqlqueue.CleanMonitor(ctx, now); err != nil {
		slog.ErrorContext(ctx, "clean SQL queue monitoring data", "error", err)
	}
	for _, table := range []string{"system_runtime_session", "system_runtime_token", "system_runtime_cache", "system_runtime_ws_secret", sqlqueue.Table} {
		query := g.DB().Model(table).Ctx(ctx)
		expired := now.UnixMilli()
		if table == "system_runtime_token" {
			expired = now.Unix()
		}
		if _, err := query.WhereGT("expires_at", 0).WhereLTE("expires_at", expired).Delete(); err != nil {
			slog.ErrorContext(ctx, "clean expired runtime rows", "table", table, "error", err)
		}
	}
}
