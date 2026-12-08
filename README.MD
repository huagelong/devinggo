<p align="center">
  <img src="docs/logo.svg" width="120" />
</p>
<p align="center">
 <img src="https://svg.hamm.cn/badge.svg?key=License&value=Apache-2.0%20%2F%20MIT" />
  <img src="https://svg.hamm.cn/badge.svg?key=Version&value=2.0.0%20LTS" />
	<img src="https://img.shields.io/badge/goframe-2.10-green" alt="goframe">
	<img src="https://img.shields.io/badge/golang-1.25.0-blue" alt="golang">
	<img src="https://img.shields.io/badge/postgresql-13%2B-blue" alt="postgresql">
</p>
<p  align="center">
<a href="https://zread.ai/huagelong/devinggo" target="_blank"><img src="https://img.shields.io/badge/Ask_Zread-_.svg?style=flat&color=00b0aa&labelColor=000000&logo=data%3Aimage%2Fsvg%2Bxml%3Bbase64%2CPHN2ZyB3aWR0aD0iMTYiIGhlaWdodD0iMTYiIHZpZXdCb3g9IjAgMCAxNiAxNiIgZmlsbD0ibm9uZSIgeG1sbnM9Imh0dHA6Ly93d3cudzMub3JnLzIwMDAvc3ZnIj4KPHBhdGggZD0iTTQuOTYxNTYgMS42MDAxSDIuMjQxNTZDMS44ODgxIDEuNjAwMSAxLjYwMTU2IDEuODg2NjQgMS42MDE1NiAyLjI0MDFWNC45NjAxQzEuNjAxNTYgNS4zMTM1NiAxLjg4ODEgNS42MDAxIDIuMjQxNTYgNS42MDAxSDQuOTYxNTZDNS4zMTUwMiA1LjYwMDEgNS42MDE1NiA1LjMxMzU2IDUuNjAxNTYgNC45NjAxVjIuMjQwMUM1LjYwMTU2IDEuODg2NjQgNS4zMTUwMiAxLjYwMDEgNC45NjE1NiAxLjYwMDFaIiBmaWxsPSIjZmZmIi8%2BCjxwYXRoIGQ9Ik00Ljk2MTU2IDEwLjM5OTlIMi4yNDE1NkMxLjg4ODEgMTAuMzk5OSAxLjYwMTU2IDEwLjY4NjQgMS42MDE1NiAxMS4wMzk5VjEzLjc1OTlDMS42MDE1NiAxNC4xMTM0IDEuODg4MSAxNC4zOTk5IDIuMjQxNTYgMTQuMzk5OUg0Ljk2MTU2QzUuMzE1MDIgMTQuMzk5OSA1LjYwMTU2IDE0LjExMzQgNS42MDE1NiAxMy43NTk5VjExLjAzOTlDNS42MDE1NiAxMC42ODY0IDUuMzE1MDIgMTAuMzk5OSA0Ljk2MTU2IDEwLjM5OTlaIiBmaWxsPSIjZmZmIi8%2BCjxwYXRoIGQ9Ik0xMy43NTg0IDEuNjAwMUgxMS4wMzg0QzEwLjY4NSAxLjYwMDEgMTAuMzk4NCAxLjg4NjY0IDEwLjM5ODQgMi4yNDAxVjQuOTYwMUMxMC4zOTg0IDUuMzEzNTYgMTAuNjg1IDUuNjAwMSAxMS4wMzg0IDUuNjAwMUgxMy43NTg0QzE0LjExMTkgNS42MDAxIDE0LjM5ODQgNS4zMTM1NiAxNC4zOTg0IDQuOTYwMVYyLjI0MDFDMTQuMzk4NCAxLjg4NjY0IDE0LjExMTkgMS42MDAxIDEzLjc1ODQgMS42MDAxWiIgZmlsbD0iI2ZmZiIvPgo8cGF0aCBkPSJNNCAxMkwxMiA0TDQgMTJaIiBmaWxsPSIjZmZmIi8%2BCjxwYXRoIGQ9Ik00IDEyTDEyIDQiIHN0cm9rZT0iI2ZmZiIgc3Ryb2tlLXdpZHRoPSIxLjUiIHN0cm9rZS1saW5lY2FwPSJyb3VuZCIvPgo8L3N2Zz4K&logoColor=ffffff" alt="zread"/></a>
</p>

