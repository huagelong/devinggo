---
title: 定时任务
---

定时任务由两处配置共同决定。Go 模块注册任务类型和处理器，后台保存启停状态、目标名称、周期和参数。以项目自带的 `test_cron` 跑通一次，可以在任务输出中看到自己填写的参数。

## 先用内置任务验证调度

```text
我想在开发环境每分钟运行一次 test_cron。请找到调度注册和消费函数，核对 worker.location，并带我在定时任务页面填写目标、规则和参数。记录一次自动触发的时间和任务输出，完成后停用这条练习配置。
```

1. 在开发环境启动 Worker。若已经运行 `make run`，使用已有的 Worker。打开定时任务页面，创建一条练习配置，将目标设为 `test_cron`，规则填 `* * * * *`，参数使用下面的 JSON，并启用配置。
2. 等待一个调度周期，打开该任务的日志。`modules/system/worker/cron/test_cron.go` 把 `name` 读入 `TestCronData`，`worker/server/test_cron_worker.go` 用同一类型解码，并调用 `SetTaskOutput`。在输出里找 `cron-demo`，再对照实际执行时间。
3. 停用练习配置。核对后续周期有无新增触发记录，区分已入队任务的完成时间和下一轮调度时间。

```json
{"name": "cron-demo"}
```

## 为什么启用后还要核对目标名

`modules/system/pkg/worker/cron/config_provider.go` 的 `GetConfigs` 查询 `status = 1` 的配置，再把数据库中的 `target` 与注册类型逐一匹配。两者相同才会设置参数、附上 `CrontabId` 并生成周期任务。后台能保存配置，仅说明记录存在。若无触发记录，先检查这个名称，再检查模块是否从 `modules/bootstrap/worker` 引入。

`cron/cron.go` 从 `worker.location` 读取时区，默认 `Asia/Shanghai`。调度管理器每秒同步一次配置，实际执行时间由 `rule` 决定。若每日任务出现在意外的小时，取一次计划时间和 Worker 的时区一起核对。

## 换成自己的业务任务

```bash
make gen-worker module=blog worker=PublishPost type=both
```

示例假设已有 `blog` 模块。先检查同名文件，再运行生成器。让助手列出生成的类型常量、调度注册、参数结构和消费注册。将文章 ID 放入参数，按待发布状态更新记录。用同一文章 ID 手动触发一次，再用调度触发一次，检查只有一次发布状态变化。

启用 `singleton` 时，配置提供器会给任务附加 24 小时的 Asynq 唯一性选项。实际业务仍可能因重试再次执行。查看处理器怎样识别已发布记录，尤其要核对外部通知是否会发送两遍。[消息队列的消费验证](./worker.md)
