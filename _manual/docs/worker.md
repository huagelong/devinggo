---
title: 消息队列
---

## 发给 AI

```text
在【模块】里把【业务动作】改成异步任务，事件里带上【业务 ID】。请从 NewTaskBuilder 跟到 Send，找到消费端注册处理器的位置。任务和队列各叫什么？重试策略在哪里配置？什么条件能保证重复执行只产生一次业务结果？
用开发 Redis 测三种情况：正常消费、短暂失败后恢复、重复提交同一业务 ID。
```

把入队和消费的结果分别记下来。WithTaskID 指定任务标识，WithRetention 决定结果保留多久。同一条消息再次到达时，是否重复写入，还要看消费端检查了哪些数据条件。


## 生成任务处理器

```bash
make gen-worker module=blog worker=PublishPost type=task
```

`task` 用于按需入队，`cron` 用于周期调度，`both` 生成两类相关文件。模块下 `worker/consts` 的类型标识连接生产端和消费端。对照 `modules/system/worker/server/test_worker.go`，处理器在 `init` 中通过 `worker.RegisterWorkerFunc` 注册。确认模块 Worker 经 `modules/bootstrap/worker` 导入，否则运行时找不到处理器。

## 从业务入口发出任务

可对照 `modules/system/worker/task/test_task/test_task.go`。立即执行的任务用 `worker.NewTaskBuilder(ctx, 类型).WithData(data).Send()` 入队；延时任务在发送前调用 `WithDelay(time.Duration(delay) * time.Second)`。生产端必须处理 `Send` 返回的错误。建议练习任务载荷只保存文章 ID，由消费端读取当前状态。

处理器通过 `glob.GetParamters[T](ctx, t)` 解析任务数据（项目中的函数拼写为 `GetParamters`）。文章发布练习可按「文章 ID + 待发布状态」更新；重试时已发布的记录可直接结束。外部通知另存发送结果，以便区分文章已发布与通知已发出。取消和超时继续向数据库操作传递 `ctx`。

## 验证消费与调度

启动 `go run main.go worker`，向开发 Redis 入队一条测试记录。在生产端和消费端日志里查找同一任务类型和文章 ID。

- **暂停与恢复。** 暂停测试 Worker 后再入队，恢复后检查它是否继续消费。
- **重复提交。** 用同一文章 ID 触发两次，核对文章状态只发生一次预期变化。按任务选项设置重试次数、唯一性期限和结果保留期，再分别测试失败重试和重复入队。
- **定时调度。** 找到调度注册记录后，再查消费日志和业务记录，确认任务实际执行。

## 用仓库测试区分入队和消费

`modules/system/worker/task/test_task/test_task_test.go` 提供了立即发送和延时五秒发送两个用例。它们需要开发 Redis，默认会跳过。确认连接只指向练习环境，然后在一个新的 PowerShell 窗口运行：

```powershell
$env:DEVINGGO_RUN_REDIS_TESTS = '1'
go test ./modules/system/worker/task/test_task -run '^TestTaskQueue(WithDelay)?$' -v -count=1
Remove-Item Env:DEVINGGO_RUN_REDIS_TESTS
```

查看每个用例的 `PASS` 或 `SKIP`。这两个用例检查 `Send` 返回的入队结果。要观察消费，在 Worker 日志里按任务类型查找 `helloworld` 和 `delayed task`。`NewTaskBuilder` 默认选择 `default` 队列，`WithDelay` 更改可执行时间，`WithQueue` 更改目标队列。延时任务超过五秒仍没有消费时，核对 Worker 监听队列与 Redis 连接。
