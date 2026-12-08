// Package cmd
// @Link  https://github.com/huagelong/devinggo
// @Copyright  Copyright (c) 2024 devinggo
// @Author  Kai <hpuwang@gmail.com>
// @License  https://github.com/huagelong/devinggo/blob/main/LICENSE

package cmd

import (
	"context"
	"sync"
	"time"

	"devinggo/modules/system/pkg/redis"

	_ "devinggo/modules/bootstrap/worker"
	"devinggo/modules/system/pkg/utils"
	"devinggo/modules/system/pkg/utils/config"
	"devinggo/modules/system/pkg/worker"
	_ "devinggo/modules/system/worker"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"
)

var (
	Worker = &gcmd.Command{
		Name:        "worker",
		Brief:       "消息队列",
		Description: ``,
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			if err := CmdInit(ctx, parser); err != nil {
				return err
			}

			// 获取全局Worker管理器（已在init中自动注册）
			workerCtx, cancel := context.WithCancel(ctx)
			defer cancel()
			mgr := worker.New(workerCtx)
			var running sync.WaitGroup
			running.Add(2)

			// 启动Worker服务器（处理任务）
			utils.SafeGo(workerCtx, func(ctx context.Context) {
				defer running.Done()
				if err := mgr.RunServer(); err != nil {
					g.Log().Errorf(ctx, "Worker服务器错误: %v", err)
				}
			})

			// 启动Cron调度器（定时任务）
			utils.SafeGo(workerCtx, func(ctx context.Context) {
				defer running.Done()
				if err := mgr.RunCron(); err != nil {
					g.Log().Errorf(ctx, "Cron调度器错误: %v", err)
				}
			})

			ServerWg.Add(1)

			// 信号监听
			SignalListen(ctx, SignalHandlerForOverall)

			<-ServerCloseSignal

			// 关闭Worker客户端
			cancel()
			if redis.Enabled(ctx) {
				if client := mgr.GetClient(); client != nil {
					client.Close()
				}
			} else {
				done := make(chan struct{})
				go func() {
					running.Wait()
					close(done)
				}()
				timeout := config.GetConfigDuration(ctx, "worker.shutdownTimeout", "10s")
				if timeout <= 0 {
					timeout = 10 * time.Second
				}
				timer := time.NewTimer(timeout)
				defer timer.Stop()
				select {
				case <-done:
				case <-timer.C:
					g.Log().Warning(ctx, "SQL worker shutdown timed out; unfinished leases can be recovered")
				}
			}
			g.Log().Debug(ctx, "worker server successfully closed ..")
			ServerWg.Done()
			return
		},
	}
)
