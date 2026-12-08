// Package server
// @Link  https://github.com/huagelong/devinggo
// @Copyright  Copyright (c) 2024 devinggo
// @Author  Kai <hpuwang@gmail.com>
// @License  https://github.com/huagelong/devinggo/blob/main/LICENSE

package server

import (
	"context"
	"sort"

	"devinggo/modules/system/pkg/redis"
	"devinggo/modules/system/pkg/worker/sqlqueue"

	"devinggo/modules/system/pkg/utils/config"
	"devinggo/modules/system/pkg/utils/conv"
	glob2 "devinggo/modules/system/pkg/worker/glob"
	"devinggo/modules/system/pkg/worker/middleware"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/hibiken/asynq"
)

var workerServer = &workerServerManager{
	WorkerList: make(map[string](func(context.Context, *asynq.Task) error)),
}

type WorkerServerItem interface {
	// 获取任务名称
	GetType() string
	// Execute 执行任务
	Execute(ctx context.Context, t *asynq.Task) (err error)
}

type workerServerManager struct {
	WorkerList map[string](func(context.Context, *asynq.Task) error)
}

func Register(s WorkerServerItem) {
	name := s.GetType()
	if _, ok := workerServer.WorkerList[name]; ok {
		glob2.WithWorkLog().Debugf(gctx.GetInitCtx(), "workerServer.Register name:%v duplicate registration.", name)
		return
	}
	workerServer.WorkerList[name] = s.Execute
}

func workerQueueWeights(value *gvar.Var) map[string]int {
	weights := make(map[string]int)
	if value.IsSlice() {
		for _, entry := range value.Maps() {
			for name, weight := range conv.ConvIntMap(entry) {
				weights[name] = weight
			}
		}
	} else {
		weights = conv.ConvIntMap(value.Map())
	}
	for name, weight := range weights {
		if name == "" || weight <= 0 {
			delete(weights, name)
		}
	}
	if len(weights) == 0 {
		return map[string]int{"critical": 6, "default": 3, "low": 1}
	}
	return weights
}

func GetServer(ctx context.Context) *asynq.Server {
	weights := workerQueueWeights(g.Cfg().MustGet(ctx, "worker.queues"))
	return asynq.NewServer(
		glob2.GetConnConfig(ctx),
		asynq.Config{
			Concurrency: config.GetConfigInt(ctx, "worker.concurrency", 10),
			BaseContext: func() context.Context {
				return ctx
			},
			Queues:          weights,
			Logger:          glob2.NewLogger(ctx),
			ShutdownTimeout: config.GetConfigDuration(ctx, "worker.shutdownTimeout", "10s"),
		},
	)
}

func Run(ctx context.Context) error {
	mux := asynq.NewServeMux()
	mux.Use(middleware.LoggingMiddleware)
	if !g.IsEmpty(workerServer.WorkerList) {
		for workerName, workerItem := range workerServer.WorkerList {
			mux.HandleFunc(workerName, workerItem)
		}
	}
	if !redis.Enabled(ctx) {
		weights := workerQueueWeights(g.Cfg().MustGet(ctx, "worker.queues"))
		var queues []string
		names := make([]string, 0, len(weights))
		for queue := range weights {
			names = append(names, queue)
		}
		sort.Strings(names)
		for _, queue := range names {
			for range min(weights[queue], 100) {
				queues = append(queues, queue)
			}
		}
		return sqlqueue.Run(ctx, mux, config.GetConfigInt(ctx, "worker.concurrency", 10), queues)
	}
	srv := GetServer(ctx)
	if err := srv.Run(mux); err != nil {
		return gerror.Wrapf(err, "start worker failed:%s", err)
	}
	return nil
}
