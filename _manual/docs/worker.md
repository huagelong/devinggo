---
title: 消息队列
---

## 发给 AI

```text
请在【模块】实现异步【业务动作】，事件携带【业务 ID】。先追踪 NewTaskBuilder 到 Send，再追踪消费端的注册入口。给出任务名、队列名、重试策略的实际来源及幂等条件。用开发 Redis 分别验证正常处理、短暂失败后恢复和同一业务 ID 重复提交。
```

请 AI 记录入队结果和消费结果。WithTaskID 指定任务标识，WithRetention 控制结果保留，业务操作能否重复由消费端的数据条件决定。


## 生成任务处理器

```bash
go run ./hack/generator worker:create -module blog -name PublishPost -type task
```

`task` 用于按需入队，`cron` 用于周期调度，`both` 生成两类相关文件。模块下 `worker/consts` 的类型标识连接生产端和消费端。对照 `modules/system/worker/server/test_worker.go`，处理器在 `init` 中通过 `worker.RegisterWorkerFunc` 注册。确认模块 Worker 经 `modules/bootstrap/worker` 导入，否则运行时找不到处理器。

## 从业务入口发出任务

可对照 `modules/system/worker/task/test_task/test_task.go`。立即执行的任务用 `worker.NewTaskBuilder(ctx, 类型).WithData(data).Send()` 入队；延时任务在发送前调用 `WithDelay(time.Duration(delay) * time.Second)`。生产端必须处理 `Send` 返回的错误。建议练习任务载荷只保存文章 ID，由消费端读取当前状态。

处理器通过 `glob.GetParamters[T](ctx, t)` 解析任务数据（项目中的函数拼写为 `GetParamters`）。文章发布练习可按「文章 ID + 待发布状态」更新；重试时已发布的记录可直接结束。外部通知另存发送结果，以便区分文章已发布与通知已发出。取消和超时继续向数据库操作传递 `ctx`。

## 验证消费与调度

启动 `go run main.go worker`，向开发 Redis 入队一条测试记录，按任务类型和文章 ID 关联生产端、消费端日志。暂停测试 Worker 后再入队，恢复后应继续消费。用相同文章 ID 触发两次，检查只发生一次预期状态变化。定时任务则分别验证调度注册和实际消费；出现注册记录后还需核对业务结果。重试次数、唯一性期限和结果保留期按任务选项显式设置，分别测试失败重试和重复入队。