> 老版本请看v1分支

## 简介

`DevingGo` 是基于 **GoFrame v2.10** 的企业级前后端一体化开发框架，采用模块化架构，内置权限管理、代码生成、任务调度等功能，支持 **Vibe Coding**（AI 辅助编程）一键生成前后端代码。

**核心特性：**

- 🚀 **高性能** — 基于 GoFrame，发挥 Go 高并发优势
- 🤖 **Vibe Coding** — AI 辅助编程，一键生成前后端代码
- 📦 **模块化** — 插件化模块系统，支持独立开发和热插拔
- 🛠️ **代码生成** — 一键生成 CRUD / Worker / Module 代码
- 🔐 **安全可靠** — RBAC 权限模型，JWT 认证
- 🔗 **分布式 WebSocket** — 完整实现 Pusher Protocol v8.3.0
- ⚡ **异步任务队列** — 基于 Asynq，支持任务重试和监控
- 🔍 **链路追踪** — 集成 OpenTelemetry + Jaeger

**演示地址：** http://122.152.211.127:8070 （账号 `superAdmin` / `admin123`） ｜ **文档：** [devinggo.devinghub.com](https://devinggo.devinghub.com)

## 功能特性

- **系统管理** — 用户 / 部门 / 岗位 / 角色 / 菜单 / 字典 / 参数 / 应用管理（RBAC + 数据权限）
- **开发工具** — 代码生成器（CRUD / Worker / Module）、API 管理与授权、OpenAPI 文档自动生成
- **任务调度** — Cron 定时任务、任务日志、Asynq 异步消息队列（重试与失败处理）
- **监控与日志**涵盖操作日志、登录日志和 API 日志，也可查看数据库、缓存、队列、在线用户和服务器状态。
- **通用功能** — 通知公告、消息管理、附件管理（本地 / 对象存储）、模块导入导出
- **基础能力** — 分布式 WebSocket、多语言、多主题、Docker 部署、链路追踪、Redis 缓存、数据库版本化迁移

## 技术栈

| 类别 | 后端 | 前端 (ui) |
|------|------|------|
| 核心 | GoFrame v2.10 / Go 1.25.0 | Vue 3 + TypeScript |
| 数据库 | PostgreSQL >= 13、MySQL 8.4、SQLite | 通过 database.default 选择主库 |
| 缓存/队列 | 主库队列，或 Redis >= 5 / Asynq v0.24.1 | — |
| 构建 | — | Vite |
| UI / 状态 | — | Vue Vben Admin / Tdesign Vue / Pinia |
| 其他 | JWT、golang-migrate、excelize、OpenTelemetry、雪花算法 ID | Vue Router / Axios |

## 项目结构

```
devinggo/
├── api/                    # 全局 API 定义
├── internal/               # 内部核心（cmd/controller/logic/service/dao/model/router）
├── modules/                # 业务模块（插件化，含 system 核心模块）
├── ui/               # 前端管理界面（Vue3 + Vite）
├── hack/generator/         # 代码生成器
├── .agents/skills/          # AI Skill 真源（Agent Skills 开放标准，Codex / opencode 等直接可用）
├── .claude/skills/          # Claude Code Skill 副本（make skills 生成）
├── manifest/config/        # 配置文件
├── resource/               # 静态资源（i18n / migrations / public）
└── main.go                 # 程序入口
```

> **分层架构**：API → Controller → Logic → Service → DAO（其中 DAO / Entity / DO / Service 由工具自动生成）。详见 [模块架构说明](modules/README.md)。

## AI 大模型一键初始化

