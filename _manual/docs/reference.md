---
title: 命令与排障
---

以下命令在应用仓库根目录执行。涉及 PostgreSQL 或 Redis 时先核对配置中的目标环境。

| 任务 | 命令 | 预期结果 |
| --- | --- | --- |
| 查看应用入口 | `go run main.go help` | 列出服务和迁移命令 |
| 枚举原生模块 | `go run ./hack/generator module:list` | 显示扫描到的模块 |
| 创建迁移 | `go run main.go migrate:create -name add_post_status` | 生成一对 up/down 文件 |
| 应用迁移 | `go run main.go migrate:up` | 数据库版本前进到待应用的最后一版 |
| 在练习库撤销最后一版 | `go run main.go migrate:down -n 1` | 执行最近一版的 down SQL |
| 单独启动 HTTP / Worker | `go run main.go http` / `go run main.go worker` | 分别可观察到请求或任务处理日志 |
| 启动后台开发服务器 | `pnpm --dir ui dev:backend` | 打印本地访问地址 |

## 从症状定位到文件

| 现象 | 首先检查 | 如何确认修复 |
| --- | --- | --- |
| 迁移报 dirty version | 记录失败版本与 SQL，核对数据库实际结构，在开发库修复部分执行的语句，再校准版本 | 迁移能继续，结构与该版 up 定义一致 |
| 表存在但 CRUD 生成失败 | 核对 DAO 连接和 `internal/model/entity` 的文件名，在同一开发库重新生成 DAO | 生成器可解析字段并列出输出 |
| API 文档中没有新增接口 | 模块引入、路由分组、控制器绑定和当前运行二进制 | 重启开发服务后 Swagger 中出现目标方法 |
| 菜单可见但进入后报错 | 检查组件路径，再检查列表接口对应权限码 | 普通角色能加载组件并收到列表数据 |
| 筛选后空页或总数不变 | 检查页码重置、查询参数和 `ScanAndCount` 所用的过滤条件 | 已知匹配条数与分页结果一致 |
| 任务入队后无业务变化 | 生产端与 Worker 的 Redis 配置、任务名、注册导入和处理错误 | 能在消费日志及目标记录中找到同一任务结果 |

## 发布前走一遍主流程

在独立开发库从空库迁移，首次启动并登录。用普通账号创建、筛选、修改和删除练习记录，用只读角色验证写入受限。记录使用的提交、迁移版本和复现场景；部署时先应用该版本的迁移，再启动与其匹配的 HTTP 与 Worker。多实例部署要统一数据库、Redis 和必要的密钥配置。
