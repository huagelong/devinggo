// Package task
// @Link  https://github.com/huagelong/devinggo
// @Copyright  Copyright (c) 2024 devinggo
// @Author  Kai <hpuwang@gmail.com>
// @License  https://github.com/huagelong/devinggo/blob/main/LICENSE

package task

import (
	"context"
	"sync"
	"time"

	"devinggo/modules/system/pkg/redis"
	glob2 "devinggo/modules/system/pkg/worker/glob"
	"devinggo/modules/system/pkg/worker/sqlqueue"

	"dario.cat/mergo"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/hibiken/asynq"
)

type TaskInterface interface {
	GetType() string                                  //获取任务类型
	GetPayload() *glob2.Payload                       // 获取数据
	Send(ctx context.Context, data interface{}) error // 发送任务
}

type TaskSimpleInterface interface {
	GetType() string            //获取任务类型
	GetPayload() *glob2.Payload // 获取数据
}

var clientInstance *asynq.Client
var once sync.Once

const defaultRetention = 24 * time.Hour

func GetClient(ctx context.Context) *asynq.Client {
	once.Do(func() {
		clientInstance = asynq.NewClient(glob2.GetConnConfig(ctx))
	})
	return clientInstance
}

func GetTask(taskItem TaskSimpleInterface) *asynq.Task {
	task, _ := BuildTask(taskItem)
	return task
}

func BuildTask(taskItem TaskSimpleInterface) (*asynq.Task, []asynq.Option) {
	payload := taskItem.GetPayload()
	var payloadDefault = &glob2.Payload{
		QueueName: "default",
		TaskID:    gconv.String(gtime.TimestampNano()),
		Time:      asynq.ProcessIn(0),
	}
	_ = mergo.Merge(payload, payloadDefault)
	var task *asynq.Task
	var bodyBytes []byte
	if !g.IsNil(payload) {
		j := gjson.New(payload)
		bodyBytes = gconv.Bytes(j.String())
	}
	opts := []asynq.Option{payload.Time, asynq.Queue(payload.QueueName)}
	if !payload.AutoTaskID {
		opts = append(opts, asynq.TaskID(payload.TaskID))
	}
	if payload.Unique != nil {
		opts = append(opts, payload.Unique)
	}
	if payload.Retention != nil {
		opts = append(opts, payload.Retention)
	} else {
		opts = append(opts, asynq.Retention(defaultRetention))
	}
	task = asynq.NewTask(taskItem.GetType(), bodyBytes, opts...)
	return task, opts
}

func NewTask(ctx context.Context, taskItem TaskInterface) error {
	return NewSimpleTask(ctx, taskItem)
}

func NewSimpleTask(ctx context.Context, taskItem TaskSimpleInterface) error {
	task, opts := BuildTask(taskItem)
	return Enqueue(ctx, task, opts)
}

func Enqueue(ctx context.Context, task *asynq.Task, opts []asynq.Option) error {
	if !redis.Enabled(ctx) {
		return sqlqueue.Enqueue(ctx, task, opts)
	}
	_, err := GetClient(ctx).EnqueueContext(ctx, task)
	return err
}