> **推荐使用 Codex 或 Claude Code。** 本项目内置两个 Skill：`devinggo-project-init`（环境检查与项目初始化）和 `devinggo-generator`（代码生成）。
> Skill 真源位于 `.agents/skills/`（[Agent Skills 开放标准](https://agentskills.io)），Codex、opencode 等支持该标准的工具开箱可用；Claude Code 使用仓库内已生成的 `.claude/skills/` 副本。
> 修改 Skill 后请运行 `make skills` 同步副本，`make skills.check` 可校验两侧一致（可接入 CI）。

| 工具 | 调用方式 |
|------|----------|
| Codex | `$devinggo-project-init` / `$devinggo-generator` |
| Claude Code | `/devinggo-project-init` / `/devinggo-generator`（或自然语言自动触发） |
| opencode 等其他支持 Agent Skills 的工具 | 按描述自动触发，或手动引用 `SKILL.md` |

**使用codex初始化环境与服务：**

```text
使用 $devinggo-project-init 帮我检查本机环境，配置 DevingGo，初始化数据库，并启动后端、Worker 和前端服务。
```

**使用 Claude Code 初始化环境与服务：**

```text
/devinggo-project-init 帮我检查本机环境，配置 DevingGo，初始化数据库，并启动后端、Worker 和前端服务。
```

该 Skill 会检查 Go、GoFrame CLI、Node、pnpm、PostgreSQL、Redis、Make 等依赖，缺失时提示安装，并在迁移、安装依赖、启动服务前说明影响范围。

## 快速开始

### 环境要求

Go 版本以 `go.mod` 为准。数据库可选 PostgreSQL 13 或更高版本、MySQL 8.4 或 SQLite。启用 Redis 时需要 Redis 5 或更高版本。推荐安装 Make。

> Windows 需安装 make，可通过 [Chocolatey](https://chocolatey.org/)、[Scoop](https://scoop.sh/) 或下载 [MinGW](https://www.mingw-w64.org/) make 并加入 PATH。

**make 编译环境安装（Chocolatey 方式）：**

打开 cmd（管理员权限）执行：

```bat
@powershell -NoProfile -ExecutionPolicy Bypass -Command "iex ((new-object net.webclient).DownloadString('https://chocolatey.org/install.ps1'))" && SET PATH=%PATH%;%ALLUSERSPROFILE%\chocolatey\bin
```

或打开 PowerShell（管理员权限）执行：

```powershell
Set-ExecutionPolicy Bypass -Scope Process -Force; [System.Net.ServicePointManager]::SecurityProtocol = [System.Net.ServicePointManager]::SecurityProtocol -bor 3072; iex ((New-Object System.Net.WebClient).DownloadString('https://community.chocolatey.org/install.ps1'))
```

安装 make、sed、golang、nodejs：

```bash
choco install make
choco install sed
choco install golang
choco install nodejs
```

### 手动步骤

```bash
git clone https://github.com/huagelong/devinggo.git && cd devinggo

# 1. 配置文件准备
# 后端配置（生产部署）
cp manifest/config/config.example.yaml manifest/config/config.yaml   # 复制配置模板
# 在 manifest/config/config.yaml 中配置 database.default
# SQLite 填写数据库文件路径，PostgreSQL 或 MySQL 填写连接信息
# 需要 Redis 时，将 redis.enabled 设为 true 并填写连接信息

# 开发配置（本地开发时使用）
cp hack/config.example.yaml hack/config.yaml   # 复制开发配置模板
# 生成 DAO 时，将 hack/config.yaml 中的 gfcli.gen.dao.link 指向开发库

# 2. 构建与启动
make build                                                           # 构建
go run main.go migrate:up                                                # 迁移数据库
go run main.go                                                          # 启动（HTTP + Worker）
```

**访问地址：** API http://localhost:8070 ｜ 文档 http://localhost:8070/swagger ｜ 账号 `superAdmin` / `admin123`

## 部署

### Docker

Docker 默认使用 SQLite，关闭 Redis。数据库文件位于容器内的 `/app/data/devinggo.sqlite`。将可写的数据卷挂载到 `/app/data` 即可保留数据。

使用镜像默认启动命令时，容器每次启动先执行 `./devinggo migrate:up`。迁移成功或数据库已是当前版本后才启动 HTTP 和 Worker。迁移失败时容器退出，原因见容器日志。使用 Docker Compose 时保留镜像默认命令即可。

将外部配置文件挂载到容器的 `/app/manifest/config/config.yaml` 后，启动迁移、HTTP 和 Worker 都会读取这份文件。挂载到其他路径时，可设置 `GF_GCFG_FILE` 为容器内文件的绝对路径。

```text
# 使用codex

请帮我基于当前项目构建 DevingGo Docker 镜像，并根据我的数据库和 Redis 地址生成部署步骤。

```

### 二进制部署

```bash
make build              # 产物输出到 bin/<version>/<os>_<arch>/
./devinggo unpack       # 释放配置与资源（首次执行，生成 .init.lock）
./devinggo migrate:up   # 迁移
./devinggo              # 启动
```

> `unpack` 只需首次执行一次，重新初始化请先删除 `.init.lock`。生产环境推荐使用 systemd 或 supervisor 托管进程（参考 `docs/devinggo.service`），并务必修改 `token.secretKey`、`settings.aesKey` 及数据库、Redis 密码等默认配置。

## 开发指南

### 分层架构职责

| 层级 | 职责 |
|------|------|
| API | 定义请求/响应结构，参数验证 |
| Controller | 接收请求，参数绑定，调用 Logic |
| Logic | 业务逻辑实现，事务控制 |
| Service | 服务接口（由 Logic 实现） |
| DAO | 数据访问封装（自动生成） |

### API 规范

启动后访问 http://localhost:8070/swagger

- **认证**：JWT，Header `Authorization: Bearer <token>`
- **响应**：`{ code, message, data, timestamp }`
- **分页**：`page`（页码）、`pageSize`（每页数量）

### 代码生成（AI Skill）

创建模块、生成 CRUD、创建 Worker 任务均可通过 Skill 完成（Codex 用 `$devinggo-generator`，Claude Code 用 `/devinggo-generator`）：

```text
使用 devinggo-generator 创建名为 blog 的新模块。
使用 devinggo-generator 为 system 模块的 system_user 表生成用户 CRUD 代码。
使用 devinggo-generator 在 system 模块创建名为 SendEmail 的异步任务。
使用 devinggo-generator 导出 / 导入模块。
使用 devinggo-generator 查看支持的代码生成能力。
```

> 也可使用 `devinggo-project-init` 执行数据库迁移、查看迁移状态、启动服务、更新 DAO/Service 接口等操作。详见 [代码生成工具](hack/generator/README.md) 和 [Skill 配置](.agents/skills/devinggo-generator/SKILL.md)。

## 配置说明

主配置文件：`manifest/config/config.yaml`

```yaml
server:
  address: ":8070"
  openapiPath: "/api.json"
  swaggerPath: "/swagger"
database:
  default:
    link: "pgsql:host=127.0.0.1 port=5432 dbname=devinggo user=postgres password=123456 sslmode=disable"
  # MySQL 8.4 示例（预先建库）
  # default:
  #   link: "mysql:devinggo:change-me@tcp(127.0.0.1:3306)/devinggo?parseTime=true"
  # SQLite 单机示例（迁移时自动创建 data 目录）
  # default:
  #   link: "sqlite::@file(data/devinggo.sqlite)?busy_timeout=5000&journal_mode=WAL&foreign_keys=ON"

redis:
  enabled: false
  default:
    address: "127.0.0.1:6379"
jwt:
  secret: "your-secret-key"
  expire: 7200
asynq:
  addr: "127.0.0.1:6379"
  db: 1
  concurrency: 10
```

每次部署通过 `database.default` 选择 PostgreSQL、MySQL 或 SQLite。`redis.enabled` 设为 `true` 时使用 Redis 和 Asynq，设为 `false` 或省略时，使用主库保存登录会话、缓存、定时与异步任务、WebSocket 节点和频道状态。变更配置后重启。已有 Redis 部署升级时，显式设置 `redis.enabled: true` 即可继续使用该服务。

免 Redis 的多主机部署使用共享的 PostgreSQL 或 MySQL 主库。HTTP 和 Worker 实例使用同一份运行配置，保持节点时钟同步，负载均衡器开启 WebSocket 转发。WebSocket 连接留在各自接入的进程，数据库事件轮询负责跨节点投递。客户端断线后重连并重新订阅，已落库的系统通知仍可通过消息列表查询。SQLite 使用 GoFrame 纯 Go 驱动，支持 `CGO_ENABLED=0`，用于本地主机部署。首次执行 `migrate:up` 时会自动创建 SQLite 数据库文件的上级目录。Docker 部署时，将 SQLite 数据库目录挂载到可写的持久卷。

在后台的「系统管理 > 数据 > 数据库监控」选择数据库分组。SQLite 概览显示主数据库文件大小和当前页数，文件大小不包含 `-wal` 和 `-shm` 文件。

「系统管理 > 数据 > 缓存监控」按实际存储方式展示指标。数据库模式显示有效缓存键数，Redis 模式显示内存、命中率等运行指标。两种模式都能搜索、查看和清理缓存键。

`settings.enableGlobalDbCache` 默认关闭。要验证业务查询产生的缓存，将其设为 `true`，重启后端，打开「用户管理」，再刷新「缓存监控」。没有写入缓存或所有键都已过期时，有效缓存键数为 `0`。登录会话和令牌单独存储。

免 Redis 模式下，Worker 按至少一次执行处理数据库任务。正常停机时，因 Worker 取消而中断的任务会在有效租约内释放，保留重试额度供其他 Worker 立即领取。节点异常退出时，未完成任务在租约到期后重新领取。带外部副作用的任务处理器需要幂等。切换 Redis 开关前，应先处理原队列中的待执行任务，切换后用户需要重新登录。数据库缓存用于跨节点权限失效与请求去重。

免 Redis 的队列监控显示有效租约内的 Worker 和最近一次心跳报告的执行数。在线 Worker 监听的队列即使没有任务，也会出现在队列列表。队列按 UTC 日统计执行次数及失败次数，重试失败也计入。累计计数从应用监控迁移后开始，任务记录过期后仍保留累计计数。

迁移命令读取默认主库类型。PostgreSQL 使用 resource/migrations，MySQL 和 SQLite 各使用同名子目录。启动 HTTP 或 Worker 时，如果 SQLite 数据库文件不存在，程序会自动创建目录并完成首次迁移。已有本地数据库升级时执行 go run main.go migrate:up，Docker 入口会在启动服务前执行同一命令。新增系统结构或权限时，每种数据库都需要同版本的 up/down 文件。已有 PostgreSQL 库可沿原版本历史升级。

代码生成器按数据源和表名识别导入记录。一次导出多个数据源的同名表时，ZIP 会通过 `source-<数据源>` 目录区分生成文件。同名表从多个数据源导入后，回滚到旧版约束会因表名重复而中止。

MySQL 的连接、缓冲池和事务处理调用速率均为实例级指标，数据库大小来自所选库。查询耗时和慢查询图表当前来自 PostgreSQL 的 pg_stat_statements。SQLite 可通过数据维护查看表与列。


## 常见问题

| 问题 | 解决方案 |
|------|----------|
| 修改端口 | `manifest/config/config.yaml` → `server.address` |
| 启用调试 | `database.default.debug: true` |
| 迁移失败 | 检查主库配置，查看 `logs/` 日志 |
| JWT 过期时间 | 修改 `jwt.expire`（秒） |
| Worker 不执行 | 先确认 Worker 已启动。`redis.enabled` 为 `true` 时检查 Redis 连接和监听的队列，为 `false` 或省略时检查 Worker 与 HTTP 服务是否连接同一主库，并在「队列监控」查看 Worker 和任务状态 |
| API 返回 401 | Token 过期，重新登录 |

## 交流与协议

- **QQ群**：483122520 ｜ 感谢 [GoFrame](https://github.com/gogf/gf)、[Asynq](https://github.com/hibiken/asynq)、[PostgreSQL](https://www.postgresql.org/)、[Redis](https://redis.io/)、[OpenTelemetry](https://opentelemetry.io/) 等开源项目
- **后端协议**：[Apache License 2.0](LICENSE)
- **前端协议**：[MIT License](ui/LICENSE)（基于 Vue Vben Admin）

如果项目对您有帮助，欢迎点右上角 Star 收藏支持！

## Star History

[![Star History Chart](https://api.star-history.com/svg?repos=huagelong/devinggo&type=Date)](https://www.star-history.com/#huagelong/devinggo&Date)

### 在线模块

业务模块可独立构建为签名 ZIP，在后台模块管理中在线安装、升级和停用。开发、部署及协议见 [在线模块指南](docs/online-modules.md)。
