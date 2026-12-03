---
title: 定时任务
---

## 发给 AI

```text
在我的业务模块中生成一项周期任务，目标是在【时区和时间】处理【业务记录】。先对照系统内置 test_cron，列出调度名称、参数结构、注册函数和实际执行函数。实现时使用项目生成器，给我一次手动验证、一次调度触发和一次重复执行的结果。
```

生成器入口 `go run ./hack/generator worker:create -module blog -name PublishPost -type both` 会生成与调度、消费有关的文件。已有同名任务时先盘点已有文件，再选择需要补充的部分。`modules/system/worker/cron/test_cron.go` 用 `RegisterCronFunc` 注册任务，参数回调把 JSON 转为结构体后写进 `payload.Data`。消费端需要注册相应任务处理器。

先给开发任务传一个可识别的业务 ID，观察参数解析和实际执行。再让 AI 按开发调度器实际支持的表达式设置短周期，记录计划时间、触发时间、消费时间和数据库变化。若只看到触发记录，让 AI 对照队列名、Worker 注册和 Redis 配置。演练结束后恢复调度周期，核对后台显示的启停状态。
